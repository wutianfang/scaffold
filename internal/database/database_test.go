package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func openTestDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func execSQL(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func TestOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "local #1", "测试.db")
	db := openTestDB(t, path)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, path)
	var journal string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journal); err != nil || journal != "wal" {
		t.Fatalf("journal %q, err %v", journal, err)
	}
	for query, want := range map[string]int{
		"PRAGMA user_version":                                   2,
		"SELECT count(*) FROM categories":                       4,
		"SELECT count(*) FROM workout_categories":               7,
		"SELECT count(*) FROM projects":                         0,
		"SELECT count(*) FROM sqlite_schema WHERE type='table'": 10,
	} {
		var got int
		if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: got %d, want %d, err %v", query, got, want, err)
		}
	}
	for range 2 {
		conn, err := db.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		var enabled bool
		if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&enabled); err != nil || !enabled {
			t.Fatalf("foreign keys %v err %v", enabled, err)
		}
	}
}

func TestMigrationRollbackAndRefuseDowngrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	db := openTestDB(t, path)
	if err := migrate(db, 3, "CREATE TABLE partial(x); INSERT INTO missing VALUES (2)"); err == nil {
		t.Fatal("invalid migration succeeded")
	}
	var version, found int
	if err := db.QueryRow("SELECT user_version, (SELECT count(*) FROM sqlite_schema WHERE name='partial') FROM pragma_user_version").Scan(&version, &found); err != nil || version != 2 || found != 0 {
		t.Fatalf("partial migration, version=%d found=%d err=%v", version, found, err)
	}
	execSQL(t, db, "PRAGMA user_version=999")
	db.Close()
	if newer, err := Open(path); err == nil {
		newer.Close()
		t.Fatal("opened a newer database")
	}
}

func TestSnapshotBeforeUpgrade(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	db := openTestDB(t, path)
	// Simulate an existing, unversioned table that conflicts with migration 1.
	execSQL(t, db, "PRAGMA user_version=0")
	execSQL(t, db, "INSERT INTO projects(name,category_id,created_at,updated_at) VALUES('test',1,'t','t')")
	db.Close()
	if conflict, err := Open(path); err == nil {
		conflict.Close()
		t.Fatal("migration should fail on an existing schema")
	}
	backups, err := filepath.Glob(path + "-v0-*.bak")
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected one backup, got %v (%v)", backups, err)
	}
	snapshot, err := sql.Open("sqlite", backups[0])
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	var count int
	if err := snapshot.QueryRow("SELECT count(*) FROM projects").Scan(&count); err != nil || count != 1 {
		t.Fatalf("snapshot project count %d, err %v", count, err)
	}
}

func TestConstraints(t *testing.T) {
	db := openTestDB(t, ":memory:")
	execSQL(t, db, `INSERT INTO projects(name,category_id,created_at,updated_at) VALUES('测试',1,'t','t')`)
	execSQL(t, db, `INSERT INTO items(name,project_id,created_at,updated_at) VALUES('重复',1,'t','t'),('重复',1,'t','t')`)
	const workout = `INSERT INTO workouts(item_id,training_date,created_at,updated_at) VALUES(1,'2026-01-01','t','t')`
	execSQL(t, db, workout)
	for _, query := range []string{
		workout,
		"UPDATE items SET project_id=99",
		"UPDATE items SET priority=7",
		"UPDATE items SET estimated_minutes=-1",
		"UPDATE items SET actual_minutes=0.1",
		"UPDATE items SET completed=1",
		"UPDATE items SET completed_at='t'",
		"UPDATE items SET completed_date='2026-01-01'",
	} {
		if _, err := db.Exec(query); err == nil {
			t.Errorf("accepted: %s", query)
		}
	}
	execSQL(t, db, "UPDATE workouts SET deleted_at='t'")
	execSQL(t, db, workout)
}

func TestTimestamp(t *testing.T) {
	stamp := Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("UTC+8", 8*3600)))
	if stamp != "2025-12-31T16:00:00.000000000Z" {
		t.Fatal(stamp)
	}
}

func TestUpgradeWithData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	v1, err := migrations.ReadFile("migrations/001_initial.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(db, 1, string(v1)); err != nil {
		t.Fatal(err)
	}
	execSQL(t, db, "INSERT INTO projects(name,category_id,created_at,updated_at) VALUES('v1',1,'t','t')")
	execSQL(t, db, "INSERT INTO items(name,project_id,created_at,updated_at) VALUES('test',1,'t','t')")
	execSQL(t, db, "INSERT INTO workouts(item_id,training_date,created_at,updated_at) VALUES(1,'2026-01-01','t','t')")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTestDB(t, path)
	var n int
	if err := db.QueryRow("SELECT count(*) FROM workouts WHERE item_id=1 AND training_date='2026-01-01'").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err := db.QueryRow("SELECT count(*) FROM workout_requests").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	files, err := filepath.Glob(path + "-v1-*.bak")
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
}
