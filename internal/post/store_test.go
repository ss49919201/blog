package post

import (
	"errors"
	"slices"
	"testing"

	"github.com/ss49919201/blog/internal/dbtest"
)

func TestStoreCreateAndGet(t *testing.T) {
	ctx := t.Context()
	s := NewStore(dbtest.Open(t))

	id, err := s.Create(ctx, Input{Title: "題", Body: "**本文**", PublishedAt: "2027-01-01"}, "<p>本文</p>")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.UpdatedAt == "" {
		t.Error("UpdatedAt is empty")
	}
	got.UpdatedAt = ""
	want := Post{ID: id, Title: "題", Body: "**本文**", BodyHTML: "<p>本文</p>", PublishedAt: "2027-01-01"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestStoreList(t *testing.T) {
	ctx := t.Context()
	s := NewStore(dbtest.Open(t))

	for _, date := range []string{"2026-12-01", "2027-01-01", "2026-12-15"} {
		if _, err := s.Create(ctx, Input{Title: date, Body: "b", PublishedAt: date}, ""); err != nil {
			t.Fatal(err)
		}
	}
	posts, err := s.List(ctx)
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
	s := NewStore(dbtest.Open(t))

	id, err := s.Create(ctx, Input{Title: "old", Body: "old", PublishedAt: "2026-01-01"}, "old")
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.Create(ctx, Input{Title: "other", Body: "other", PublishedAt: "2026-01-01"}, "other")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(ctx, id, Input{Title: "new", Body: "new", PublishedAt: "2027-01-01"}, "<p>new</p>"); err != nil {
		t.Fatal(err)
	}

	got, err := s.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	got.UpdatedAt = ""
	if want := (Post{ID: id, Title: "new", Body: "new", BodyHTML: "<p>new</p>", PublishedAt: "2027-01-01"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if got, err := s.Get(ctx, other); err != nil || got.Title != "other" {
		t.Errorf("other post changed: %+v, %v", got, err)
	}
}

func TestStoreDelete(t *testing.T) {
	ctx := t.Context()
	s := NewStore(dbtest.Open(t))

	id, err := s.Create(ctx, Input{Title: "t", Body: "b", PublishedAt: "2027-01-01"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestStoreNotFound(t *testing.T) {
	ctx := t.Context()
	s := NewStore(dbtest.Open(t))

	_, getErr := s.Get(ctx, "nope")
	for name, err := range map[string]error{
		"Get":    getErr,
		"Update": s.Update(ctx, "nope", Input{Title: "t", Body: "b", PublishedAt: "2027-01-01"}, ""),
		"Delete": s.Delete(ctx, "nope"),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}
