package web

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ss49919201/blog/apps/admin/internal/domain"
)

// errNotFound は対象の記事が存在しないことを表す。
var errNotFound = errors.New("post not found")

// savedPost は保存済みの記事。画面に出すだけなので検証済みの型にはしない。
type savedPost struct {
	ID          string
	Title       string
	Body        string // Markdown
	PublishedAt string // YYYY-MM-DD
	UpdatedAt   string // UTC の ISO 8601
}

// store は posts テーブルを読み書きする。
type store struct {
	db *sql.DB
}

// list は全記事を公開日の新しい順に返す。一覧では使わないので Body は空のまま。
func (s *store) list(ctx context.Context) ([]savedPost, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, published_at, updated_at FROM posts ORDER BY published_at DESC, id")
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	var posts []savedPost
	for rows.Next() {
		var p savedPost
		if err := rows.Scan(&p.ID, &p.Title, &p.PublishedAt, &p.UpdatedAt); err != nil {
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
func (s *store) get(ctx context.Context, id string) (savedPost, error) {
	var p savedPost
	err := s.db.QueryRowContext(ctx,
		"SELECT id, title, body, published_at, updated_at FROM posts WHERE id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Body, &p.PublishedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return savedPost{}, errNotFound
	}
	if err != nil {
		return savedPost{}, fmt.Errorf("get post: %w", err)
	}
	return p, nil
}

// create は記事を追加し、採番した ID を返す。
func (s *store) create(ctx context.Context, c domain.PostContent) (string, error) {
	id := newUUID()
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO posts (id, title, body, body_html, published_at) VALUES (?, ?, ?, ?, ?)",
		id, c.Title().String(), c.Body().Markdown(), c.Body().HTML(), c.PublishedAt().String(),
	); err != nil {
		return "", fmt.Errorf("create post: %w", err)
	}
	return id, nil
}

// update は記事を上書きする。なければ errNotFound。
func (s *store) update(ctx context.Context, id string, c domain.PostContent) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE posts
		    SET title = ?, body = ?, body_html = ?, published_at = ?,
		        updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		  WHERE id = ?`,
		c.Title().String(), c.Body().Markdown(), c.Body().HTML(), c.PublishedAt().String(), id)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return requireAffected(res)
}

// delete は記事を削除する。なければ errNotFound。
func (s *store) delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}
	return requireAffected(res)
}

func requireAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errNotFound
	}
	return nil
}

// newUUID は UUID v4 を生成する。
func newUUID() string {
	var b [16]byte
	rand.Read(b[:]) // crypto/rand.Read はエラーを返さない
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
