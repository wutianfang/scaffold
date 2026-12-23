package httpapi

import (
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/wutianfang/scaffold/internal/database"
)

// Only these field names can reach the SQL write helpers. Foreign keys
// implied by nested routes are never accepted in the request body.
var writable = map[string][]string{
	"projects":  {"name", "category_id", "note", "status"},
	"items":     {"name", "project_id", "note", "priority", "planned_date", "completed", "completed_date", "completed_at", "completion_note", "estimated_minutes", "actual_minutes"},
	"workouts":  {"name", "training_date", "note"},
	"exercises": {"name", "category_id", "note", "sort_order"},
	"sets":      {"weight", "reps", "note", "sort_order"},
	"views":     {"name", "dataset_key", "config_json", "sort_order"},
}

var required = map[string][]string{
	"projects":  {"name", "category_id"},
	"items":     {"name", "project_id"},
	"workouts":  {"training_date"},
	"exercises": {"name", "category_id"},
	"sets":      {"weight"},
	"views":     {"name", "dataset_key", "config_json"},
}

func readPatch(body io.Reader, resource string, create bool) (object, error) {
	decoder := json.NewDecoder(body)
	decoder.UseNumber()
	var fields object
	if decoder.Decode(&fields) != nil || fields == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, &problem{400, "bad_request", "请提交有效的 JSON 对象"}
	}
	if len(fields) == 0 {
		return nil, invalid("请填写要保存的字段")
	}
	if create {
		for _, key := range required[resource] {
			if fields[key] == nil {
				return nil, invalid("缺少必填字段 " + key)
			}
		}
	}
	for key, value := range fields {
		if key == "updated_at" && !create {
			if _, ok := value.(string); !ok {
				return nil, invalid("更新时间无效")
			}
			continue
		}
		allowed := false
		for _, name := range writable[resource] {
			if name == key {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, invalid("字段不可写 " + key)
		}
		if value == nil {
			switch key {
			case "note", "completion_note", "reps", "estimated_minutes", "actual_minutes", "planned_date", "completed_date", "completed_at":
				continue
			default:
				return nil, invalid("字段不能为空 " + key)
			}
		}
		str, isText := value.(string)
		switch key {
		case "project_id", "category_id", "priority", "sort_order", "estimated_minutes", "actual_minutes":
			num, ok := value.(json.Number)
			n, err := num.Int64()
			if !ok || err != nil || n < 0 {
				return nil, invalid("请填写非负整数 " + key)
			}
			if (key == "project_id" || key == "category_id") && n == 0 {
				return nil, invalid("请选择有效的关联记录")
			}
			if key == "priority" && (n < 1 || n > 6) {
				return nil, invalid("优先级应为 1 至 6")
			}
			fields[key] = n
		case "completed":
			if _, ok := value.(bool); !ok {
				return nil, invalid("完成状态无效")
			}
		case "name", "weight":
			if strings.TrimSpace(str) == "" {
				return nil, invalid("名称或重量不能为空")
			}
			fields[key] = strings.TrimSpace(str)
		case "planned_date", "completed_date", "training_date":
			if !validDay(str) {
				return nil, invalid("日期无效，请使用 YYYY-MM-DD")
			}
		case "completed_at":
			t, err := time.Parse(time.RFC3339Nano, str)
			if err != nil {
				return nil, invalid("完成时刻无效")
			}
			fields[key] = database.Timestamp(t)
		case "status":
			if str != "active" && str != "done" {
				return nil, invalid("项目状态无效")
			}
		case "dataset_key":
			if str != "items" && str != "projects" {
				return nil, invalid("视图数据集无效")
			}
		case "config_json":
			var cfg struct{ Version int }
			if json.Unmarshal([]byte(str), &cfg) != nil || cfg.Version != 1 {
				return nil, invalid("视图配置格式无效")
			}
		default:
			if !isText {
				return nil, invalid("请填写文本 " + key)
			}
		}
	}
	return fields, nil
}
