// Package markdown は Markdown を HTML に変換する。
//
// import するだけで goldmark の初期化に CPU 時間がかかるので、公開サイトからは使わない。
package markdown

import (
	"bytes"
	"sync"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// 生の HTML や javascript: のリンクは goldmark が既定で取り除く。
// 出力をエスケープせずに表示するので、html.WithUnsafe は付けないこと。
var converter = sync.OnceValue(func() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		// 日本語の文中で改行しても空白が入らないよう、改行は <br> にする
		goldmark.WithRendererOptions(html.WithHardWraps()),
	)
})

// ToHTML は Markdown（GitHub Flavored Markdown）を HTML に変換する。
func ToHTML(src string) (string, error) {
	var buf bytes.Buffer
	if err := converter().Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
