package markdown

import (
	"strings"
	"testing"
)

func TestToHTML(t *testing.T) {
	tests := map[string]struct {
		src, want string
	}{
		"heading":    {"## 見出し", "<h2>見出し</h2>"},
		"hard wrap":  {"一行目\n二行目", "一行目<br>\n二行目"},
		"code block": {"```go\na < b\n```", `<pre><code class="language-go">a &lt; b`},
		"table":      {"|a|\n|-|\n|1|", "<td>1</td>"},
		"autolink":   {"https://example.com", `<a href="https://example.com">`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ToHTML(tt.src)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want to contain %q", got, tt.want)
			}
		})
	}
}

func TestToHTMLRemovesUnsafe(t *testing.T) {
	for _, src := range []string{
		"<script>alert(1)</script>",
		"a <img src=x onerror=alert(1)> b",
		"[x](javascript:alert(1))",
	} {
		got, err := ToHTML(src)
		if err != nil {
			t.Fatal(err)
		}
		for _, ng := range []string{"<script", "onerror", "javascript:"} {
			if strings.Contains(got, ng) {
				t.Errorf("ToHTML(%q) = %q, must not contain %q", src, got, ng)
			}
		}
	}
}
