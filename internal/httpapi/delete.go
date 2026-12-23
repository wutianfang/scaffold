package httpapi

import "database/sql"

func (w write) softDelete(table, condition string, id int64) error {
	_, err := w.Exec("UPDATE "+table+" SET deleted_at=?,updated_at=? WHERE deleted_at IS NULL AND "+condition, w.stamp, w.stamp, id)
	return err
}

func (w write) remove(table string, id int64) error {
	switch table {
	case "projects":
		var used, bound bool
		err := w.QueryRow(`SELECT
            EXISTS(SELECT 1 FROM items WHERE project_id=? AND deleted_at IS NULL),
            EXISTS(SELECT 1 FROM app_settings WHERE deleted_at IS NULL
              AND key IN ('workout_project_id','mindfulness_project_id','impact_project_id')
              AND CAST(value_json AS INTEGER)=?)`, id, id).Scan(&used, &bound)
		if err != nil {
			return err
		}
		if used {
			return conflict("项目下仍有事项，无法删除")
		}
		if bound {
			return conflict("该项目已绑定健身或仪表盘，请先变更绑定")
		}
	case "items", "workouts":
		// The item and its training form one deletion unit. Completing
		// or reopening an item never enters this code path.
		var workoutID, itemID int64
		if table == "items" {
			itemID = id
			err := w.QueryRow("SELECT id FROM workouts WHERE item_id=? AND deleted_at IS NULL", id).Scan(&workoutID)
			if err == sql.ErrNoRows {
				return w.softDelete(table, "id=?", id)
			}
			if err != nil {
				return err
			}
		} else {
			workoutID = id
			if err := w.QueryRow("SELECT item_id FROM workouts WHERE id=?", id).Scan(&itemID); err != nil {
				return err
			}
		}
		if err := w.softDelete("workout_sets", "exercise_id IN (SELECT id FROM workout_exercises WHERE workout_id=?)", workoutID); err != nil {
			return err
		}
		if err := w.softDelete("workout_exercises", "workout_id=?", workoutID); err != nil {
			return err
		}
		if err := w.softDelete("workouts", "id=?", workoutID); err != nil {
			return err
		}
		return w.softDelete("items", "id=?", itemID)
	case "workout_exercises":
		if err := w.softDelete("workout_sets", "exercise_id=?", id); err != nil {
			return err
		}
	}
	return w.softDelete(table, "id=?", id)
}
