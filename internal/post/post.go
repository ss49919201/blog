// Package post は記事のモデルと D1 への読み書きを提供する。
package post

import (
	"strings"
	"time"
)

// Post は 1 件の記事。
type Post struct {
	ID          string
	Title       string
	Body        string // Markdown
	BodyHTML    string // Body を変換した HTML
	PublishedAt string // YYYY-MM-DD。タイムゾーン変換を挟まないよう文字列で持つ
	UpdatedAt   string // UTC の ISO 8601
}

// Input は記事の作成・更新時の入力値。
type Input struct {
	Title       string
	Body        string // Markdown
	PublishedAt string
}

// Normalize は前後の空白や改行コードを揃えた Input を返す。
func (in Input) Normalize() Input {
	return Input{
		Title: strings.TrimSpace(in.Title),
		// 本文は先頭のインデントなども意味を持つので、改行コードだけ揃える
		Body:        strings.ReplaceAll(in.Body, "\r\n", "\n"),
		PublishedAt: in.PublishedAt,
	}
}

// Validate は入力エラーのメッセージを返す。問題がなければ空。
func (in Input) Validate() []string {
	var errs []string
	if strings.TrimSpace(in.Title) == "" {
		errs = append(errs, "タイトルを入力してください")
	}
	if strings.TrimSpace(in.Body) == "" {
		errs = append(errs, "本文を入力してください")
	}
	if _, err := time.Parse(time.DateOnly, in.PublishedAt); err != nil {
		errs = append(errs, "公開日を正しく入力してください")
	}
	return errs
}
