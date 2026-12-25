package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (a *api) workouts(r *http.Request) (any, error) {
	limit, offset, err := pagination(r)
	if err != nil {
		return nil, err
	}
	where := " WHERE w.deleted_at IS NULL AND i.deleted_at IS NULL"
	var args []any
	detail := r.PathValue("id") != ""
	filtered := !detail && r.URL.Query().Get("categories") != ""
	var categories string
	if detail {
		id, err := parseID(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		where += " AND w.id=?"
		args = append(args, id)
		offset = 0
	}
	if month := r.URL.Query().Get("month"); !detail && month != "" {
		start, err := time.Parse("2006-01", month)
		if err != nil || start.Year() < 1 {
			return nil, invalid("月份格式应为 YYYY-MM")
		}
		where += " AND w.training_date BETWEEN ? AND ?"
		args = append(args, start.Format(time.DateOnly), start.AddDate(0, 1, -1).Format(time.DateOnly))
	}
	if filtered {
		var ids []int64
		for _, s := range strings.Split(r.URL.Query().Get("categories"), ",") {
			id, err := parseID(s)
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		encoded, _ := json.Marshal(ids)
		categories = string(encoded)
		where += ` AND EXISTS(SELECT 1 FROM workout_exercises e WHERE e.workout_id=w.id
          AND e.deleted_at IS NULL AND e.category_id IN (SELECT value FROM json_each(?)))`
		args = append(args, categories)
	}
	ctx := r.Context()
	tables := itemTables + " JOIN workouts w ON w.item_id=i.id" + where
	var total int
	if err := a.db.QueryRowContext(ctx, "SELECT count(*)"+tables, args...).Scan(&total); err != nil {
		return nil, err
	}
	if detail && total == 0 {
		return nil, missing
	}
	items, err := query(ctx, a.db, "SELECT "+itemFields+`,w.training_date,w.created_at AS training_created,
        w.updated_at AS training_updated`+tables+` ORDER BY w.training_date DESC,w.created_at DESC,w.id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return nil, err
	}
	workouts := make([]object, 0, len(items))
	index := map[any]object{}
	for _, item := range items {
		w := object{"id": item["workout_id"], "training_date": item["training_date"], "item_id": item["id"],
			"created_at": item["training_created"], "updated_at": item["training_updated"], "item": item, "exercises": []object{}}
		delete(item, "training_date")
		delete(item, "training_created")
		delete(item, "training_updated")
		workouts = append(workouts, w)
		index[w["id"]] = w
	}

	// Fetch both levels in batches after pagination. json_each also handles
	// pages with more exercises than SQLite's host parameter limit.
	if len(workouts) > 0 {
		exercisesSQL := `SELECT * FROM workout_exercises WHERE deleted_at IS NULL
            AND workout_id IN (SELECT value FROM json_each(?))`
		params := []any{rowIDs(workouts)}
		if filtered {
			exercisesSQL += " AND category_id IN (SELECT value FROM json_each(?))"
			params = append(params, categories)
		}
		exercises, err := query(ctx, a.db, exercisesSQL+" ORDER BY workout_id,sort_order,id", params...)
		if err != nil {
			return nil, err
		}
		byExercise := map[any]object{}
		for _, ex := range exercises {
			ex["sets"] = []object{}
			byExercise[ex["id"]] = ex
			w := index[ex["workout_id"]]
			w["exercises"] = append(w["exercises"].([]object), ex)
		}
		if len(exercises) > 0 {
			sets, err := query(ctx, a.db, `SELECT * FROM workout_sets WHERE deleted_at IS NULL
                AND exercise_id IN (SELECT value FROM json_each(?)) ORDER BY exercise_id,sort_order,id`, rowIDs(exercises))
			if err != nil {
				return nil, err
			}
			for _, set := range sets {
				ex := byExercise[set["exercise_id"]]
				ex["sets"] = append(ex["sets"].([]object), set)
			}
		}
	}
	if detail {
		if len(workouts) == 0 {
			return nil, missing
		}
		return workouts[0], nil
	}
	return object{"rows": workouts, "total": total}, nil
}

func rowIDs(rows []object) string {
	ids := make([]any, len(rows))
	for i, row := range rows {
		ids[i] = row["id"]
	}
	encoded, _ := json.Marshal(ids)
	return string(encoded)
}
