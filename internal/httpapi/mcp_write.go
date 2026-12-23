package httpapi

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wutianfang/scaffold/internal/database"
)

type writeOptions struct {
	RequestID string `json:"request_id" jsonschema:"每次新操作生成唯一 ID，重试同一操作沿用原 ID"`
	DryRun    bool   `json:"dry_run,omitempty" jsonschema:"true 返回预览并回滚，不占用 request_id"`
}
type newSet struct {
	Weight string `json:"weight" jsonschema:"重量文本，如每手4kg、空杠、自重、辅助90kg"`
	Reps   string `json:"reps,omitempty" jsonschema:"次数或时长，如 12、60s、左15右12"`
	Note   string `json:"note,omitempty"`
}
type newExercise struct {
	Name       string   `json:"name"`
	CategoryID int64    `json:"category_id"`
	Note       string   `json:"note,omitempty"`
	Sets       []newSet `json:"sets,omitempty"`
}
type createTraining struct {
	writeOptions
	Name          string        `json:"name"`
	TrainingDate  string        `json:"training_date,omitempty" jsonschema:"YYYY-MM-DD，省略时使用北京业务日"`
	ActualMinutes *int64        `json:"actual_minutes,omitempty" jsonschema:"只填写用户明确提供的非负整数分钟数"`
	Note          string        `json:"note,omitempty"`
	Exercises     []newExercise `json:"exercises,omitempty"`
}
type appendExercise struct {
	writeOptions
	workoutRef
	Exercise newExercise `json:"exercise"`
}
type appendSets struct {
	writeOptions
	workoutRef
	ExerciseID int64    `json:"exercise_id"`
	Sets       []newSet `json:"sets"`
}
type editTarget struct {
	writeOptions
	workoutRef
	Version string `json:"version" jsonschema:"get_workout 返回的最新训练版本，冲突时重新读取"`
}
type editWorkout struct {
	editTarget
	Name          *string `json:"name,omitempty"`
	Note          *string `json:"note,omitempty"`
	TrainingDate  *string `json:"training_date,omitempty" jsonschema:"只改训练日期，关联事项日期保持独立"`
	ActualMinutes *int64  `json:"actual_minutes,omitempty"`
	ClearMinutes  bool    `json:"clear_actual_minutes,omitempty"`
}
type editSet struct {
	ID     int64   `json:"set_id"`
	Weight *string `json:"weight,omitempty"`
	Reps   *string `json:"reps,omitempty"`
	Note   *string `json:"note,omitempty"`
}
type editExercise struct {
	editTarget
	ExerciseID int64     `json:"exercise_id"`
	Name       *string   `json:"name,omitempty"`
	CategoryID *int64    `json:"category_id,omitempty"`
	Note       *string   `json:"note,omitempty"`
	Sets       []editSet `json:"sets,omitempty" jsonschema:"按 set_id 局部修改，未提供的组不变"`
}

type change interface {
	options() writeOptions
	apply(write) (int64, error)
}

func (o writeOptions) options() writeOptions { return o }

func writeTool[T change](a *api, s *mcp.Server, name, desc string) {
	tool(s, name, desc, false, func(ctx context.Context, in T) (object, error) {
		return a.applyChange(ctx, name, in)
	})
}

func registerWrites(a *api, s *mcp.Server) {
	writeTool[createTraining](a, s, "create_workout", "创建已完成的健身事项和训练。可以一次提交全部动作，或先建空训练。耗时仅手填。")
	writeTool[appendExercise](a, s, "append_exercise", "向指定训练追加一个动作，可附带多组，返回 exercise_id。")
	writeTool[appendSets](a, s, "append_sets", "向指定训练中的指定动作追加一组或多组。每个元素仅代表一组。")
	writeTool[editWorkout](a, s, "update_workout", "按版本修改训练名称、日期、手填耗时或备注。传空字符串清空备注。")
	writeTool[editExercise](a, s, "update_exercise", "按版本修改动作和已有组。空字符串可清空备注或次数，不支持删除。")
}

// The idempotency check, business writes and receipt share one IMMEDIATE
// transaction. Replays never re-evaluate dates or stale version checks.
func (a *api) applyChange(ctx context.Context, name string, in change) (object, error) {
	o := in.options()
	if strings.TrimSpace(o.RequestID) == "" || len(o.RequestID) > 128 {
		return nil, invalid("request_id 不能为空或超过 128 字节")
	}
	b, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	hash := fmt.Sprintf("%s:%x", name, sha256.Sum256(b))
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if !o.DryRun {
		var old, receipt string
		err := tx.QueryRow("SELECT payload_hash,receipt FROM workout_requests WHERE request_id=?", o.RequestID).Scan(&old, &receipt)
		if err == nil {
			if hash != old {
				return nil, conflict("request_id 已被其他操作使用，未执行修改")
			}
			var out object
			if err := json.Unmarshal([]byte(receipt), &out); err != nil {
				return nil, err
			}
			out["replayed"] = true
			return out, nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}
	now := a.now()
	w := write{tx, database.Timestamp(now), a.today(now)}
	id, err := in.apply(w)
	if err != nil {
		return nil, err
	}
	detail, err := trainingDetail(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if o.DryRun {
		return object{"dry_run": true, "preview": detail}, nil
	}
	result := object{"workout_id": id, "version": detail["version"], "request_id": o.RequestID, "replayed": false}
	if _, ok := in.(appendExercise); ok {
		ex := detail["exercises"].([]object)
		if len(ex) == 0 {
			return nil, missing
		}
		result["exercise_id"] = ex[len(ex)-1]["id"]
	}
	receipt, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec("INSERT INTO workout_requests(request_id,payload_hash,receipt,created_at,updated_at) VALUES(?,?,?,?,?)", o.RequestID, hash, string(receipt), w.stamp, w.stamp)
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}
func optional(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
func field(p object, key string, s *string) error {
	if s == nil {
		return nil
	}
	if (key == "name" || key == "weight") && strings.TrimSpace(*s) == "" {
		return invalid("名称和重量不能为空")
	}
	p[key] = optional(strings.TrimSpace(*s))
	return nil
}
func addGroups(w write, eid int64, sets []newSet) error {
	for _, s := range sets {
		if strings.TrimSpace(s.Weight) == "" {
			return invalid("请填写每组重量")
		}
		if _, err := w.save("workout_sets", 0, eid, object{"weight": strings.TrimSpace(s.Weight), "reps": optional(s.Reps), "note": optional(s.Note)}); err != nil {
			return err
		}
	}
	return nil
}
func addMovement(w write, id int64, e newExercise) error {
	if strings.TrimSpace(e.Name) == "" || e.CategoryID <= 0 {
		return invalid("动作名和分类必填")
	}
	eid, err := w.save("workout_exercises", 0, id, object{"name": strings.TrimSpace(e.Name), "category_id": e.CategoryID, "note": optional(e.Note)})
	if err != nil {
		return err
	}
	return addGroups(w, eid, e.Sets)
}
func (in createTraining) apply(w write) (int64, error) {
	date := in.TrainingDate
	if date == "" {
		date = w.day
	}
	if !validDay(date) || strings.TrimSpace(in.Name) == "" {
		return 0, invalid("训练名称或日期无效")
	}
	f := object{"training_date": date, "name": strings.TrimSpace(in.Name), "note": optional(in.Note)}
	if in.ActualMinutes != nil {
		if *in.ActualMinutes < 0 {
			return 0, invalid("耗时必须是非负整数分钟")
		}
		f["actual_minutes"] = *in.ActualMinutes
	}
	id, err := w.workout(0, f)
	if err != nil {
		return 0, err
	}
	for _, e := range in.Exercises {
		if err := addMovement(w, id, e); err != nil {
			return 0, err
		}
	}
	return id, nil
}
func (in appendExercise) apply(w write) (int64, error) {
	return in.ID, addMovement(w, in.ID, in.Exercise)
}
func belongs(w write, wid, eid int64) error {
	var id int64
	return w.QueryRow("SELECT id FROM workout_exercises WHERE id=? AND workout_id=? AND deleted_at IS NULL", eid, wid).Scan(&id)
}
func (in appendSets) apply(w write) (int64, error) {
	if len(in.Sets) == 0 {
		return 0, invalid("至少需要一个分组")
	}
	if err := belongs(w, in.ID, in.ExerciseID); err == sql.ErrNoRows {
		return 0, missing
	} else if err != nil {
		return 0, err
	}
	return in.ID, addGroups(w, in.ExerciseID, in.Sets)
}
func (t editTarget) check(w write) error {
	current, err := trainingDetail(context.Background(), w.Tx, t.ID)
	if err != nil {
		return err
	}
	if current["version"] != t.Version {
		return conflict("训练已变更，请重新获取详情后核对修改")
	}
	return nil
}
func (in editWorkout) apply(w write) (int64, error) {
	if err := in.check(w); err != nil {
		return 0, err
	}
	p := object{}
	if err := field(p, "name", in.Name); err != nil {
		return 0, err
	}
	field(p, "note", in.Note)
	if in.TrainingDate != nil {
		if !validDay(*in.TrainingDate) {
			return 0, invalid("日期无效")
		}
		p["training_date"] = *in.TrainingDate
	}
	if in.ClearMinutes {
		p["actual_minutes"] = nil
	}
	if in.ActualMinutes != nil {
		if *in.ActualMinutes < 0 || in.ClearMinutes {
			return 0, invalid("耗时无效或与清空标记冲突")
		}
		p["actual_minutes"] = *in.ActualMinutes
	}
	if len(p) == 0 {
		return 0, invalid("缺少改动字段")
	}
	return w.workout(in.ID, p)
}
func (in editExercise) apply(w write) (int64, error) {
	if err := in.check(w); err != nil {
		return 0, err
	}
	if err := belongs(w, in.ID, in.ExerciseID); err == sql.ErrNoRows {
		return 0, missing
	} else if err != nil {
		return 0, err
	}
	p := object{}
	if err := field(p, "name", in.Name); err != nil {
		return 0, err
	}
	field(p, "note", in.Note)
	if in.CategoryID != nil {
		p["category_id"] = *in.CategoryID
	}
	if len(p) > 0 {
		if _, err := w.save("workout_exercises", in.ExerciseID, 0, p); err != nil {
			return 0, err
		}
	} else if len(in.Sets) == 0 {
		return 0, invalid("缺少改动字段")
	}
	seen := map[int64]bool{}
	for _, s := range in.Sets {
		if seen[s.ID] {
			return 0, invalid("组 ID 重复")
		}
		seen[s.ID] = true
		var parent int64
		err := w.QueryRow("SELECT exercise_id FROM workout_sets WHERE id=? AND deleted_at IS NULL", s.ID).Scan(&parent)
		if err == sql.ErrNoRows {
			return 0, missing
		}
		if err != nil {
			return 0, err
		}
		if parent != in.ExerciseID {
			return 0, invalid("组不属于该动作")
		}
		fields := object{}
		if err := field(fields, "weight", s.Weight); err != nil {
			return 0, err
		}
		field(fields, "reps", s.Reps)
		field(fields, "note", s.Note)
		if len(fields) == 0 {
			return 0, invalid("缺少分组改动字段")
		}
		if _, err := w.save("workout_sets", s.ID, 0, fields); err != nil {
			return 0, err
		}
	}
	return in.ID, nil
}
