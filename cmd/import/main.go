// Command import loads the two private Markdown exports into an empty database.
package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/wutianfang/scaffold/internal/database"
)

func main() {
	path := flag.String("db", "", "目标 SQLite 数据库路径")
	dir := flag.String("dir", "", "含项目.md 和代办项.md 的源目录")
	flag.Parse()
	if *path == "" || *dir == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dir, *path); err != nil {
		fmt.Fprintln(os.Stderr, "导入失败", err)
		os.Exit(1)
	}
}

func run(dir, path string) error {
	b, err := parse(dir)
	if err != nil {
		return err
	}
	b.report()
	db, err := database.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := b.save(db); err != nil {
		return err
	}
	fmt.Println("导入完成，已核对分项目事项数、完成状态和外键。")
	return nil
}

var special = map[string]string{
	"健身": "workout_project_id",
	"正念": "mindfulness_project_id",
	"冲击": "impact_project_id",
}

func (b *batch) report() {
	var doneProjects, done, withTime, noPlan, pending, estimated, actual int
	for _, p := range b.projects {
		if p.status == "done" {
			doneProjects++
		}
	}
	for _, it := range b.items {
		if it.completedDate != "" {
			done++
			if it.completedAt != "" {
				withTime++
			}
			if it.plannedDate == "" {
				noPlan++
			}
		} else if it.plannedDate != "" {
			pending++
		}
		if it.estimated != nil {
			estimated++
		}
		if it.actual != nil {
			actual++
		}
	}
	fmt.Printf("源项目 %d，保留 %d，进行中 %d，已完成 %d\n", len(b.projects)+b.skipped, len(b.projects), len(b.projects)-doneProjects, doneProjects)
	fmt.Printf("事项 %d，已完成 %d（仅日期 %d，含时刻 %d，无计划日期 %d），未完成 %d（待办 %d，待排期 %d）\n", len(b.items), done, done-withTime, withTime, noPlan, len(b.items)-done, pending, len(b.items)-done-pending)
	fmt.Printf("预估耗时 %d，实际耗时 %d，换算字段 %d，默认优先级 %d\n", estimated, actual, b.converted, b.defaults)
	for _, p := range b.projects {
		if special[p.name] != "" {
			fmt.Printf("%s关联事项 %d\n", p.name, p.total)
		}
	}
}

func (b *batch) save(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Include soft-deleted records. The write lock is held through verification.
	var used bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM projects) OR EXISTS(SELECT 1 FROM items)
        OR EXISTS(SELECT 1 FROM workouts) OR EXISTS(SELECT 1 FROM workout_exercises)
        OR EXISTS(SELECT 1 FROM workout_sets) OR EXISTS(SELECT 1 FROM saved_views)
        OR EXISTS(SELECT 1 FROM app_settings)`).Scan(&used)
	if err != nil {
		return err
	}
	if used {
		return errors.New("目标库已有业务数据，拒绝重复导入")
	}

	now := database.Timestamp(time.Now())
	ids := make(map[string]int64)
	for _, p := range b.projects {
		var categoryID int64
		if err := tx.QueryRow(`SELECT id FROM categories WHERE name=? AND deleted_at IS NULL
            GROUP BY name HAVING COUNT(*)=1`, p.category).Scan(&categoryID); err != nil {
			return fmt.Errorf("%s:%d 项目分组无法匹配: %w", projectFile, p.line, err)
		}
		var id int64
		err := tx.QueryRow(`INSERT INTO projects(name,category_id,note,status,created_at,updated_at)
            VALUES (?,?,NULLIF(?,''),?,?,?) RETURNING id`,
			p.name, categoryID, p.note, p.status, now, now).Scan(&id)
		if err != nil {
			return fmt.Errorf("%s:%d 项目写入失败: %w", projectFile, p.line, err)
		}
		ids[p.name] = id
		if key := special[p.name]; key != "" {
			if _, err := tx.Exec(`INSERT INTO app_settings(key,value_json,created_at,updated_at)
                VALUES (?,?,?,?)`, key, strconv.FormatInt(id, 10), now, now); err != nil {
				return fmt.Errorf("%s:%d 特殊项目配置失败: %w", projectFile, p.line, err)
			}
		}
	}
	insert, err := tx.Prepare(`INSERT INTO items(
        project_id,name,completed,planned_date,completed_date,completed_at,
        note,completion_note,estimated_minutes,actual_minutes,priority,created_at,updated_at
    ) VALUES (?,?,?,NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, it := range b.items {
		_, err := insert.Exec(ids[it.project], it.name, it.completedDate != "", it.plannedDate,
			it.completedDate, it.completedAt, it.note, it.completionNote, it.estimated, it.actual, it.priority, now, now)
		if err != nil {
			return fmt.Errorf("%s:%d 事项写入失败: %w", itemFile, it.line, err)
		}
	}
	for _, p := range b.projects {
		var total, completed int
		err := tx.QueryRow(`SELECT count(*),coalesce(sum(completed),0) FROM items WHERE project_id=?`,
			ids[p.name]).Scan(&total, &completed)
		if err != nil {
			return err
		}
		if total != p.total || completed != p.completed {
			return fmt.Errorf("%s:%d 关联事项数量或完成状态不一致", projectFile, p.line)
		}
	}
	var broken bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_foreign_key_check)").Scan(&broken); err != nil {
		return err
	}
	if broken {
		return errors.New("外键检查失败")
	}
	return tx.Commit()
}
