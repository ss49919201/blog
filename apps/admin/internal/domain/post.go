// Package domain は管理サイトの業務ルールを型と純粋関数で表す。DB・HTTP・現在時刻には触れない。
//
// web と分けているのは、フィールドを非公開にして、検証を通らない値を外から作れなくするため。
// ただしゼロ値（PostContent{} など）は外からも作れるので、使わないこと。
package domain

import (
	"fmt"
	"strings"
	"time"
)

// PostInput は検証前の入力値。
type PostInput struct{ Title, Body, PublishedAt string }

// Title は空白だけではないタイトル。
type Title struct{ s string }

func (t Title) String() string { return t.s }

// Date は実在する日付（YYYY-MM-DD）。タイムゾーン変換を挟まないよう文字列で持つ。
type Date struct{ s string }

func (d Date) String() string { return d.s }

// Body は本文。公開サイトは HTML だけを表示するので、元の Markdown と食い違わないよう組で持つ。
type Body struct{ markdown, html string }

func (b Body) Markdown() string { return b.markdown }
func (b Body) HTML() string     { return b.html }

// PostContent は検証済みの記事の内容。ParsePost だけが作る。
type PostContent struct {
	title       Title
	body        Body
	publishedAt Date
}

func (c PostContent) Title() Title      { return c.title }
func (c PostContent) Body() Body        { return c.body }
func (c PostContent) PublishedAt() Date { return c.publishedAt }

// Violation は入力が満たさなかったルール。
type Violation int

const (
	TitleBlank Violation = iota + 1
	BodyBlank
	DateInvalid
)

// InvalidError は入力の誤りをまとめて返す。
type InvalidError struct{ Violations []Violation }

func (e *InvalidError) Error() string { return fmt.Sprintf("invalid input: %v", e.Violations) }

// ParsePost は入力を検証し、PostContent に変える。入力の誤りは *InvalidError で返す。
func ParsePost(in PostInput) (PostContent, error) {
	var vs []Violation
	title := strings.TrimSpace(in.Title)
	if title == "" {
		vs = append(vs, TitleBlank)
	}
	// 本文は先頭のインデントなども意味を持つので、改行コードだけ揃える
	md := strings.ReplaceAll(in.Body, "\r\n", "\n")
	if strings.TrimSpace(md) == "" {
		vs = append(vs, BodyBlank)
	}
	if _, err := time.Parse(time.DateOnly, in.PublishedAt); err != nil {
		vs = append(vs, DateInvalid)
	}
	if len(vs) > 0 {
		return PostContent{}, &InvalidError{vs}
	}
	html, err := toHTML(md)
	if err != nil {
		return PostContent{}, fmt.Errorf("render body: %w", err)
	}
	return PostContent{Title{title}, Body{md, html}, Date{in.PublishedAt}}, nil
}
