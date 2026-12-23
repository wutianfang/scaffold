package httpapi

import (
	"context"
	"encoding/json"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http/httptest"
	"testing"
)

func TestMCPWorkoutLifecycle(t *testing.T) {
	f := setup(t)
	f.bind("workout", 1)
	srv := httptest.NewServer(f.handler)
	defer srv.Close()
	ctx := context.Background()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "scaffold-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 10 {
		t.Fatalf("tool discovery: %v %v", tools, err)
	}
	call := func(name string, params object, wantErr bool) map[string]any {
		t.Helper()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: params})
		if err != nil {
			t.Fatal(name, err)
		}
		if res.IsError != wantErr {
			b, _ := json.Marshal(res.Content)
			t.Fatalf("%s: %s", name, b)
		}
		if wantErr {
			return nil
		}
		if res.StructuredContent == nil {
			t.Fatalf("missing structured reply for %s", name)
		}
		b, _ := json.Marshal(res.StructuredContent)
		var out map[string]any
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	count := func(table string, want int) {
		t.Helper()
		var n int
		if err := f.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != want {
			t.Fatalf("%s count %d %v", table, n, err)
		}
	}
	cats := call("list_workout_categories", object{}, false)
	if len(cats["categories"].([]any)) != 7 {
		t.Fatal(cats)
	}
	set := object{"weight": "空杠", "reps": "12"}
	ex := object{"name": "测试动作", "category_id": 1, "sets": []object{set}}
	in := object{"request_id": "a", "name": "练习", "exercises": []object{ex}, "dry_run": true}
	preview := call("create_workout", in, false)
	if preview["dry_run"] != true {
		t.Fatal(preview)
	}
	count("items", 0)
	count("workout_requests", 0)
	delete(in, "dry_run")
	ex["category_id"] = 999
	call("create_workout", in, true)
	count("items", 0)
	ex["category_id"] = 1
	result := call("create_workout", in, false)
	if result["workout_id"] != 1.0 {
		t.Fatal(result)
	}
	if call("create_workout", in, false)["replayed"] != true {
		t.Fatal("retry")
	}
	in["name"] = "conflict"
	call("create_workout", in, true)
	count("workouts", 1)
	count("items", 1)
	item := f.get("items/1")
	if item["completed"] != true || item["actual_minutes"] != nil || item["completed_date"] != cats["today"] {
		t.Fatal(item)
	}
	read := func() map[string]any { return call("get_workout", object{"workout_id": 1}, false) }
	version := read()["version"]
	added := call("append_exercise", object{"request_id": "b", "workout_id": 1, "exercise": object{"name": "推举", "category_id": 3}}, false)
	appendArgs := object{"request_id": "c", "workout_id": 1, "exercise_id": added["exercise_id"], "sets": []object{set, set}}
	call("append_sets", appendArgs, false)
	call("append_sets", appendArgs, false)
	count("workout_sets", 3)
	patch := object{"request_id": "d", "workout_id": 1, "version": version, "actual_minutes": 42}
	call("update_workout", patch, true)
	patch["version"] = read()["version"]
	call("update_workout", patch, false)
	if read()["actual_minutes"] != 42.0 {
		t.Fatal("minutes")
	}
	change := object{"request_id": "e", "version": read()["version"], "workout_id": 1, "exercise_id": 1, "name": "引体", "sets": []object{{"set_id": 2, "reps": "20"}}}
	call("update_exercise", change, true)
	change["sets"] = []object{{"set_id": 1, "reps": "左10右12", "weight": "自重"}}
	call("update_exercise", change, false)
	h := call("get_exercise_history", object{"exercise_name": "引体"}, false)
	if h["history"].([]any)[0].(map[string]any)["sets"].([]any)[0].(map[string]any)["reps"] != "左10右12" {
		t.Fatal(h)
	}
	if len(call("list_exercises", object{"query": "引"}, false)["exercises"].([]any)) != 1 {
		t.Fatal("names")
	}
	if call("list_workouts", object{"start_date": cats["today"], "category_ids": []int{3}}, false)["total"] != 1.0 {
		t.Fatal("filters")
	}
	patch["version"] = read()["version"]
	patch["request_id"] = "stale"
	f.call("PATCH", "sets/1", `{"note":"web edit"}`, 200)
	call("update_workout", patch, true)
	call("create_workout", object{"name": "练习", "request_id": "second", "actual_minutes": 20}, false)
	count("items", 2)
	appendArgs["request_id"] = "wrong"
	appendArgs["workout_id"] = 2
	call("append_sets", appendArgs, true)
	count("workout_sets", 3)
	f.call("DELETE", "workouts/1", "", 200)
	call("get_workout", object{"workout_id": 1}, true)
	if len(call("list_exercises", object{}, false)["exercises"].([]any)) != 0 {
		t.Fatal("soft deleted")
	}
	count("workout_requests", 6)
}

func TestMCPOrigin(t *testing.T) {
	f := setup(t)
	for _, addr := range []string{"127.0.0.1:1234", "192.0.2.10:443"} {
		r := httptest.NewRequest("POST", "/mcp", nil)
		r.RemoteAddr = addr
		if addr == "127.0.0.1:1234" {
			r.Header.Set("Origin", "https://untrusted.example")
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("expected 403, got %d", w.Code)
		}
	}
}
