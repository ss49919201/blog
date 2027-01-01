package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ss49919201/blog/internal/post"
)

type fakeStore map[string]post.Post

func (s fakeStore) List(context.Context) ([]post.Post, error) {
	var posts []post.Post
	for _, p := range s {
		posts = append(posts, p)
	}
	return posts, nil
}

func (s fakeStore) Get(_ context.Context, id string) (post.Post, error) {
	p, ok := s[id]
	if !ok {
		return post.Post{}, post.ErrNotFound
	}
	return p, nil
}

func (s fakeStore) Create(ctx context.Context, in post.Input, bodyHTML string) (string, error) {
	s["new-id"] = post.Post{}
	return "new-id", s.Update(ctx, "new-id", in, bodyHTML)
}

func (s fakeStore) Update(_ context.Context, id string, in post.Input, bodyHTML string) error {
	if _, ok := s[id]; !ok {
		return post.ErrNotFound
	}
	s[id] = post.Post{ID: id, Title: in.Title, Body: in.Body, BodyHTML: bodyHTML, PublishedAt: in.PublishedAt}
	return nil
}

func (s fakeStore) Delete(_ context.Context, id string) error {
	if _, ok := s[id]; !ok {
		return post.ErrNotFound
	}
	delete(s, id)
	return nil
}

func do(s fakeStore, method, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	NewHandler(s).ServeHTTP(rec, req)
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
		"create":         {"POST", "/posts", valid, http.StatusSeeOther, "/posts/new-id/edit?saved=1", ""},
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
			s := fakeStore{"id1": {ID: "id1", Title: "old", Body: "old", PublishedAt: "2026-01-01"}}
			rec := do(s, tt.method, tt.path, tt.form)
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

func TestSaveConvertsMarkdown(t *testing.T) {
	form := url.Values{"title": {"題"}, "body": {"**太字**"}, "publishedAt": {"2027-01-01"}}
	s := fakeStore{"id1": {ID: "id1"}}
	do(s, "POST", "/posts", form)
	do(s, "POST", "/posts/id1", form)
	for _, id := range []string{"new-id", "id1"} {
		if got, want := s[id].BodyHTML, "<p><strong>太字</strong></p>\n"; got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
		if got, want := s[id].Body, "**太字**"; got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
}

func TestFormatJST(t *testing.T) {
	if got, want := formatJST("2026-12-31T15:30:00.123Z"), "2027-01-01 00:30"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
