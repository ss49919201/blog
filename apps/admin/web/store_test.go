package web

import (
	"errors"
	"regexp"
	"slices"
	"testing"

	"github.com/ss49919201/blog/apps/admin/internal/domain"
	"github.com/ss49919201/blog/internal/dbtest"
)

func TestStoreCreateAndGet(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}

	id, err := s.create(ctx, mustParse(t, domain.PostInput{Title: "題", Body: "**本文**", PublishedAt: "2027-01-01"}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.UpdatedAt == "" {
		t.Error("UpdatedAt is empty")
	}
	got.UpdatedAt = ""
	want := savedPost{ID: id, Title: "題", Body: "**本文**", PublishedAt: "2027-01-01"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestStoreList(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}

	for _, date := range []string{"2026-12-01", "2027-01-01", "2026-12-15"} {
		if _, err := s.create(ctx, mustParse(t, domain.PostInput{Title: date, Body: "b", PublishedAt: date})); err != nil {
			t.Fatal(err)
		}
	}
	posts, err := s.list(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range posts {
		got = append(got, p.Title)
	}
	if want := []string{"2027-01-01", "2026-12-15", "2026-12-01"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestStoreUpdate(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}

	id, err := s.create(ctx, mustParse(t, domain.PostInput{Title: "old", Body: "old", PublishedAt: "2026-01-01"}))
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.create(ctx, mustParse(t, domain.PostInput{Title: "other", Body: "other", PublishedAt: "2026-01-01"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.update(ctx, id, mustParse(t, domain.PostInput{Title: "new", Body: "new", PublishedAt: "2027-01-01"})); err != nil {
		t.Fatal(err)
	}

	got, err := s.get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	got.UpdatedAt = ""
	if want := (savedPost{ID: id, Title: "new", Body: "new", PublishedAt: "2027-01-01"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got, err := s.get(ctx, other); err != nil || got.Title != "other" {
		t.Errorf("other post changed: %+v, %v", got, err)
	}
}

func TestStoreDelete(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}

	id, err := s.create(ctx, mustParse(t, domain.PostInput{Title: "t", Body: "b", PublishedAt: "2027-01-01"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.get(ctx, id); !errors.Is(err, errNotFound) {
		t.Errorf("err = %v, want errNotFound", err)
	}
}

func TestStoreNotFound(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}

	_, getErr := s.get(ctx, "nope")
	for name, err := range map[string]error{
		"get":    getErr,
		"update": s.update(ctx, "nope", mustParse(t, domain.PostInput{Title: "t", Body: "b", PublishedAt: "2027-01-01"})),
		"delete": s.delete(ctx, "nope"),
	} {
		if !errors.Is(err, errNotFound) {
			t.Errorf("%s: err = %v, want errNotFound", name, err)
		}
	}
}

// 公開サイトは body_html だけを表示するので、本文と必ず一緒に更新されることを確かめる。
func TestStoreSavesBodyHTML(t *testing.T) {
	ctx := t.Context()
	s := &store{db: dbtest.Open(t)}
	bodyHTML := func(id string) (html string) {
		t.Helper()
		if err := s.db.QueryRow("SELECT body_html FROM posts WHERE id = ?", id).Scan(&html); err != nil {
			t.Fatal(err)
		}
		return html
	}

	id, err := s.create(ctx, mustParse(t, domain.PostInput{Title: "t", Body: "**a**", PublishedAt: "2027-01-01"}))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := bodyHTML(id), "<p><strong>a</strong></p>\n"; got != want {
		t.Errorf("create: got %q, want %q", got, want)
	}
	if err := s.update(ctx, id, mustParse(t, domain.PostInput{Title: "t", Body: "~~b~~", PublishedAt: "2027-01-01"})); err != nil {
		t.Fatal(err)
	}
	if got, want := bodyHTML(id), "<p><del>b</del></p>\n"; got != want {
		t.Errorf("update: got %q, want %q", got, want)
	}
}

func mustParse(t *testing.T, in domain.PostInput) domain.PostContent {
	t.Helper()
	c, err := domain.ParsePost(in)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewUUID(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if id := newUUID(); !re.MatchString(id) {
		t.Errorf("invalid UUID v4: %s", id)
	}
}
