# 合成示例

“今天练背，坐姿划船 20kg × 12 × 2，第二组力竭。” 已确认分类 ID 为 1 时，可以用 `create_workout` 预览：

```json
{"request_id":"example-01","dry_run":true,"name":"练背","exercises":[{"category_id":1,"name":"坐姿划船","sets":[{"weight":"20kg","reps":"12"},{"weight":"20kg","reps":"12","note":"力竭"}]}]}
```

“上一组实际做了 10 个。” 确认训练、动作、组和版本后，用 `update_exercise` 预览：

```json
{"request_id":"example-02","dry_run":true,"workout_id":11,"exercise_id":22,"version":"example-version","sets":[{"set_id":33,"reps":"10"}]}
```

所有 ID 均为示例。实际调用用新的请求 ID 和服务返回的实体 ID、版本。
