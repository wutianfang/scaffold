package httpapi

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

const itemFields = "i.*,p.name AS project_name,p.category_id,c.name AS category_name,w.id AS workout_id"
const itemTables = ` FROM items i
    JOIN projects p ON p.id=i.project_id AND p.deleted_at IS NULL
    JOIN categories c ON c.id=p.category_id AND c.deleted_at IS NULL`
const workoutLink = " LEFT JOIN workouts w ON w.item_id=i.id AND w.deleted_at IS NULL"

func (a *api) item(r *http.Request) (any, error) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	rows, err := query(r.Context(), a.db, "SELECT "+itemFields+itemTables+workoutLink+" WHERE i.id=? AND i.deleted_at IS NULL", id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, missing
	}
	return rows[0], nil
}

type itemView struct{ where, group, sort string }

var views = map[string]itemView{
	"todo":        {" AND i.completed=0 AND i.planned_date IS NOT NULL", "planned_date", "priority"},
	"done":        {" AND i.completed=1", "completed_date", "priority"},
	"unscheduled": {" AND i.completed=0 AND i.planned_date IS NULL", "project_id", "-created_at"},
	"all":         {"", "none", "-created_at"},
}

var orders = map[string]string{
	"priority":       "i.priority,i.id",
	"name":           "i.name COLLATE NOCASE,i.id DESC",
	"planned_date":   "i.planned_date NULLS LAST,i.id DESC",
	"completed_date": "i.completed_date DESC,i.id DESC",
	"created_at":     "i.created_at,i.id",
	"-created_at":    "i.created_at DESC,i.id DESC",
}

var groups = map[string]string{
	"project_id":     "i.project_id",
	"priority":       "i.priority",
	"category_id":    "p.category_id",
	"planned_date":   "i.planned_date",
	"completed_date": "i.completed_date",
	"none":           "",
}

func validDay(s string) bool {
	d, err := time.Parse(time.DateOnly, s)
	return err == nil && d.Year() > 0
}

func itemConditions(q url.Values, view itemView) (string, []any, error) {
	where := " WHERE i.deleted_at IS NULL" + view.where
	var args []any
	for _, key := range []string{"project_id", "category_id", "priority"} {
		if raw := q.Get(key); raw != "" {
			n, err := parseID(raw)
			if err != nil {
				return "", nil, err
			}
			if key == "priority" && n > 6 {
				return "", nil, invalid("优先级应为 1 至 6")
			}
			where += " AND " + groups[key] + "=?"
			args = append(args, n)
		}
	}
	if raw := q.Get("completed"); raw != "" {
		if raw != "1" && raw != "0" {
			return "", nil, invalid("完成状态无效")
		}
		where += " AND i.completed=?"
		args = append(args, raw)
	}
	date := q.Get("date_field")
	if date == "" {
		date = "planned_date"
	}
	if date != "planned_date" && date != "completed_date" {
		return "", nil, invalid("日期字段无效")
	}
	if q.Get("empty_date") == "1" {
		where += " AND i." + date + " IS NULL"
	}
	for key, op := range map[string]string{"from": ">=", "to": "<="} {
		if day := q.Get(key); day != "" {
			if !validDay(day) {
				return "", nil, invalid("日期无效，请使用 YYYY-MM-DD")
			}
			where += " AND i." + date + op + "?"
			args = append(args, day)
		}
	}
	if term := strings.TrimSpace(q.Get("q")); term != "" {
		// instr treats '%' and '_' literally, including in user-entered notes.
		where += ` AND instr(lower(i.name||' '||coalesce(i.note,'')||' '||
             coalesce(i.completion_note,'')||' '||p.name||' '||c.name),lower(?))>0`
		args = append(args, term)
	}
	return where, args, nil
}

func (a *api) items(r *http.Request) (any, error) {
	q := r.URL.Query()
	limit, offset, err := pagination(r)
	if err != nil {
		return nil, err
	}
	key := q.Get("view")
	if key == "" {
		key = "all"
	}
	view, ok := views[key]
	if !ok {
		return nil, invalid("视图无效")
	}
	if s := q.Get("sort"); s != "" {
		view.sort = s
	}
	if s := q.Get("group"); s != "" {
		view.group = s
	}
	order, ok := orders[view.sort]
	if !ok {
		return nil, invalid("排序字段无效")
	}
	group, ok := groups[view.group]
	if !ok {
		return nil, invalid("分组字段无效")
	}
	where, args, err := itemConditions(q, view)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	fields := itemFields
	// Count by group without sorting the notes and other full row data
	// of every matching item in a window function before LIMIT.
	var total int64
	counts := map[any]int64{}
	if group != "" {
		if key == "todo" && view.group == "planned_date" {
			group = "max(i.planned_date,?)"
			args = append([]any{a.today(a.now())}, args...)
		}
		groupField := group + " AS group_value"
		summary, err := a.db.QueryContext(ctx, "SELECT "+groupField+",count(*)"+itemTables+where+" GROUP BY group_value", args...)
		if err != nil {
			return nil, err
		}
		defer summary.Close()
		for summary.Next() {
			var key any
			var n int64
			if err := summary.Scan(&key, &n); err != nil {
				return nil, err
			}
			counts[key] = n
			total += n
		}
		if err := summary.Err(); err != nil {
			return nil, err
		}
		fields += "," + groupField
		direction := " ASC NULLS LAST"
		if view.group == "completed_date" {
			direction = " DESC"
		}
		order = "group_value" + direction + "," + order
	} else if err := a.db.QueryRowContext(ctx, "SELECT count(*)"+itemTables+where, args...).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := query(ctx, a.db, "SELECT "+fields+itemTables+workoutLink+where+" ORDER BY "+order+" LIMIT ? OFFSET ?", append(args, limit, offset)...)
	if err != nil {
		return nil, err
	}
	if group != "" {
		for _, row := range rows {
			row["group_count"] = counts[row["group_value"]]
		}
	}
	return object{"rows": rows, "total": total}, nil
}
