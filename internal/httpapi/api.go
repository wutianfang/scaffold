package httpapi

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
	_ "time/tzdata"

	"github.com/wutianfang/scaffold/internal/httpgzip"
)

//go:embed priorities.json
var priorities json.RawMessage

type api struct {
	db   *sql.DB
	now  func() time.Time
	zone *time.Location
}

func New(db *sql.DB) http.Handler {
	return newHandler(db, time.Now)
}

func newHandler(db *sql.DB, now func() time.Time) http.Handler {
	zone, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	a := &api{db: db, now: now, zone: zone}
	mux := http.NewServeMux()
	a.registerAgentTools(mux)
	mux.HandleFunc("GET /api/bootstrap", serve(a.bootstrap))
	mux.HandleFunc("GET /api/items", serve(a.items))
	mux.HandleFunc("GET /api/items/{id}", serve(a.item))
	mux.HandleFunc("GET /api/dashboard/weekly", serve(a.weekly))
	mux.HandleFunc("GET /api/workouts", serve(a.workouts))
	mux.HandleFunc("GET /api/workouts/{id}", serve(a.workouts))
	for _, table := range []string{"items", "projects", "views", "workouts", "exercises", "sets"} {
		path := "/api/" + table
		create := path
		switch table {
		case "exercises":
			create = "/api/workouts/{parent}/exercises"
		case "sets":
			create = "/api/exercises/{parent}/sets"
		}
		mutate := serve(a.mutation(table))
		mux.HandleFunc("POST "+create, mutate)
		mux.HandleFunc("PATCH "+path+"/{id}", mutate)
		mux.HandleFunc("DELETE "+path+"/{id}", mutate)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, 404, object{"message": "接口不存在", "code": "not_found"})
	})
	return http.NewCrossOriginProtection().Handler(mux)
}

func (a *api) today(t time.Time) string {
	return t.In(a.zone).Add(-4 * time.Hour).Format(time.DateOnly)
}

type object map[string]any
type endpoint func(r *http.Request) (any, error)
type problem struct {
	status  int
	code    string
	message string
}

func (p *problem) Error() string { return p.message }

var missing = &problem{404, "not_found", "记录不存在或已删除"}

func invalid(message string) error  { return &problem{422, "invalid", message} }
func conflict(message string) error { return &problem{409, "conflict", message} }

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		slog.Error("encode JSON response", "error", err)
		http.Error(w, "无法生成响应", http.StatusInternalServerError)
		return
	}
	data := buf.Bytes()
	if len(data) >= httpgzip.MinSize {
		w.Header().Add("Vary", "Accept-Encoding")
		if httpgzip.Accepts(r) {
			if compressed := httpgzip.Compress(data); compressed != nil {
				w.Header().Set("Content-Encoding", "gzip")
				data = compressed
			}
		}
	}
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func serve(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		result, err := fn(r)
		if err == nil {
			writeJSON(w, r, 200, result)
			return
		}
		var p *problem
		if errors.Is(err, sql.ErrNoRows) {
			p = missing
		} else if !errors.As(err, &p) {
			if r.Context().Err() != nil {
				return
			}
			slog.Error("API request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			p = &problem{500, "internal", "数据库操作失败，请稍后重试"}
		}
		writeJSON(w, r, p.status, object{"message": p.message, "code": p.code})
	}
}

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, invalid("编号必须为正整数")
	}
	return id, nil
}

func pagination(r *http.Request) (int, int, error) {
	limit, offset := 100, 0
	var err error
	q := r.URL.Query()
	if q.Get("limit") != "" {
		limit, err = strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > 500 {
			return 0, 0, invalid("每页条数应为 1 至 500")
		}
	}
	if q.Get("offset") != "" {
		offset, err = strconv.Atoi(q.Get("offset"))
		if err != nil || offset < 0 {
			return 0, 0, invalid("分页起点应为非负整数")
		}
	}
	return limit, offset, nil
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Query results keep the SQL projection's keys and nullable values intact.
func query(ctx context.Context, db queryer, statement string, args ...any) ([]object, error) {
	rows, err := db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for j := range values {
		dest[j] = &values[j]
	}
	list := []object{}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		row := make(object, len(columns))
		for j, key := range columns {
			if key == "completed" {
				row[key] = values[j] == int64(1)
			} else {
				row[key] = values[j]
			}
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (a *api) bootstrap(r *http.Request) (any, error) {
	ctx := r.Context()
	result := object{"today": a.today(a.now()), "priorities": priorities}
	for key, stmt := range map[string]string{
		"projects":           "SELECT p.*,c.name AS category_name FROM projects p JOIN categories c ON c.id=p.category_id WHERE p.deleted_at IS NULL AND c.deleted_at IS NULL ORDER BY p.created_at DESC,p.id DESC",
		"categories":         "SELECT * FROM categories WHERE deleted_at IS NULL ORDER BY sort_order,id",
		"workout_categories": "SELECT * FROM workout_categories WHERE deleted_at IS NULL ORDER BY sort_order,id",
		"views":              "SELECT * FROM saved_views WHERE deleted_at IS NULL ORDER BY sort_order,id",
	} {
		rows, err := query(ctx, a.db, stmt)
		if err != nil {
			return nil, err
		}
		result[key] = rows
	}
	var todo, done, unscheduled int
	err := a.db.QueryRowContext(ctx, `SELECT
        COUNT(*) FILTER (WHERE completed=0 AND planned_date IS NOT NULL),
        COUNT(*) FILTER (WHERE completed=1),
        COUNT(*) FILTER (WHERE completed=0 AND planned_date IS NULL)
        FROM items WHERE deleted_at IS NULL`).Scan(&todo, &done, &unscheduled)
	if err != nil {
		return nil, err
	}
	result["counts"] = object{"all": todo + done + unscheduled, "todo": todo, "done": done, "unscheduled": unscheduled}
	return result, nil
}

func (a *api) weekly(r *http.Request) (any, error) {
	today, _ := time.Parse(time.DateOnly, a.today(a.now()))
	start := today.AddDate(0, 0, -25*7-(int(today.Weekday())+6)%7)
	weeks := make([]object, 26)
	for i := range weeks {
		y, w := start.AddDate(0, 0, i*7).ISOWeek()
		weeks[i] = object{"week": fmt.Sprintf("%04d W%02d", y, w), "mindfulness": 0, "impact": 0}
	}
	rows, err := a.db.QueryContext(r.Context(), `
        SELECT CAST((julianday(i.completed_date)-julianday(?))/7 AS INTEGER) AS slot,
               s.key,count(*)
        FROM app_settings s JOIN items i ON i.project_id=CAST(s.value_json AS INTEGER)
        WHERE s.deleted_at IS NULL AND s.key IN ('mindfulness_project_id','impact_project_id')
          AND i.completed=1 AND i.deleted_at IS NULL AND i.completed_date BETWEEN ? AND ?
        GROUP BY slot,s.key`, start.Format(time.DateOnly), start.Format(time.DateOnly), today.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var slot, count int
		var key string
		if err := rows.Scan(&slot, &key, &count); err != nil {
			return nil, err
		}
		if key == "mindfulness_project_id" {
			weeks[slot]["mindfulness"] = count
		} else {
			weeks[slot]["impact"] = count
		}
	}
	return weeks, rows.Err()
}
