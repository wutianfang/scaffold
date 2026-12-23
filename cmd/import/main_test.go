package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wutianfang/scaffold/internal/database"
)

const projects = `# 导入测试
| 项目名 | 标签分类 | 项目分组 | 状态 | 备注 |
| --- | --- | --- | --- | --- |
| 健身 | | 7. 运动健身 | | |
| 健身 | | 6. 提升自我 | 已结束 | |
| 冲击 | | 9. 个人杂项 | 已结束 | |
| 正念 | | 6. 提升自我 | | |
`

const header = `| 代办项 | 完成 | 分类 | 项目 | 预估耗时 | 实际耗时 | 完成时间 | 备注 | 优先级 | 计划日期 | 完成后备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
`

const timed = `| 样例 | 是 | 多值 | 健身 | 0.1 | 1.5 | 2025-12-31 02:05:06.123 | a\|b<br>\* &amp; &lt;br&gt; | 3. 次等 | | \[x\] |
`

const items = timed + timed + `| 未完成 | 否 | | 冲击 | | 0 | | | | 2026-04-02 | |
| 已完成 | 是 | | 正念 | 5 | | 2026-04-05 | | 1. 最优 | | |
`

func source(t *testing.T, rows string) string {
	t.Helper()
	dir := t.TempDir()
	for file, body := range map[string]string{projectFile: projects, itemFile: header + rows} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestImport(t *testing.T) {
	dir := source(t, items)
	path := filepath.Join(dir, "test.db")
	if err := run(dir, path); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, path); err == nil || !strings.Contains(err.Error(), "拒绝重复导入") {
		t.Fatalf("unexpected repeat result: %v", err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for query, want := range map[string]int{
		"SELECT count(*) FROM projects":                3,
		"SELECT count(*) FROM app_settings":            3,
		"SELECT count(*) FROM workouts":                0,
		"SELECT count(*) FROM items":                   4,
		"SELECT count(DISTINCT created_at) FROM items": 1,
		`SELECT count(*) FROM items i JOIN app_settings a ON i.project_id=a.value_json
          WHERE a.key='workout_project_id' AND i.priority=3 AND i.planned_date IS NULL
            AND i.estimated_minutes=6 AND i.actual_minutes=90
            AND i.completed_date='2025-12-31' AND i.completed_at='2025-12-30T18:05:06.123000000Z'
            AND i.note='a|b'||char(10)||'* & <br>' AND i.completion_note='[x]'`: 2,
		`SELECT count(*) FROM items i JOIN projects p ON p.id=i.project_id
          WHERE p.status='done' AND i.id=3 AND i.completed=0 AND i.priority=4
            AND i.planned_date='2026-04-02' AND i.completed_date IS NULL AND i.completed_at IS NULL
            AND i.estimated_minutes IS NULL AND i.actual_minutes=0`: 1,
		`SELECT count(*) FROM items WHERE id=4 AND completed_date='2026-04-05'
            AND completed_at IS NULL AND estimated_minutes=5 AND priority=1`: 1,
	} {
		var got int
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Errorf("%s: got %d, want %d, err %v", query, got, want, err)
		}
	}
}

func TestImportRollback(t *testing.T) {
	b, err := parse(source(t, items))
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	b.items[2].priority = 7
	if err := b.save(db); err == nil || !strings.Contains(err.Error(), "代办项.md:5") {
		t.Fatalf("missing source line: %v", err)
	}
	b.items[2].priority = 4
	if err := b.save(db); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
}

func TestValidation(t *testing.T) {
	for _, pair := range [][2]string{
		{"健身", "未匹配项目"},
		{"2025-12-31", "2025-02-29"},
		{"0.1", "0.01"},
		{"2025-12-31", "2026-01-01"},
		{"3. 次等", "7. 越界"},
		{"a\\|b", "a|b"},
		{"是", "否"},
	} {
		before, after := pair[0], pair[1]
		_, err := parse(source(t, strings.Replace(timed, before, after, 1)))
		if err == nil || !strings.Contains(err.Error(), "代办项.md:3") || strings.Contains(err.Error(), after) || strings.Contains(err.Error(), "样例") {
			t.Errorf("unexpected validation for %s: %v", after, err)
		}
	}
}

func TestMinutes(t *testing.T) {
	for raw, want := range map[string]int64{"0.1": 6, "0.2": 12, "0.5": 30, "1.5": 90, "2.0": 2, "2": 2} {
		got, _, err := minutes(raw, "2024-01-01")
		if err != nil || got == nil || *got != want {
			t.Errorf("minutes(%s) = %v, %v", raw, got, err)
		}
	}
	if _, _, err := minutes("0.5", ""); err == nil {
		t.Error("accepted fractional duration without completion date")
	}
}
