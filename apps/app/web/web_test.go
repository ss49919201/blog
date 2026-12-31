package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ss49919201/blog/internal/post"
)

type fakeStore struct {
	posts []post.Post
	err   error
}

func (s fakeStore) List(context.Context) ([]post.Post, error) { return s.posts, s.err }

func (s fakeStore) Get(_ context.Context, id string) (post.Post, error) {
	for _, p := range s.posts {
		if p.ID == id {
			return p, nil
		}
	}
	return post.Post{}, errors.Join(s.err, post.ErrNotFound)
}

func TestHandler(t *testing.T) {
	ok := fakeStore{posts: []post.Post{{ID: "id1", Title: "<b>題</b>", Body: "本文 <script>", PublishedAt: "2027-01-01"}}}
	tests := map[string]struct {
		store  fakeStore
		path   string
		status int
		want   string
	}{
		"list":        {ok, "/", http.StatusOK, `<a href="/id1">`},
		"list date":   {ok, "/", http.StatusOK, "2027/01/01"},
		"list count":  {ok, "/", http.StatusOK, "1 entries"},
		"css":         {ok, "/", http.StatusOK, "--accent: #d97757"},
		"detail":      {ok, "/id1", http.StatusOK, "&lt;b&gt;題&lt;/b&gt;"},
		"escape body": {ok, "/id1", http.StatusOK, "本文 &lt;script&gt;"},
		"not found":   {ok, "/nope", http.StatusNotFound, ""},
		"error":       {fakeStore{err: errors.New("boom")}, "/", http.StatusInternalServerError, "Internal Server Error"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			NewHandler(tt.store).ServeHTTP(rec, httptest.NewRequest("GET", tt.path, nil))
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("body does not contain %q:\n%s", tt.want, rec.Body)
			}
		})
	}
}
