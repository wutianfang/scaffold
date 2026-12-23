package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wutianfang/scaffold/internal/database"
	"github.com/wutianfang/scaffold/internal/httpapi"
)

func TestRoutes(t *testing.T) {
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := handler(httpapi.New(db))
	for _, tc := range []struct {
		path string
		code int
		body string
	}{
		{"/", 200, "个人助理"}, {"/site.webmanifest", 200, "standalone"},
		{"/api/bootstrap", 200, "workout_categories"}, {"/api/missing", 404, "接口不存在"},
		{"/data/scaffold.db", 404, ""}, {"/.git/config", 404, ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%s: %d %s", tc.path, w.Code, w.Body.String())
		}
	}
}
func TestFailClosed(t *testing.T) {
	for _, cfg := range []config{{}, {httpAddr: "127.0.0.1:0", httpsAddr: "127.0.0.1:0", cert: "missing", key: "missing"}} {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if run(ctx, cfg) == nil {
			t.Error("expected configuration error")
		}
	}
}
