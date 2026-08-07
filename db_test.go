package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE users (id INTEGER, name TEXT, active INTEGER)")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users VALUES (1, 'alice', 1), (2, 'bob', 0)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestListTables(t *testing.T) {
	db := openTestDB(t)
	tables, err := listTables(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0] != "users" {
		t.Errorf("期望 [users], 得到 %v", tables)
	}
}

func TestTableSchema(t *testing.T) {
	db := openTestDB(t)
	cols, err := tableSchema(db, "users")
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 3 {
		t.Errorf("users 应有 3 列, 得到 %v", cols)
	}
}

func TestPreview(t *testing.T) {
	db := openTestDB(t)
	cols, rows, err := preview(db, "users", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 3 || len(rows) != 2 {
		t.Errorf("预览结果不对: %v %v", cols, rows)
	}
	if rows[0][1] != "alice" {
		t.Errorf("第一行 name 应为 alice, 得到 %q", rows[0][1])
	}
}

func TestRunQuery(t *testing.T) {
	db := openTestDB(t)
	cols, rows, err := runQuery(db, "SELECT name FROM users WHERE active=1")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0][0] != "alice" {
		t.Errorf("查询不对: %v", rows)
	}
	_ = cols
}

func TestRunQueryRejectsWrite(t *testing.T) {
	db := openTestDB(t)
	if _, _, err := runQuery(db, "DROP TABLE users"); err == nil {
		t.Error("应拒绝非 SELECT 语句")
	}
}

func TestValidIdent(t *testing.T) {
	if !validIdent("users_1") {
		t.Error("合法标识符应返回 true")
	}
	if validIdent("users; DROP") || validIdent("") {
		t.Error("非法标识符应返回 false")
	}
}

var _ = os.Remove
