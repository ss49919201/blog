// Package web は管理サイトの HTTP ハンドラを提供する。
package web

import (
	"bytes"
	"database/sql"
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/ss49919201/blog/apps/admin/internal/domain"
)

//go:embed style.css
var css string

//go:embed templates.html
var templatesHTML string

var jst = time.FixedZone("JST", 9*60*60)

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"css":     func() template.CSS { return template.CSS(css) },
	"jst":     formatJST,
	"message": message,
}).Parse(templatesHTML))

// formData は新規作成・編集フォームの表示内容。
type formData struct {
	Action string
	Input  domain.PostInput
	Errors []domain.Violation
	Saved  bool
}

type handler struct {
	store *store
}

// NewHandler は管理サイトのハンドラを返す。
func NewHandler(db *sql.DB) http.Handler {
	h := &handler{store: &store{db: db}}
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
	posts, err := h.store.list(r.Context())
	if err != nil {
		handleError(w, r, err)
		return
	}
	render(w, http.StatusOK, "list", posts)
}

func (h *handler) new(w http.ResponseWriter, r *http.Request) {
	render(w, http.StatusOK, "new", formData{
		Action: "/posts",
		Input:  domain.PostInput{PublishedAt: time.Now().In(jst).Format(time.DateOnly)},
	})
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := parseInput(w, r)
	if !ok {
		return
	}
	c, err := domain.ParsePost(in)
	if invalid, ok := errors.AsType[*domain.InvalidError](err); ok {
		render(w, http.StatusBadRequest, "new", formData{Action: "/posts", Input: in, Errors: invalid.Violations})
		return
	}
	if err != nil {
		handleError(w, r, err)
		return
	}
	id, err := h.store.create(r.Context(), c)
	if err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, postPath(id)+"/edit?saved=1", http.StatusSeeOther)
}

func (h *handler) edit(w http.ResponseWriter, r *http.Request) {
	p, err := h.store.get(r.Context(), r.PathValue("id"))
	if err != nil {
		handleError(w, r, err)
		return
	}
	render(w, http.StatusOK, "edit", formData{
		Action: postPath(p.ID),
		Input:  domain.PostInput{Title: p.Title, Body: p.Body, PublishedAt: p.PublishedAt},
		Saved:  r.URL.Query().Get("saved") == "1",
	})
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	in, ok := parseInput(w, r)
	if !ok {
		return
	}
	c, err := domain.ParsePost(in)
	if invalid, ok := errors.AsType[*domain.InvalidError](err); ok {
		render(w, http.StatusBadRequest, "edit", formData{Action: postPath(id), Input: in, Errors: invalid.Violations})
		return
	}
	if err != nil {
		handleError(w, r, err)
		return
	}
	if err := h.store.update(r.Context(), id, c); err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, postPath(id)+"/edit?saved=1", http.StatusSeeOther)
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.store.delete(r.Context(), r.PathValue("id")); err != nil {
		handleError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func postPath(id string) string {
	return "/posts/" + id
}

// parseInput はフォームの値を読み取る。読み取れなければ 400 を返して false を返す。
func parseInput(w http.ResponseWriter, r *http.Request) (domain.PostInput, bool) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return domain.PostInput{}, false
	}
	return domain.PostInput{
		Title:       r.PostForm.Get("title"),
		Body:        r.PostForm.Get("body"),
		PublishedAt: r.PostForm.Get("publishedAt"),
	}, true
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
	if errors.Is(err, errNotFound) {
		http.NotFound(w, r)
		return
	}
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

func message(v domain.Violation) string {
	switch v {
	case domain.TitleBlank:
		return "タイトルを入力してください"
	case domain.BodyBlank:
		return "本文を入力してください"
	case domain.DateInvalid:
		return "公開日を正しく入力してください"
	}
	return "入力内容を確認してください"
}
