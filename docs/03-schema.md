# 03　SQLite 数据模型

所有表有 `id INTEGER PRIMARY KEY`、`created_at`、`updated_at`、可空 `deleted_at`。时间戳统一 UTC，采用固定精度 ISO 8601 文本，业务日期用北京时间 YYYY-MM-DD。布尔以 0/1 存储。所有关系依赖 ID，名称只是显示值。除下文标注外字段必填，问号代表可空。以下是设计契约，实际迁移随应用交付。

| 表 | 业务列及约束 |
| --- | --- |
| categories | name TEXT，sort_order INTEGER。保留原分类名称中的数字前缀，顺序单列存储 |
| projects | name TEXT，category_id → categories，note TEXT?，status TEXT 取 active 或 done |
| items | project_id → projects，name TEXT，completed INTEGER，planned_date TEXT?，completed_date TEXT?，completed_at TEXT?，note TEXT?，completion_note TEXT?，estimated_minutes INTEGER?，actual_minutes INTEGER?，priority INTEGER 默认 4 |
| workouts | item_id → items，training_date TEXT。每条有效事项最多一条有效训练 |
| workout_categories | name TEXT，sort_order INTEGER |
| workout_exercises | workout_id → workouts，category_id → workout_categories，name TEXT，note TEXT?，sort_order INTEGER |
| workout_sets | exercise_id → workout_exercises，weight TEXT，reps TEXT?，note TEXT?，sort_order INTEGER |
| workout_requests | request_id TEXT 唯一，payload_hash TEXT，receipt TEXT（JSON）。v2 新增，用于 MCP 写入重试，详见 [健身 MCP](06-mcp.md) |
| saved_views | dataset_key TEXT，name TEXT，config_json TEXT，sort_order INTEGER，配置含格式版本号 |
| app_settings | key TEXT，value_json TEXT。有效 key 唯一，保存特殊项目 ID、显示偏好等 |

```text
categories ──< projects ──< items ── 0..1 workouts
                                             │
workout_categories ──< workout_exercises >────┘
                              │
                              └──< workout_sets
```

## 完整性

- items 只有主键唯一，无名称、日期或业务组合唯一键。优先级在 1 至 6 之间，分钟非负，文字字段按实际需求允许空白备注。已完成必须有 completed_date，取消完成时两个完成字段都为空。日期通过 Go 严格解析。
- 项目和事项没有状态联动。创建训练时同一事务创建事项及训练，用 app_settings 中的健身项目 ID 校验。日期和状态互不强制联动。动作必须选择现有健身分类。重量按文本保存，序号与时间分离，排序相同用 ID 打破平局。
- 每次连接启用外键，写入事务检查父行仍有效。只更新 deleted_at 和 updated_at，禁止物理级联删除。项目含有效事项时返回 409。建议对绑定的特殊项目要求先变更绑定。类别无管理 API。
- 建议训练和对应事项共用删除确认，明确列出受影响动作和组，确认后同事务软删整棵明细。删除动作连同其组软删，删除单组只影响本组。**此为待验证的删除设计，原型不执行训练级联删除。** 取消完成绝不触发删除。

## 索引与升级

索引优先限定 `WHERE deleted_at IS NULL`，按查询计划迭代。为 items 建 (completed, planned_date, priority, id)、(completed, completed_date DESC, priority, id)、(project_id, completed, completed_date, id)、(created_at DESC, id DESC)。为 projects 建 (status, created_at DESC, id DESC)。workouts 按 item_id 建有效行唯一索引，按 (training_date DESC, created_at DESC, id DESC) 排序。动作和组分别按 (父 ID, sort_order, id) 索引。

初始化启用 WAL，短事务、写入串行、设置有限 busy_timeout。单文件部署须区分可执行文件与可写数据库目录，运行中存在 WAL/SHM。备份用 SQLite 一致性快照或停机检查点后的完整副本，避免只复制活动主文件。

按编号嵌入迁移 SQL，使用 [PRAGMA user_version](https://sqlite.org/pragma.html#pragma_user_version) 记录结构版本，无迁移记录表。启动检查版本，升级前备份，每步迁移与版本更新同一事务。失败回滚并停止，遇到更高版本拒绝降级打开。一次性数据导入独立执行，不挂在服务启动路径。
