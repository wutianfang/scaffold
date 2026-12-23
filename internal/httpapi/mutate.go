package httpapi

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/wutianfang/scaffold/internal/database"
)

var tables = map[string]string{
	"items": "items", "projects": "projects", "workouts": "workouts",
	"exercises": "workout_exercises", "sets": "workout_sets", "views": "saved_views",
}

type write struct {
	*sql.Tx
	stamp, day string
}

func (a *api) mutation(resource string) endpoint {
	return func(r *http.Request) (any, error) {
		var id, parent int64
		var fields object
		var err error
		if r.Method != "POST" {
			id, err = parseID(r.PathValue("id"))
			if err != nil {
				return nil, err
			}
		} else if r.PathValue("parent") != "" {
			parent, err = parseID(r.PathValue("parent"))
			if err != nil {
				return nil, err
			}
		}
		if r.Method != "DELETE" {
			fields, err = readPatch(r.Body, resource, id == 0)
			if err != nil {
				return nil, err
			}
		}
		tx, err := a.db.BeginTx(r.Context(), nil)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		now := a.now()
		w := write{tx, database.Timestamp(now), a.today(now)}
		table := tables[resource]
		if id != 0 {
			var stamp string
			if err := tx.QueryRow("SELECT updated_at FROM "+table+" WHERE id=? AND deleted_at IS NULL", id).Scan(&stamp); err != nil {
				return nil, err
			}
			if expected, ok := fields["updated_at"]; ok {
				if expected != stamp {
					return nil, conflict("记录已更新，请刷新后重试")
				}
				delete(fields, "updated_at")
				if len(fields) == 0 {
					return nil, invalid("缺少改动字段")
				}
			}
		}
		if r.Method == "DELETE" {
			err = w.remove(table, id)
		} else {
			id, err = w.save(table, id, parent, fields)
		}
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return object{"id": id}, nil
	}
}

func (w write) checkParent(table string, id any) error {
	var exists bool
	err := w.QueryRow("SELECT EXISTS(SELECT 1 FROM "+table+" WHERE id=? AND deleted_at IS NULL)", id).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return invalid("关联记录不存在或已删除")
	}
	return nil
}

func (w write) save(table string, id, parent int64, f object) (int64, error) {
	switch table {
	case "projects":
		if f["category_id"] != nil {
			if err := w.checkParent("categories", f["category_id"]); err != nil {
				return 0, err
			}
		}
	case "items":
		if err := w.prepareItem(id, f); err != nil {
			return 0, err
		}
	case "workouts":
		return w.workout(id, f)
	case "workout_exercises", "workout_sets":
		if f["category_id"] != nil {
			if err := w.checkParent("workout_categories", f["category_id"]); err != nil {
				return 0, err
			}
		}
		if id == 0 {
			target, fk := "workouts", "workout_id"
			if table == "workout_sets" {
				target, fk = "workout_exercises", "exercise_id"
			}
			if err := w.checkParent(target, parent); err != nil {
				return 0, err
			}
			f[fk] = parent
			if f["sort_order"] == nil {
				var next int64
				err := w.QueryRow("SELECT coalesce(max(sort_order),0)+1 FROM "+table+" WHERE "+fk+"=? AND deleted_at IS NULL", parent).Scan(&next)
				if err != nil {
					return 0, err
				}
				f["sort_order"] = next
			}
		}
	case "saved_views":
		if id == 0 && f["sort_order"] == nil {
			var next int64
			if err := w.QueryRow("SELECT coalesce(max(sort_order),0)+1 FROM saved_views WHERE deleted_at IS NULL").Scan(&next); err != nil {
				return 0, err
			}
			f["sort_order"] = next
		}
	}
	return w.persist(table, id, f)
}

func (w write) prepareItem(id int64, f object) error {
	if project := f["project_id"]; project != nil {
		if err := w.checkParent("projects", project); err != nil {
			return err
		}
	}
	wasDone := false
	if id != 0 {
		var project int64
		var locked bool
		err := w.QueryRow(`SELECT completed,project_id,EXISTS(
            SELECT 1 FROM workouts WHERE item_id=? AND deleted_at IS NULL
        ) FROM items WHERE id=? AND deleted_at IS NULL`, id, id).Scan(&wasDone, &project, &locked)
		if err != nil {
			return err
		}
		if locked && f["project_id"] != nil && f["project_id"] != project {
			return conflict("已关联训练的事项不能更换项目")
		}
	}
	// A manual date records a business day only. Checking the box records
	// both the wall-clock instant and its 04:00-based business day.
	done, changed := f["completed"].(bool)
	if !changed {
		done = wasDone || f["completed_date"] != nil
		if done != wasDone {
			f["completed"] = done
		}
	}
	if !done {
		if changed {
			f["completed_date"], f["completed_at"] = nil, nil
		} else if f["completed_at"] != nil {
			return invalid("未完成事项不能填写完成时刻")
		}
		return nil
	}
	date, provided := f["completed_date"]
	if date == nil {
		if id == 0 || provided {
			return invalid("请填写完成日期")
		}
		if !wasDone {
			f["completed_date"], f["completed_at"] = w.day, w.stamp
		}
	} else if id == 0 {
		f["planned_date"] = date
	}
	return nil
}

func (w write) workout(id int64, f object) (int64, error) {
	var itemID int64
	if id == 0 {
		var project int64
		err := w.QueryRow(`SELECT p.id FROM app_settings s JOIN projects p ON p.id=CAST(s.value_json AS INTEGER)
          WHERE s.key='workout_project_id' AND s.deleted_at IS NULL AND p.deleted_at IS NULL`).Scan(&project)
		if err == sql.ErrNoRows {
			return 0, conflict("尚未配置有效的健身项目")
		}
		if err != nil {
			return 0, err
		}
		if f["name"] == nil {
			f["name"] = "增肌训练"
		}
		itemID, err = w.persist("items", 0, object{
			"actual_minutes": f["actual_minutes"], "project_id": project, "name": f["name"], "note": f["note"],
			"completed": true, "completed_date": f["training_date"], "planned_date": f["training_date"],
		})
		if err != nil {
			return 0, err
		}
		return w.persist("workouts", 0, object{"item_id": itemID, "training_date": f["training_date"]})
	}
	if err := w.QueryRow("SELECT item_id FROM workouts WHERE id=?", id).Scan(&itemID); err != nil {
		return 0, err
	}
	changes := object{}
	if date := f["training_date"]; date != nil {
		changes["training_date"] = date
		delete(f, "training_date")
	}
	if len(f) > 0 {
		if _, err := w.persist("items", itemID, f); err != nil {
			return 0, err
		}
	}
	return w.persist("workouts", id, changes)
}

// Called only after validation. Table and column identifiers come from
// the internal registry, values are always bound as parameters.
func (w write) persist(table string, id int64, f object) (int64, error) {
	f["updated_at"] = w.stamp
	if id == 0 {
		f["created_at"] = w.stamp
	}
	var cols, params []string
	var args []any
	for key, value := range f {
		cols = append(cols, key)
		params = append(params, "?")
		args = append(args, value)
	}
	columns := strings.Join(cols, ",")
	placeholders := strings.Join(params, ",")
	if id == 0 {
		res, err := w.Exec("INSERT INTO "+table+" ("+columns+") VALUES ("+placeholders+")", args...)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}
	res, err := w.Exec("UPDATE "+table+" SET ("+columns+")=("+placeholders+") WHERE id=? AND deleted_at IS NULL", append(args, id)...)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, err
	} else if n == 0 {
		return 0, missing
	}
	return id, nil
}
