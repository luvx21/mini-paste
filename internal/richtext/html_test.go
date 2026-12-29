// 富文本渲染测试：验证高亮代码等 HTML 保留样式与文本，不暴露标签。
package richtext

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestSpansHighlightedCode(t *testing.T) {
	src := `<div><pre><code><span style="color: #d73a49; font-weight: bold">func</span> main() {
	<span style="color: #032f62">"hello &amp; world"</span>
</code></pre></div>`
	spans := Spans(src)
	var plain strings.Builder
	for _, sp := range spans {
		plain.WriteString(sp.Text)
	}
	if strings.Contains(plain.String(), "<span") || strings.Contains(plain.String(), "style=") {
		t.Fatalf("html tags leaked into spans: %q", plain.String())
	}
	if !strings.Contains(plain.String(), "func main()") || !strings.Contains(plain.String(), `"hello & world"`) {
		t.Fatalf("unexpected plain text: %q", plain.String())
	}
	styled := false
	for _, sp := range spans {
		if sp.Text == "func" && sp.Style != (s.Attr{}) {
			styled = true
		}
	}
	if !styled {
		t.Fatalf("highlighted span lost its style: %+v", spans)
	}
}

func TestSpansSkipsStyleAndClamps(t *testing.T) {
	src := `<style>.x{color:red}</style><p><b>标题</b><br>正文</p>` + strings.Repeat(`<span style="color:red">a</span>`, 2000)
	spans := Spans(src)
	var plain strings.Builder
	for _, sp := range spans {
		plain.WriteString(sp.Text)
	}
	if strings.Contains(plain.String(), ".x{") || strings.Contains(plain.String(), "color:red") {
		t.Fatalf("style block leaked: %q", plain.String())
	}
	if !strings.HasPrefix(plain.String(), "标题\n正文") {
		t.Fatalf("line break or bold text missing: %q", plain.String())
	}
	if len([]rune(plain.String())) > maxRunes+1 || len(spans) > maxSpans+1 {
		t.Fatalf("output not clamped: runes=%d spans=%d", len([]rune(plain.String())), len(spans))
	}
}
