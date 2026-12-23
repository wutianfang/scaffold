package main

import (
	"bufio"
	"fmt"
	"html"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"github.com/wutianfang/scaffold/internal/database"
)

const (
	projectFile = "项目.md"
	itemFile    = "代办项.md"
)

var (
	projectHeader = strings.Fields("项目名 标签分类 项目分组 状态 备注")
	itemHeader    = strings.Fields("代办项 完成 分类 项目 预估耗时 实际耗时 完成时间 备注 优先级 计划日期 完成后备注")
	separator     = regexp.MustCompile(`^:?-{3,}:?$`)
	lineBreak     = regexp.MustCompile(`(?i)<br\s*/?>`)
	decimal       = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	priority      = regexp.MustCompile(`^([1-6])(\.\s*[^0-9]+)?$`)
)

type project struct {
	line                         int
	name, category, status, note string
	total, completed             int
}

type item struct {
	line                                    int
	name, project, note, completionNote     string
	plannedDate, completedDate, completedAt string
	estimated, actual                       *int64
	priority                                int
}

type batch struct {
	projects                     []*project
	items                        []item
	skipped, defaults, converted int
}

func parse(dir string) (*batch, error) {
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, err
	}
	b := &batch{}
	byName := make(map[string]*project)
	err = readTable(dir, projectFile, projectHeader, func(line int, row []string) error {
		p := &project{line: line, name: row[0], category: row[2], status: "active", note: row[4]}
		switch p.category {
		case "5. 生活大事", "6. 提升自我", "7. 运动健身", "9. 个人杂项":
		default:
			return fmt.Errorf("项目分组无效")
		}
		switch row[3] {
		case "":
		case "已结束":
			p.status = "done"
		default:
			return fmt.Errorf("状态无效")
		}
		if p.name == "健身" {
			if p.category == "6. 提升自我" {
				b.skipped++
				return nil
			}
			if p.category != "7. 运动健身" {
				return fmt.Errorf("健身项目分组无效")
			}
		}
		if p.name == "" || byName[p.name] != nil {
			return fmt.Errorf("项目名为空或无法消歧")
		}
		byName[p.name] = p
		b.projects = append(b.projects, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"正念", "冲击", "健身"} {
		if byName[name] == nil {
			return nil, fmt.Errorf("%s 缺少特殊项目 %s", projectFile, name)
		}
	}

	err = readTable(dir, itemFile, itemHeader, func(line int, row []string) error {
		it := item{line: line, name: row[0], project: row[3], note: row[7], completionNote: row[10], plannedDate: row[9], priority: 4}
		if it.name == "" {
			return fmt.Errorf("代办项名称为空")
		}
		p := byName[it.project]
		if p == nil {
			return fmt.Errorf("项目无法匹配")
		}
		if it.plannedDate != "" {
			if _, err := time.Parse(time.DateOnly, it.plannedDate); err != nil {
				return fmt.Errorf("计划日期无效")
			}
		}
		switch row[1] {
		case "否":
			if row[6] != "" {
				return fmt.Errorf("未完成事项的完成时间应为空")
			}
		case "是":
			date, err := time.Parse(time.DateOnly, row[6])
			if err != nil {
				date, err = time.ParseInLocation("2006-01-02 15:04:05.000", row[6], shanghai)
				if err != nil {
					return fmt.Errorf("完成时间无效")
				}
				it.completedAt = database.Timestamp(date)
			}
			// Historical dates never use the live 04:00 business-day cutoff.
			it.completedDate = date.Format(time.DateOnly)
			p.completed++
		default:
			return fmt.Errorf("完成字段无效")
		}
		if row[8] == "" {
			b.defaults++
		} else if match := priority.FindStringSubmatch(row[8]); match != nil {
			it.priority = int(match[1][0] - '0')
		} else {
			return fmt.Errorf("优先级无效")
		}
		for i, target := range []**int64{&it.estimated, &it.actual} {
			value, converted, err := minutes(row[4+i], it.completedDate)
			if err != nil {
				return fmt.Errorf("%s: %w", itemHeader[4+i], err)
			}
			*target = value
			if converted {
				b.converted++
			}
		}
		p.total++
		b.items = append(b.items, it)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return b, nil
}

func minutes(raw, date string) (*int64, bool, error) {
	if raw == "" {
		return nil, false, nil
	}
	if !decimal.MatchString(raw) {
		return nil, false, fmt.Errorf("应为非负数")
	}
	value, ok := new(big.Rat).SetString(raw)
	if !ok {
		return nil, false, fmt.Errorf("数值无效")
	}
	convert := !value.IsInt()
	if convert {
		if date == "" || date >= "2026-01-01" {
			return nil, false, fmt.Errorf("非整数耗时需复核完成日期")
		}
		value.Mul(value, big.NewRat(60, 1))
	}
	if !value.IsInt() || !value.Num().IsInt64() {
		return nil, false, fmt.Errorf("无法换算为整数分钟")
	}
	result := value.Num().Int64()
	return &result, convert, nil
}

// splitRow consumes Markdown escapes before checking cell boundaries. Decode
// entities last so literal &lt;br&gt; in notes is preserved as text.
func splitRow(line string) []string {
	var cells []string
	var field strings.Builder
	for i := 1; i < len(line); i++ {
		c := line[i]
		if c == '\\' && i+1 < len(line) {
			next := line[i+1]
			if ('!' <= next && next <= '/') || (':' <= next && next <= '@') || ('[' <= next && next <= '`') || ('{' <= next && next <= '~') {
				field.WriteByte(next)
				i++
				continue
			}
		}
		if c == '|' {
			s := strings.TrimSpace(field.String())
			cells = append(cells, html.UnescapeString(lineBreak.ReplaceAllString(s, "\n")))
			field.Reset()
		} else {
			field.WriteByte(c)
		}
	}
	if field.Len() != 0 {
		return nil
	}
	return cells
}

func readTable(dir, file string, header []string, accept func(int, []string) error) error {
	f, err := os.Open(filepath.Join(dir, file))
	if err != nil {
		return err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(nil, 8<<20)
	line, rows := 0, 0
	for s.Scan() {
		line++
		if !utf8.Valid(s.Bytes()) {
			return fmt.Errorf("%s:%d 非 UTF-8 文本", file, line)
		}
		raw := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))
		if raw == "" || (rows == 0 && !strings.HasPrefix(raw, "|")) {
			continue
		}
		cells := splitRow(raw)
		if !strings.HasPrefix(raw, "|") || len(cells) != len(header) {
			return fmt.Errorf("%s:%d 表格应有 %d 列", file, line, len(header))
		}
		switch rows {
		case 0:
			if !slices.Equal(header, cells) {
				return fmt.Errorf("%s:%d 表头不匹配", file, line)
			}
		case 1:
			for _, cell := range cells {
				if !separator.MatchString(cell) {
					return fmt.Errorf("%s:%d 表格分隔线无效", file, line)
				}
			}
		default:
			if err := accept(line, cells); err != nil {
				return fmt.Errorf("%s:%d %w", file, line, err)
			}
		}
		rows++
	}
	if err := s.Err(); err != nil {
		return fmt.Errorf("%s:%d %w", file, line+1, err)
	}
	if rows < 3 {
		return fmt.Errorf("%s 缺少表格数据", file)
	}
	return nil
}
