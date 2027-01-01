// Package web は公開サイトの HTTP ハンドラを提供する。
package web

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/ss49919201/blog/internal/post"
)

//go:embed style.css
var css string

//go:embed templates.html
var templatesHTML string

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"css": func() template.CSS { return template.CSS(css) },
	// 変換済みの HTML をエスケープせずに出力する。渡すのは post.Post.BodyHTML だけにすること
	"trusted": func(s string) template.HTML { return template.HTML(s) },
	// YYYY-MM-DD -> YYYY/MM/DD
	"date": func(s string) string { return strings.ReplaceAll(s, "-", "/") },
}).Parse(templatesHTML))

// Store は公開サイトが必要とする記事の読み取り操作。
type Store interface {
	List(ctx context.Context) ([]post.Post, error)
	Get(ctx context.Context, id string) (post.Post, error)
}

// NewHandler は公開サイトのハンドラを返す。
func NewHandler(store Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		posts, err := store.List(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, "list", posts)
	})

	mux.HandleFunc("GET /{id}", func(w http.ResponseWriter, r *http.Request) {
		p, err := store.Get(r.Context(), r.PathValue("id"))
		if errors.Is(err, post.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		render(w, "detail", p)
	})

	return mux
}

func render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
