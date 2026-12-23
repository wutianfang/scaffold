// Package database opens Scaffold's SQLite database and applies embedded migrations.
package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Timestamp keeps UTC strings lexicographically sortable even at whole seconds.
func Timestamp(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000000000Z")
}

func Open(path string) (*sql.DB, error) {
	if path == "" {
		return nil, errors.New("请指定数据库路径")
	}
	dsn := path
	if path != ":memory:" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0700); err != nil {
			return nil, err
		}
		// File URIs keep '?' and '#' in filenames separate from driver options.
		uri := filepath.ToSlash(abs)
		if !strings.HasPrefix(uri, "/") {
			uri = "/" + uri
		}
		dsn = (&url.URL{Scheme: "file", Path: uri}).String()
	}
	db, err := sql.Open("sqlite", dsn+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(8)
	}
	if err := initialize(db, path); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

//go:embed migrations/*.sql
var migrations embed.FS

func initialize(db *sql.DB, path string) error {
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > len(files) {
		return fmt.Errorf("不支持数据库版本 %d，当前支持到版本 %d", version, len(files))
	}
	if path != ":memory:" {
		var journal string
		if err := db.QueryRow("PRAGMA journal_mode = WAL").Scan(&journal); err != nil {
			return err
		}
		if journal != "wal" {
			return errors.New("数据库无法启用 WAL")
		}
		if version < len(files) {
			var existing bool
			if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_schema)").Scan(&existing); err != nil {
				return err
			}
			if existing {
				backup := fmt.Sprintf("%s-v%d-%d.bak", path, version, time.Now().UnixNano())
				if _, err := db.Exec("VACUUM INTO ?", backup); err != nil {
					return fmt.Errorf("升级前备份失败: %w", err)
				}
			}
		}
	}
	for i := version; i < len(files); i++ {
		name := files[i].Name()
		if !strings.HasPrefix(name, fmt.Sprintf("%03d_", i+1)) {
			return fmt.Errorf("迁移文件编号错误: %s", name)
		}
		script, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if err := migrate(db, i+1, string(script)); err != nil {
			return fmt.Errorf("迁移 %s 失败: %w", name, err)
		}
	}
	return nil
}

func migrate(db *sql.DB, version int, script string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var current int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return err
	}
	if current != version-1 {
		return errors.New("数据库版本已变更，请重新打开")
	}
	if _, err := tx.Exec(script); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}
