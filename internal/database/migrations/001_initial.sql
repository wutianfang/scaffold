CREATE TABLE categories (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE projects (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL CHECK (trim(name) <> ''),
    category_id INTEGER NOT NULL REFERENCES categories(id),
    note TEXT,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'done')),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE items (
    id INTEGER PRIMARY KEY,
    project_id INTEGER NOT NULL REFERENCES projects(id),
    name TEXT NOT NULL CHECK (trim(name) <> ''),
    completed INTEGER NOT NULL DEFAULT 0 CHECK (completed IN (0, 1)),
    planned_date TEXT,
    completed_date TEXT,
    completed_at TEXT,
    note TEXT,
    completion_note TEXT,
    estimated_minutes INTEGER CHECK (typeof(estimated_minutes) IN ('integer','null') AND estimated_minutes >= 0),
    actual_minutes INTEGER CHECK (typeof(actual_minutes) IN ('integer','null') AND actual_minutes >= 0),
    priority INTEGER NOT NULL DEFAULT 4 CHECK (typeof(priority) = 'integer' AND priority BETWEEN 1 AND 6),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT,
    CHECK ((completed = 1 AND completed_date IS NOT NULL AND completed_date <> '')
        OR (completed = 0 AND completed_date IS NULL AND completed_at IS NULL))
);

CREATE TABLE workouts (
    id INTEGER PRIMARY KEY,
    item_id INTEGER NOT NULL REFERENCES items(id),
    training_date TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE workout_categories (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE workout_exercises (
    id INTEGER PRIMARY KEY,
    workout_id INTEGER NOT NULL REFERENCES workouts(id),
    category_id INTEGER NOT NULL REFERENCES workout_categories(id),
    name TEXT NOT NULL CHECK (trim(name) <> ''),
    note TEXT,
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE workout_sets (
    id INTEGER PRIMARY KEY,
    exercise_id INTEGER NOT NULL REFERENCES workout_exercises(id),
    weight TEXT NOT NULL CHECK (trim(weight) <> ''),
    reps TEXT,
    note TEXT,
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE saved_views (
    id INTEGER PRIMARY KEY,
    dataset_key TEXT NOT NULL,
    name TEXT NOT NULL,
    config_json TEXT NOT NULL CHECK (json_valid(config_json)),
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE app_settings (
    id INTEGER PRIMARY KEY,
    key TEXT NOT NULL,
    value_json TEXT NOT NULL CHECK (json_valid(value_json)),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE INDEX projects_status ON projects(status, created_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX items_planned ON items(completed, planned_date, priority, id) WHERE deleted_at IS NULL;
CREATE INDEX items_completed ON items(completed, completed_date DESC, priority, id) WHERE deleted_at IS NULL;
CREATE INDEX items_project ON items(project_id, completed, completed_date, id) WHERE deleted_at IS NULL;
CREATE INDEX items_created ON items(created_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX workouts_item ON workouts(item_id) WHERE deleted_at IS NULL;
CREATE INDEX workouts_date ON workouts(training_date DESC, created_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX exercises_order ON workout_exercises(workout_id, sort_order, id) WHERE deleted_at IS NULL;
CREATE INDEX sets_order ON workout_sets(exercise_id, sort_order, id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX settings_key ON app_settings(key) WHERE deleted_at IS NULL;

WITH seed(name, sort_order) AS (VALUES
    ('5. 生活大事', 5), ('6. 提升自我', 6), ('7. 运动健身', 7), ('9. 个人杂项', 9)
)
INSERT INTO categories(name, sort_order, created_at, updated_at)
SELECT name, sort_order, strftime('%Y-%m-%dT%H:%M:%f000000Z','now'), strftime('%Y-%m-%dT%H:%M:%f000000Z','now') FROM seed;

WITH seed(name, sort_order) AS (VALUES
    ('练背', 1), ('练胸', 2), ('练肩', 3), ('练手臂', 4), ('练核心', 5), ('练下肢', 6), ('有氧训练', 7)
)
INSERT INTO workout_categories(name, sort_order, created_at, updated_at)
SELECT name, sort_order, strftime('%Y-%m-%dT%H:%M:%f000000Z','now'), strftime('%Y-%m-%dT%H:%M:%f000000Z','now') FROM seed;
