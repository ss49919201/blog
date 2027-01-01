package web

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ss49919201/blog/internal/dbtest"
)

func do(db *sql.DB, method, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	NewHandler(db).ServeHTTP(rec, req)
	return rec
}

func TestHandler(t *testing.T) {
	valid := url.Values{"title": {"題"}, "body": {"a\r\nb"}, "publishedAt": {"2027-01-01"}}
	invalid := url.Values{"title": {""}, "body": {"残る本文"}, "publishedAt": {"2027-01-01"}}
	tests := map[string]struct {
		method, path string
		form         url.Values
		status       int
		location     string
		want         string
	}{
		"list":           {"GET", "/", nil, http.StatusOK, "", `href="/posts/id1/edit"`},
		"new":            {"GET", "/posts/new", nil, http.StatusOK, "", `action="/posts"`},
		"create invalid": {"POST", "/posts", invalid, http.StatusBadRequest, "", "残る本文"},
		"edit":           {"GET", "/posts/id1/edit", nil, http.StatusOK, "", `action="/posts/id1/delete"`},
		"edit saved":     {"GET", "/posts/id1/edit?saved=1", nil, http.StatusOK, "", "保存しました"},
		"edit missing":   {"GET", "/posts/nope/edit", nil, http.StatusNotFound, "", ""},
		"update":         {"POST", "/posts/id1", valid, http.StatusSeeOther, "/posts/id1/edit?saved=1", ""},
		"update invalid": {"POST", "/posts/id1", invalid, http.StatusBadRequest, "", "タイトルを入力してください"},
		"update missing": {"POST", "/posts/nope", valid, http.StatusNotFound, "", ""},
		"delete":         {"POST", "/posts/id1/delete", nil, http.StatusSeeOther, "/", ""},
		"delete missing": {"POST", "/posts/nope/delete", nil, http.StatusNotFound, "", ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			db := dbtest.Open(t)
			if _, err := db.Exec("INSERT INTO posts (id, title, body, published_at) VALUES ('id1', 'old', 'old', '2026-01-01')"); err != nil {
				t.Fatal(err)
			}
			rec := do(db, tt.method, tt.path, tt.form)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if got := rec.Header().Get("Location"); got != tt.location {
				t.Errorf("location = %q, want %q", got, tt.location)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body does not contain %q:\n%s", tt.want, rec.Body)
			}
		})
	}
}

// 作成後のリダイレクト先が、作った記事の編集画面になっていることを確かめる。
func TestCreate(t *testing.T) {
	db := dbtest.Open(t)
	rec := do(db, "POST", "/posts", url.Values{"title": {"題"}, "body": {"a\r\nb"}, "publishedAt": {"2027-01-01"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	page := do(db, "GET", rec.Header().Get("Location"), nil).Body.String()
	for _, want := range []string{"保存しました", `value="題"`, "a\nb</textarea>"} {
		if !strings.Contains(page, want) {
			t.Errorf("edit page does not contain %q:\n%s", want, page)
		}
	}
}

func TestFormatJST(t *testing.T) {
	if got, want := formatJST("2026-12-31T15:30:00.123Z"), "2027-01-01 00:30"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
