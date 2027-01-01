package web

import (
	"strings"
	"time"
)

// post は 1 件の記事。
type post struct {
	ID          string
	Title       string
	Body        string // Markdown
	PublishedAt string // YYYY-MM-DD。タイムゾーン変換を挟まないよう文字列で持つ
	UpdatedAt   string // UTC の ISO 8601
}

// postInput は記事の作成・更新時の入力値。
type postInput struct {
	Title       string
	Body        string // Markdown
	PublishedAt string
}

// normalize は前後の空白や改行コードを揃えた postInput を返す。
func (in postInput) normalize() postInput {
	return postInput{
		Title: strings.TrimSpace(in.Title),
		// 本文は先頭のインデントなども意味を持つので、改行コードだけ揃える
		Body:        strings.ReplaceAll(in.Body, "\r\n", "\n"),
		PublishedAt: in.PublishedAt,
	}
}

// validate は入力エラーのメッセージを返す。問題がなければ空。
func (in postInput) validate() []string {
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
