package post

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound は対象の記事が存在しないことを表す。
var ErrNotFound = errors.New("post: not found")

// Store は posts テーブルを読み書きする。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// List は全記事を公開日の新しい順に返す。一覧では使わないので Body と BodyHTML は空のまま。
func (s *Store) List(ctx context.Context) ([]Post, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, published_at, updated_at FROM posts ORDER BY published_at DESC, id")
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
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

// Get は記事を 1 件返す。なければ ErrNotFound。
func (s *Store) Get(ctx context.Context, id string) (Post, error) {
	var p Post
	err := s.db.QueryRowContext(ctx,
		"SELECT id, title, body, body_html, published_at, updated_at FROM posts WHERE id = ?", id,
	).Scan(&p.ID, &p.Title, &p.Body, &p.BodyHTML, &p.PublishedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Post{}, ErrNotFound
	}
	if err != nil {
		return Post{}, fmt.Errorf("get post: %w", err)
	}
	return p, nil
}

// Create は記事を追加し、採番した ID を返す。bodyHTML は in.Body を変換した HTML。
func (s *Store) Create(ctx context.Context, in Input, bodyHTML string) (string, error) {
	id := newUUID()
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO posts (id, title, body, body_html, published_at) VALUES (?, ?, ?, ?, ?)",
		id, in.Title, in.Body, bodyHTML, in.PublishedAt,
	); err != nil {
		return "", fmt.Errorf("create post: %w", err)
	}
	return id, nil
}

// Update は記事を上書きする。bodyHTML は in.Body を変換した HTML。なければ ErrNotFound。
func (s *Store) Update(ctx context.Context, id string, in Input, bodyHTML string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE posts
		    SET title = ?, body = ?, body_html = ?, published_at = ?,
		        updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		  WHERE id = ?`,
		in.Title, in.Body, bodyHTML, in.PublishedAt, id)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return requireAffected(res)
}

// Delete は記事を削除する。なければ ErrNotFound。
func (s *Store) Delete(ctx context.Context, id string) error {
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
		return ErrNotFound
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
