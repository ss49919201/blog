// Package web は管理サイトの HTTP ハンドラを提供する。
package web

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/ss49919201/blog/internal/markdown"
	"github.com/ss49919201/blog/internal/post"
)

//go:embed style.css
var css string

//go:embed templates.html
var templatesHTML string

var jst = time.FixedZone("JST", 9*60*60)

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"css": func() template.CSS { return template.CSS(css) },
	"jst": formatJST,
}).Parse(templatesHTML))

// Store は管理サイトが必要とする記事の操作。
type Store interface {
	List(ctx context.Context) ([]post.Post, error)
	Get(ctx context.Context, id string) (post.Post, error)
	Create(ctx context.Context, in post.Input, bodyHTML string) (string, error)
	Update(ctx context.Context, id string, in post.Input, bodyHTML string) error
	Delete(ctx context.Context, id string) error
}

// formData は新規作成・編集フォームの表示内容。
type formData struct {
	Action string
	Input  post.Input
	Errors []string
	Saved  bool
}

type handler struct {
	store Store
}

// NewHandler は管理サイトのハンドラを返す。
func NewHandler(store Store) http.Handler {
	h := &handler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.list)
	mux.HandleFunc("GET /posts/new", h.new)
	mux.HandleFunc("POST /posts", h.create)
	mux.HandleFunc("GET /posts/{id}/edit", h.edit)
	mux.HandleFunc("POST /posts/{id}", h.update)
	mux.HandleFunc("POST /posts/{id}/delete", h.delete)
	return mux
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	posts, err := h.store.List(r.Context())
	if err != nil {
		handleError(w, r, err)
		return
	}
	render(w, http.StatusOK, "list", posts)
}

func (h *handler) new(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "new", formData{
		Action: "/posts",
		Input:  post.Input{PublishedAt: time.Now().In(jst).Format(time.DateOnly)},
	})
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := parseInput(w, r)
	if !ok {
		return
	}
	if errs := in.Validate(); len(errs) > 0 {
		render(w, http.StatusBadRequest, "new", formData{Action: "/posts", Input: in, Errors: errs})
		return
	}
	bodyHTML, err := markdown.ToHTML(in.Body)
	if err != nil {
		handleError(w, r, err)
		return
	}
	id, err := h.store.Create(r.Context(), in, bodyHTML)
	if err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, postPath(id)+"/edit?saved=1", http.StatusSeeOther)
}

func (h *handler) edit(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		handleError(w, r, err)
		return
	}
	render(w, http.StatusOK, "edit", formData{
		Action: postPath(p.ID),
		Input:  post.Input{Title: p.Title, Body: p.Body, PublishedAt: p.PublishedAt},
		Saved:  r.URL.Query().Get("saved") == "1",
	})
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	in, ok := parseInput(w, r)
	if !ok {
		return
	}
	if errs := in.Validate(); len(errs) > 0 {
		render(w, http.StatusBadRequest, "edit", formData{Action: postPath(id), Input: in, Errors: errs})
		return
	}
	bodyHTML, err := markdown.ToHTML(in.Body)
	if err != nil {
		handleError(w, r, err)
		return
	}
	if err := h.store.Update(r.Context(), id, in, bodyHTML); err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, postPath(id)+"/edit?saved=1", http.StatusSeeOther)
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Delete(r.Context(), r.PathValue("id")); err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func postPath(id string) string {
	return "/posts/" + id
}

// parseInput はフォームの値を読み取る。読み取れなければ 400 を返して false を返す。
func parseInput(w http.ResponseWriter, r *http.Request) (post.Input, bool) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return post.Input{}, false
	}
	return post.Input{
		Title:       r.PostForm.Get("title"),
		Body:        r.PostForm.Get("body"),
		PublishedAt: r.PostForm.Get("publishedAt"),
	}.Normalize(), true
}

// formatJST は UTC の ISO 8601 を日本時間の読みやすい形にする。
func formatJST(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.In(jst).Format("2006-01-02 15:04")
}

func render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		log.Print(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

func handleError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, post.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
