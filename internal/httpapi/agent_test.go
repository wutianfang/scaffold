package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestAgentTools(t *testing.T) {
	f := setup(t)
	f.bind("workout", 1)
	srv := httptest.NewServer(f.handler)
	defer srv.Close()
	ctx := context.Background()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "transport-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	post := func(name string, in object, status int) object {
		t.Helper()
		payload, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		r, err := http.Post(srv.URL+"/api/agent/"+name, "application/json", strings.NewReader(string(payload)))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var out object
		if err := json.NewDecoder(r.Body).Decode(&out); err != nil || r.StatusCode != status {
			t.Fatalf("%s: got %d %v %v", name, r.StatusCode, out, err)
		}
		return out
	}
	// Every advertised tool is available over HTTP. Empty arguments can fail validation.
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		want := 422
		switch tool.Name {
		case "list_workout_categories", "list_workouts", "list_exercises":
			want = 200
		}
		post(tool.Name, object{}, want)
	}
	set := object{"weight": "空杠", "reps": "12"}
	in := object{"request_id": "same", "name": "测试", "exercises": []object{{"category_id": 1, "name": "推举", "sets": []object{set}}}, "dry_run": true}
	if post("create_workout", in, 200)["dry_run"] != true || post("list_workouts", object{}, 200)["total"] != 0.0 {
		t.Fatal("preview persisted")
	}
	delete(in, "dry_run")
	created := post("create_workout", in, 200)
	replay, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "create_workout", Arguments: in})
	if err != nil || replay.IsError {
		t.Fatalf("replay %v %v", replay, err)
	}
	b, err := json.Marshal(replay.StructuredContent)
	var receipt object
	if err != nil || json.Unmarshal(b, &receipt) != nil || receipt["replayed"] != true || receipt["workout_id"] != created["workout_id"] {
		t.Fatalf("receipt: %s", b)
	}
	if post("list_workouts", object{}, 200)["total"] != 1.0 {
		t.Fatal("duplicate cross-transport write")
	}
	item := f.get("items/1")
	if item["actual_minutes"] != nil || item["completed"] != true {
		t.Fatal(item)
	}
	in["name"] = "另一次"
	post("create_workout", in, 409)
	add := object{"request_id": "ex", "workout_id": 1, "exercise": object{"category_id": 1, "name": "深蹲"}}
	extra := post("append_exercise", add, 200)
	post("append_sets", object{"request_id": "sets", "workout_id": 1, "exercise_id": extra["exercise_id"], "sets": []object{set}}, 200)
	edit := object{"request_id": "fix", "workout_id": 1, "actual_minutes": 50, "version": created["version"]}
	post("update_workout", edit, 409)
	edit["version"] = post("get_workout", object{"workout_id": 1}, 200)["version"]
	updated := post("update_workout", edit, 200)
	post("update_exercise", object{"request_id": "reps", "workout_id": 1, "exercise_id": 1, "sets": []object{{"set_id": 1, "reps": "10"}}, "version": updated["version"]}, 200)
	history := post("get_exercise_history", object{"exercise_name": "推举"}, 200)
	if history["history"].([]any)[0].(map[string]any)["sets"].([]any)[0].(map[string]any)["reps"] != "10" {
		t.Fatal(history)
	}
}

func TestAgentInput(t *testing.T) {
	f := setup(t)
	f.bind("workout", 1)
	for _, tc := range []struct {
		body, origin, addr, media string
		status                    int
	}{
		{"{}", "", "100.80.1.2:1234", "application/json", 422},
		{"{}", "", "192.0.2.1:1234", "application/json", 403},
		{"{}", "http://example.com", "127.0.0.1:1234", "application/json", 403},
		{"{}", "", "127.0.0.1:1234", "text/plain", 415},
		{"null", "", "127.0.0.1:1234", "application/json", 422},
		{`{"name":"a","request_id":"xx","dryrun":true}`, "", "127.0.0.1:1234", "application/json", 422},
		{`{"name":"a","request_id":"xx","dry_run":null}`, "", "127.0.0.1:1234", "application/json", 422},
		{`{"name":"a","request_id":"xx"}{}`, "", "127.0.0.1:1234", "application/json", 422},
		{strings.Repeat(" ", 1<<20) + "{}", "", "127.0.0.1:1234", "application/json", 413},
	} {
		r := httptest.NewRequest("POST", "/api/agent/create_workout", strings.NewReader(tc.body))
		r.RemoteAddr = tc.addr
		r.Header.Set("Content-Type", tc.media)
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		f.handler.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("expected %d, got %d: %s", tc.status, w.Code, w.Body.String())
		}
	}
	var count int
	if err := f.db.QueryRow("select count(*) from items").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
