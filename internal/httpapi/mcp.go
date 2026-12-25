package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func tool[T any](s agentTools, name, desc string, read bool, call func(context.Context, T) (object, error)) {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	s.mux.Handle("POST /api/agent/"+name, nativeAgent(serve(agentEndpoint(schema, call))))
	closed := false
	destructive := strings.HasPrefix(name, "update_")
	mcp.AddTool(s.server, &mcp.Tool{InputSchema: schema, Name: name, Description: desc, Annotations: &mcp.ToolAnnotations{
		ReadOnlyHint: read, OpenWorldHint: &closed, DestructiveHint: &destructive, IdempotentHint: true,
	}}, func(ctx context.Context, _ *mcp.CallToolRequest, in T) (*mcp.CallToolResult, any, error) {
		out, err := call(ctx, in)
		if err != nil {
			var p *problem
			if !errors.As(err, &p) {
				slog.Error("MCP operation failed", "tool", name, "error", err)
				err = errors.New("操作未完成，请核对后使用相同 request_id 重试")
			}
			return nil, nil, err
		}
		return nil, out, nil
	})
}

func (a *api) registerAgentTools(mux *http.ServeMux) {
	server := mcp.NewServer(&mcp.Implementation{Name: "scaffold", Version: "1.0.0"}, nil)
	s := agentTools{server: server, mux: mux}
	tool(s, "list_workout_categories", "获取健身分类 ID 和北京时间凌晨四点换日的 today。", true, a.categories)
	tool(s, "list_workouts", "按训练日倒序分页获取摘要。包含关联事项被取消完成的训练。", true, a.listTraining)
	tool(s, "get_workout", "读取训练详情，包括各动作和组的 id、重量、次数及用于修改的 version。", true, a.detail)
	tool(s, "list_exercises", "按关键词查历史动作名、分类、使用次数及最近日期。", true, a.names)
	tool(s, "get_exercise_history", "按动作名查询历次重量、次数与备注，每行动作一次出现。", true, a.history)
	registerWrites(a, s)
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux.Handle("/mcp", nativeAgent(h))
}

func nativeAgent(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		from, err := netip.ParseAddrPort(r.RemoteAddr)
		// Direct native clients only. Never trust forwarded IP headers.
		if err != nil || !privateAgentIP(from.Addr().Unmap()) || len(r.Header.Values("Origin")) != 0 || r.Header.Get("Sec-Fetch-Site") != "" {
			writeJSON(w, r, http.StatusForbidden, object{"code": "forbidden", "message": "仅允许本机或私网原生客户端"})
			return
		}
		if r.URL.Path == "/mcp" {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		h.ServeHTTP(w, r)
	})
}
func privateAgentIP(ip netip.Addr) bool {
	return ip.IsLoopback() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || netip.MustParsePrefix("fd7a:115c:a1e0::/48").Contains(ip)
}
