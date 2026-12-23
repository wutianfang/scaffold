package httpapi

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

type pageInput struct {
	Limit  int `json:"limit,omitempty" jsonschema:"每页 1–100，默认 20"`
	Offset int `json:"offset,omitempty"`
}

func (p pageInput) bounds() (int, int, error) {
	if p.Limit == 0 {
		p.Limit = 20
	}
	if p.Offset < 0 || p.Limit < 1 || p.Limit > 100 {
		return 0, 0, invalid("分页范围无效")
	}
	return p.Limit, p.Offset, nil
}

type dateRange struct {
	Start string `json:"start_date,omitempty" jsonschema:"训练日下界 YYYY-MM-DD，含当天"`
	End   string `json:"end_date,omitempty" jsonschema:"训练日上界 YYYY-MM-DD，含当天"`
}

func (d dateRange) filter() (string, []any, error) {
	var args []any
	var where string
	if d.Start != "" {
		if !validDay(d.Start) {
			return "", nil, invalid("无效开始日期")
		}
		where += " AND w.training_date>=?"
		args = append(args, d.Start)
	}
	if d.End != "" {
		if !validDay(d.End) || d.End < d.Start {
			return "", nil, invalid("无效结束日期或区间")
		}
		where += " AND w.training_date<=?"
		args = append(args, d.End)
	}
	return where, args, nil
}

type workoutFilter struct {
	pageInput
	dateRange
	CategoryIDs []int64 `json:"category_ids,omitempty" jsonschema:"任一动作分类匹配即返回该次训练"`
}
type exerciseFilter struct {
	pageInput
	Query string `json:"query,omitempty" jsonschema:"动作名包含的文字"`
}
type historyFilter struct {
	pageInput
	dateRange
	Name string `json:"exercise_name" jsonschema:"按历史动作原名精确查找"`
}
type workoutRef struct {
	ID int64 `json:"workout_id"`
}

const activeWorkouts = ` FROM workouts w JOIN items i ON w.item_id=i.id AND i.deleted_at IS NULL
 WHERE w.deleted_at IS NULL `
const activeExercises = ` FROM workout_exercises e JOIN workouts w ON e.workout_id=w.id
 JOIN items i ON i.id=w.item_id JOIN workout_categories c ON c.id=e.category_id
 WHERE e.deleted_at IS NULL AND w.deleted_at IS NULL AND i.deleted_at IS NULL AND c.deleted_at IS NULL `

func (a *api) categories(ctx context.Context, _ struct{}) (object, error) {
	rows, err := query(ctx, a.db, "SELECT id,name FROM workout_categories WHERE deleted_at IS NULL ORDER BY sort_order,id")
	return object{"today": a.today(a.now()), "categories": rows}, err
}
func (a *api) listTraining(ctx context.Context, f workoutFilter) (object, error) {
	limit, offset, err := f.bounds()
	if err != nil {
		return nil, err
	}
	where, args, err := f.filter()
	if err != nil {
		return nil, err
	}
	if len(f.CategoryIDs) > 0 {
		for _, id := range f.CategoryIDs {
			if id <= 0 {
				return nil, invalid("分类 ID 无效")
			}
		}
		ids, _ := json.Marshal(f.CategoryIDs)
		where += ` AND EXISTS(SELECT 1 FROM workout_exercises e WHERE e.workout_id=w.id AND e.deleted_at IS NULL AND e.category_id IN (SELECT value FROM json_each(?)))`
		args = append(args, string(ids))
	}
	var total int
	if err := a.db.QueryRowContext(ctx, "SELECT count(*)"+activeWorkouts+where, args...).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := query(ctx, a.db, `SELECT w.id AS workout_id,w.training_date,i.name,i.actual_minutes,
 (SELECT count(*) FROM workout_exercises e WHERE e.workout_id=w.id AND e.deleted_at IS NULL) AS exercise_count`+activeWorkouts+where+
		" ORDER BY w.training_date DESC,w.created_at DESC,w.id DESC LIMIT ? OFFSET ?", append(args, limit, offset)...)
	return object{"today": a.today(a.now()), "total": total, "workouts": rows}, err
}

func (a *api) names(ctx context.Context, f exerciseFilter) (object, error) {
	limit, offset, err := f.bounds()
	if err != nil {
		return nil, err
	}
	rows, err := query(ctx, a.db, `SELECT e.name,e.category_id,c.name AS category,count(*) AS uses,
 max(w.training_date) AS last_date`+activeExercises+` AND instr(lower(e.name),lower(?))>0
 GROUP BY e.name,e.category_id ORDER BY last_date DESC,e.name,e.category_id LIMIT ? OFFSET ?`, strings.TrimSpace(f.Query), limit, offset)
	return object{"exercises": rows}, err
}

func (a *api) history(ctx context.Context, f historyFilter) (object, error) {
	limit, offset, err := f.bounds()
	if err != nil {
		return nil, err
	}
	where, args, err := f.filter()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(f.Name) == "" {
		return nil, invalid("请填写动作名")
	}
	rows, err := query(ctx, a.db, `SELECT w.id AS workout_id,w.training_date,e.id,e.name,e.category_id,c.name AS category,e.note`+
		activeExercises+where+` AND e.name=? ORDER BY w.training_date DESC,w.created_at DESC,w.id DESC,e.sort_order,e.id LIMIT ? OFFSET ?`, append(args, strings.TrimSpace(f.Name), limit, offset)...)
	if err != nil {
		return nil, err
	}
	return object{"history": rows}, attachSets(ctx, a.db, rows)
}

func attachSets(ctx context.Context, q queryer, ex []object) error {
	if len(ex) == 0 {
		return nil
	}
	sets, err := query(ctx, q, `SELECT id,exercise_id,weight,reps,note,sort_order,updated_at FROM workout_sets
 WHERE deleted_at IS NULL AND exercise_id IN (SELECT value FROM json_each(?)) ORDER BY exercise_id,sort_order,id`, rowIDs(ex))
	if err != nil {
		return err
	}
	byID := map[any]object{}
	for _, e := range ex {
		e["sets"] = []object{}
		byID[e["id"]] = e
	}
	for _, s := range sets {
		e := byID[s["exercise_id"]]
		e["sets"] = append(e["sets"].([]object), s)
	}
	return nil
}

func (a *api) detail(ctx context.Context, f workoutRef) (object, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	return trainingDetail(ctx, tx, f.ID)
}

// A revision includes the linked item's timestamp and the ordered tree. Web
// edits to a child must invalidate a previously read parent, too.
func trainingDetail(ctx context.Context, tx *sql.Tx, id int64) (object, error) {
	rows, err := query(ctx, tx, `SELECT w.id AS workout_id,w.training_date,w.updated_at,i.updated_at AS item_updated_at,
 i.name,i.actual_minutes,i.note`+activeWorkouts+" AND w.id=?", id)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, missing
	}
	row := rows[0]
	ex, err := query(ctx, tx, `SELECT e.id,e.name,e.category_id,c.name AS category,e.note,e.sort_order,e.updated_at`+activeExercises+
		" AND w.id=? ORDER BY e.sort_order,e.id", id)
	if err != nil {
		return nil, err
	}
	if err := attachSets(ctx, tx, ex); err != nil {
		return nil, err
	}
	row["exercises"] = ex
	data, err := json.Marshal(row)
	if err != nil {
		return nil, err
	}
	row["version"] = fmt.Sprintf("%x", sha256.Sum256(data))
	return row, nil
}
