package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
)

var errNotFound = errors.New("post not found")

// post は公開サイトに表示する記事。
type post struct {
	ID          string
	Title       string
	BodyHTML    template.HTML // 管理サイトが変換した HTML。エスケープせずに表示する
	PublishedAt string        // YYYY-MM-DD
}

// store は公開サイトに出してよい記事だけを返す。posts テーブルへの書き込みはしない。
type store struct {
	db *sql.DB
}

// list は記事を公開日の新しい順に返す。一覧では使わないので BodyHTML は空のまま。
func (s *store) list(ctx context.Context) ([]post, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, published_at FROM posts ORDER BY published_at DESC, id")
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	var posts []post
	for rows.Next() {
		var p post
		if err := rows.Scan(&p.ID, &p.Title, &p.PublishedAt); err != nil {
			return nil, fmt.Errorf("list posts: %w", err)
		}
		posts = append(posts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	return posts, nil
}

// get は記事を 1 件返す。なければ errNotFound。
func (s *store) get(ctx context.Context, id string) (post, error) {
	var p post
	err := s.db.QueryRowContext(ctx,
		"SELECT id, title, body_html, published_at FROM posts WHERE id = ?", id,
	).Scan(&p.ID, &p.Title, &p.BodyHTML, &p.PublishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return post{}, errNotFound
	}
	if err != nil {
		return post{}, fmt.Errorf("get post: %w", err)
	}
	return p, nil
}
