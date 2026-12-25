package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Register each operation once. Both transports pass the same typed input
// into the same transaction, including the request_id and version checks.
type agentTools struct {
	server *mcp.Server
	mux    *http.ServeMux
}

func agentEndpoint[T any](schema *jsonschema.Schema, call func(context.Context, T) (object, error)) endpoint {
	resolved, err := schema.Resolve(nil)
	if err != nil {
		panic(err)
	}
	return func(r *http.Request) (any, error) {
		mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mt != "application/json" {
			return nil, &problem{415, "unsupported_media_type", "需要 application/json 请求体"}
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				return nil, &problem{413, "too_large", "请求超过 1 MiB"}
			}
			return nil, invalid("请求体读取失败")
		}
		var raw any
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, invalid("需要单个有效 JSON 对象")
		}
		if err := resolved.Validate(raw); err != nil {
			return nil, invalid("参数错误：" + err.Error())
		}
		var in T
		if err := json.Unmarshal(data, &in); err != nil {
			return nil, invalid("参数类型或范围错误")
		}
		return call(r.Context(), in)
	}
}
