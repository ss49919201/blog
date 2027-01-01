// Package dbtest はテスト用のデータベースを提供する。
//
// D1 の中身は SQLite なので、SQL とマイグレーションは SQLite で確かめられる。
// D1 のドライバに固有の動作は対象外で、cf dev で確認する。
package dbtest

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// Open は migrations をすべて適用した、空のインメモリ SQLite を返す。
func Open(t *testing.T) *sql.DB {
	t.Helper()

	// D1 と同じく外部キー制約を有効にする
	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// :memory: は接続ごとに別のデータベースになるので、1 接続に固定する
	db.SetMaxOpenConns(1)

	files, err := filepath.Glob(filepath.Join(moduleRoot(t), "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("dbtest: no migrations found")
	}
	for _, f := range files { // Glob の結果は名前順
		query, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(query)); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(f), err)
		}
	}
	return db
}

// moduleRoot は go.mod のあるディレクトリを、テストの実行場所から上にたどって探す。
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("dbtest: go.mod not found")
		}
		dir = parent
	}
}
