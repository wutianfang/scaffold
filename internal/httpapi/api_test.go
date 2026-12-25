package httpapi

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wutianfang/scaffold/internal/database"
)

type fixture struct {
	t       *testing.T
	db      *sql.DB
	handler http.Handler
	now     time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := &fixture{t: t, db: db, now: time.Date(2024, 12, 30, 20, 0, 0, 0, time.UTC)}
	f.handler = newHandler(db, func() time.Time { return f.now })
	f.call("POST", "projects", `{"category_id":1,"name":"项目甲"}`, 200)
	f.call("POST", "projects", `{"category_id":2,"name":"项目乙","status":"done"}`, 200)
	return f
}

func (f *fixture) exec(stmt string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(stmt, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) bind(name string, id int) {
	stamp := database.Timestamp(f.now)
	f.exec("INSERT INTO app_settings(key,value_json,created_at,updated_at) VALUES (?,?,?,?)", name+"_project_id", fmt.Sprint(id), stamp, stamp)
}

func (f *fixture) request(method, path, body string, status int) any {
	f.t.Helper()
	req := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	f.handler.ServeHTTP(rr, req)
	if rr.Code != status {
		f.t.Fatalf("%s %s got %d, want %d: %s", method, path, rr.Code, status, rr.Body)
	}
	var result any
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		f.t.Fatal(err)
	}
	return result
}

func (f *fixture) call(method, path, body string, status int) map[string]any {
	f.t.Helper()
	return f.request(method, path, body, status).(map[string]any)
}

func (f *fixture) get(path string) map[string]any {
	f.t.Helper()
	return f.call("GET", path, "", 200)
}

func TestBusinessDayAndViews(t *testing.T) {
	f := setup(t)
	f.now = f.now.Add(-time.Second)
	if got := f.get("bootstrap")["today"]; got != "2024-12-30" {
		t.Fatal(got)
	}
	f.call("POST", "items", `{"project_id":1,"name":"旧日程","planned_date":"2024-12-20","note":"100%_","priority":3}`, 200)
	f.call("POST", "items", `{"project_id":2,"name":"今天","planned_date":"2024-12-31","priority":1}`, 200)
	f.call("POST", "items", `{"project_id":1,"name":"未排期"}`, 200)
	f.call("POST", "items", `{"project_id":1,"name":"未来","planned_date":"2025-01-01","priority":1}`, 200)
	if got := f.get("items?view=todo")["rows"].([]any)[0].(map[string]any); got["name"] != "旧日程" || got["group_count"] != 1.0 {
		t.Fatal(got)
	}
	f.now = f.now.Add(time.Second)
	boot := f.get("bootstrap")
	if boot["today"] != "2024-12-31" || len(boot["priorities"].([]any)) != 6 || boot["counts"].(map[string]any)["unscheduled"] != 1.0 {
		t.Fatal(boot)
	}
	first := f.get("items?view=todo&limit=1&from=2024-12-01")
	row := first["rows"].([]any)[0].(map[string]any)
	if first["total"] != 3.0 || row["name"] != "今天" || row["group_count"] != 2.0 {
		t.Fatal(first)
	}
	second := f.get("items?view=todo&limit=1&offset=1")["rows"].([]any)[0].(map[string]any)
	if second["planned_date"] != "2024-12-20" || second["group_count"] != 2.0 {
		t.Fatal(second)
	}
	for _, filter := range []string{"view=unscheduled", "view=todo&q=%25_", "group=priority&category_id=2", "completed=0&empty_date=1", "priority=1&project_id=2", "q=项目乙", "from=2024-12-31&to=2024-12-31"} {
		if got := f.get("items?" + filter)["total"]; got != 1.0 {
			t.Fatalf("%s got %v", filter, got)
		}
	}
	f.call("GET", "items?sort=bad", "", 422)
	f.call("GET", "items?group=unknown", "", 422)
	f.call("GET", "items?from=2024-02-30", "", 422)
}

func TestCompletionAndValidation(t *testing.T) {
	f := setup(t)
	f.call("POST", "items", `{"name":"测试","project_id":2,"note":"原备注","actual_minutes":0,"completion_note":"保留"}`, 200)
	f.call("PATCH", "items/1", `{"completed":true}`, 200)
	i := f.get("items/1")
	if i["completed_date"] != "2024-12-31" || i["completed_at"] != database.Timestamp(f.now) || i["completed"] != true {
		t.Fatal(i)
	}
	f.call("DELETE", "projects/2", "", 409)
	f.call("PATCH", "items/1", `{"completed_date":null}`, 422)
	f.call("PATCH", "items/1", `{"completed":false}`, 200)
	i = f.get("items/1")
	if i["completed_at"] != nil || i["completed_date"] != nil || i["actual_minutes"] != 0.0 || i["estimated_minutes"] != nil || i["completion_note"] != "保留" || i["note"] != "原备注" {
		t.Fatal(i)
	}
	f.call("PATCH", "items/1", `{"completed_date":"2020-02-29"}`, 200)
	i = f.get("items/1")
	if i["completed"] != true || i["completed_at"] != nil || i["planned_date"] != nil {
		t.Fatal(i)
	}
	f.call("POST", "items", `{"name":"记录","project_id":1,"completed":true,"completed_date":"2024-01-31"}`, 200)
	i = f.get("items/2")
	if i["planned_date"] != "2024-01-31" || i["priority"] != 4.0 || i["completed_at"] != nil {
		t.Fatal(i)
	}
	for _, body := range []string{`{"name":" "}`, `{"estimated_minutes":-1}`, `{"priority":7}`, `{"actual_minutes":1.5}`, `{"project_id":999}`, `{"category_id":1}`, `{"completed":null}`, `{"deleted_at":"x"}`} {
		f.call("PATCH", "items/1", body, 422)
	}
	f.call("PATCH", "items/1", `{"updated_at":"stale","note":"no"}`, 409)
	f.call("PATCH", "items/1", `{}{}`, 400)
	f.call("DELETE", "items/1", "", 200)
	f.call("GET", "items/1", "", 404)
	f.call("DELETE", "projects/2", "", 200)
	f.call("PATCH", "items/2", `{"project_id":2}`, 422)
}

func TestWeekly(t *testing.T) {
	f := setup(t)
	f.bind("mindfulness", 1)
	f.bind("impact", 2)
	for _, day := range []string{"2024-07-08", "2024-07-07", "2024-12-31", "2024-12-31", "2025-01-01", "2024-12-29"} {
		f.call("POST", "items", fmt.Sprintf(`{"name":"记录","project_id":1,"completed":true,"completed_date":"%s"}`, day), 200)
	}
	f.call("PATCH", "items/6", `{"project_id":2}`, 200)
	f.call("PATCH", "projects/1", `{"name":"改名"}`, 200)
	weekly := func() []any { return f.request("GET", "dashboard/weekly", "", 200).([]any) }
	weeks := weekly()
	if len(weeks) != 26 || weeks[0].(map[string]any)["mindfulness"] != 1.0 || weeks[24].(map[string]any)["impact"] != 1.0 {
		t.Fatal(weeks)
	}
	week := weeks[25].(map[string]any)
	if week["week"] != "2025 W01" || week["mindfulness"] != 2.0 || week["impact"] != 0.0 {
		t.Fatal(week)
	}
	f.call("PATCH", "items/3", `{"completed":false}`, 200)
	f.call("DELETE", "items/4", "", 200)
	if got := weekly()[25].(map[string]any)["mindfulness"]; got != 0.0 {
		t.Fatal(got)
	}
}

func TestWorkoutTree(t *testing.T) {
	f := setup(t)
	const body = `{"training_date":"2024-01-01","note":"训练"}`
	f.call("POST", "workouts", body, 409)
	f.bind("workout", 1)
	f.call("DELETE", "projects/1", "", 409)
	f.call("POST", "workouts", body, 200)
	f.call("POST", "workouts", body, 200)
	f.call("POST", "workouts/1/exercises", `{"category_id":1,"name":"动作一"}`, 200)
	f.call("POST", "workouts/1/exercises", `{"category_id":2,"name":"动作二"}`, 200)
	for range 7 {
		f.call("POST", "exercises/1/sets", `{"weight":"自重","reps":"30 秒"}`, 200)
	}
	f.call("PATCH", "items/1", `{"project_id":2}`, 409)
	f.call("PATCH", "items/1", `{"completed":false}`, 200)
	f.call("PATCH", "workouts/1", `{"training_date":"2024-02-02","name":"改名","note":null}`, 200)
	all := f.get("workouts?limit=1")
	if all["total"] != 2.0 {
		t.Fatal(all)
	}
	page := f.get("workouts?categories=1,3")
	w := page["rows"].([]any)[0].(map[string]any)
	item := w["item"].(map[string]any)
	if page["total"] != 1.0 || item["completed"] != false || item["planned_date"] != "2024-01-01" || w["training_date"] != "2024-02-02" || item["name"] != "改名" {
		t.Fatal(w)
	}
	ex := w["exercises"].([]any)
	if len(ex) != 1 || len(ex[0].(map[string]any)["sets"].([]any)) != 7 {
		t.Fatal(ex)
	}
	if got := f.get("workouts/1")["exercises"].([]any); len(got) != 2 {
		t.Fatal(got)
	}
	f.call("DELETE", "exercises/2", "", 200)
	f.call("DELETE", "items/1", "", 200)
	f.call("GET", "workouts/1", "", 404)
	f.call("DELETE", "workouts/2", "", 200)
	f.call("GET", "items/2", "", 404)
	f.call("POST", "exercises/1/sets", `{"weight":"空杆"}`, 422)
	var n int
	if err := f.db.QueryRow("SELECT count(*) FROM workout_sets WHERE deleted_at IS NOT NULL").Scan(&n); err != nil || n != 7 {
		t.Fatalf("%d %v", n, err)
	}
}

func TestWorkoutRollback(t *testing.T) {
	f := setup(t)
	f.bind("workout", 1)
	f.exec("CREATE TRIGGER fail BEFORE INSERT ON workouts BEGIN SELECT RAISE(ABORT,'fail'); END")
	f.call("POST", "workouts", `{"training_date":"2024-12-01"}`, 500)
	if got := f.get("items")["total"]; got != 0.0 {
		t.Fatal(got)
	}
}

func TestSavedViews(t *testing.T) {
	f := setup(t)
	f.call("POST", "views", `{"dataset_key":"items","name":"筛选","config_json":"{}"}`, 422)
	f.call("POST", "views", `{"dataset_key":"items","name":"筛选","config_json":"{\"version\":1}"}`, 200)
	f.call("PATCH", "views/1", `{"name":"试验"}`, 200)
	if got := f.get("bootstrap")["views"].([]any)[0].(map[string]any)["name"]; got != "试验" {
		t.Fatal(got)
	}
	f.call("DELETE", "views/1", "", 200)
	if got := f.get("bootstrap")["views"].([]any); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestWorkoutMonth(t *testing.T) {
	f := setup(t)
	f.bind("workout", 1)
	for _, date := range []string{"2024-01-31", "2024-02-01", "2024-02-29", "2024-02-29", "2024-03-01", "2024-02-15"} {
		f.call("POST", "workouts", fmt.Sprintf(`{"training_date":"%s"}`, date), 200)
	}
	f.call("POST", "workouts/3/exercises", `{"category_id":1,"name":"动作"}`, 200)
	f.call("DELETE", "workouts/6", "", 200)
	f.call("PATCH", "items/3", `{"completed":false}`, 200)
	month := f.get("workouts?month=2024-02&limit=2")
	rows := month["rows"].([]any)
	if month["total"] != 3.0 || len(rows) != 2 || rows[1].(map[string]any)["training_date"] != "2024-02-29" {
		t.Fatal(month)
	}
	if page := f.get("workouts?month=2024-02&offset=2"); page["rows"].([]any)[0].(map[string]any)["training_date"] != "2024-02-01" {
		t.Fatal(page)
	}
	if page := f.get("workouts?month=2024-02&categories=1"); page["total"] != 1.0 {
		t.Fatal(page)
	}
	if page := f.get("workouts?month=2025-02"); page["total"] != 0.0 {
		t.Fatal(page)
	}
	for _, month := range []string{"2024-1", "2024-13", "0000-02", "2024-08-01"} {
		f.call("GET", "workouts?month="+month, "", 422)
	}
}
