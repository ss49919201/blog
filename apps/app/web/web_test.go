package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ss49919201/blog/internal/dbtest"
)

func get(db *sql.DB, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewHandler(db).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func insert(t *testing.T, db *sql.DB, id, title, bodyHTML, publishedAt string) {
	t.Helper()
	if _, err := db.Exec(
		"INSERT INTO posts (id, title, body, body_html, published_at) VALUES (?, ?, '', ?, ?)",
		id, title, bodyHTML, publishedAt,
	); err != nil {
		t.Fatal(err)
	}
}

func TestHandler(t *testing.T) {
	db := dbtest.Open(t)
	insert(t, db, "id1", "<b>題</b>", "<p>本文</p>", "2027-01-01")

	tests := map[string]struct {
		path   string
		status int
		want   string
	}{
		"list":       {"/", http.StatusOK, `<a href="/id1">`},
		"list date":  {"/", http.StatusOK, "2027/01/01"},
		"list count": {"/", http.StatusOK, "1 entries"},
		"css":        {"/", http.StatusOK, "--accent: #d97757"},
		"detail":     {"/id1", http.StatusOK, "&lt;b&gt;題&lt;/b&gt;"},
		"body":       {"/id1", http.StatusOK, "<p>本文</p>"},
		"not found":  {"/nope", http.StatusNotFound, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := get(db, tt.path)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body does not contain %q:\n%s", tt.want, rec.Body)
			}
		})
	}
}

func TestListOrder(t *testing.T) {
	db := dbtest.Open(t)
	insert(t, db, "a", "older", "", "2026-12-01")
	insert(t, db, "b", "newest", "", "2027-01-01")
	insert(t, db, "c", "middle", "", "2026-12-15")

	body := get(db, "/").Body.String()
	newest, middle, older := strings.Index(body, "newest"), strings.Index(body, "middle"), strings.Index(body, "older")
	if newest < 0 || newest > middle || middle > older {
		t.Errorf("unexpected order: newest=%d middle=%d older=%d", newest, middle, older)
	}
}

func TestDatabaseError(t *testing.T) {
	db := dbtest.Open(t)
	db.Close()
	for _, path := range []string{"/", "/id1"} {
		rec := get(db, path)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d, want 500", path, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "sql") {
			t.Errorf("%s: error detail leaked: %s", path, rec.Body)
		}
	}
}
