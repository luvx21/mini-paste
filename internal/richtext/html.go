// 富文本渲染：把剪贴板 HTML 解析为 MyGo 的 ui.Span，保留高亮颜色与字形样式。
package richtext

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/net/html"
)

const (
	maxRunes = 1200
	maxSpans = 400
)

type textStyle struct {
	color, bg               string
	bold, italic, underline bool
	strike, mono, mark      bool
}

type frame struct {
	tag string
	st  textStyle
}

// Spans 将 HTML 片段转为带样式的文本片段；解析失败时返回空切片。
func Spans(src string) []ui.Span {
	if src == "" {
		return nil
	}
	z := html.NewTokenizer(strings.NewReader(src))
	var stack []frame
	var out []ui.Span
	runes := 0
	skip := 0
	truncated := false

	current := func() textStyle {
		if len(stack) == 0 {
			return textStyle{}
		}
		return stack[len(stack)-1].st
	}
	push := func(tag string, st textStyle) {
		stack = append(stack, frame{tag: tag, st: st})
	}
	appendText := func(text string) {
		if text == "" || truncated {
			return
		}
		rs := []rune(text)
		if runes+len(rs) > maxRunes {
			rs = rs[:max(0, maxRunes-runes)]
			truncated = true
		}
		if len(rs) == 0 {
			return
		}
		if len(out) >= maxSpans {
			truncated = true
			return
		}
		runes += len(rs)
		out = append(out, ui.Span{Text: string(rs), Style: attrFor(current())})
	}
	appendBreak := func() {
		if truncated || len(out) == 0 || len(out) >= maxSpans {
			return
		}
		if last := out[len(out)-1].Text; last == "" || last[len(last)-1] == '\n' {
			return
		}
		runes++
		out = append(out, ui.Span{Text: "\n"})
	}

	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		switch tt {
		case html.CommentToken:
			continue
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			tag := tok.Data
			if skip > 0 {
				if tt == html.StartTagToken && !isVoid(tag) {
					skip++
				}
				continue
			}
			if ignoredTag(tag) {
				if tt == html.StartTagToken {
					skip = 1
				}
				continue
			}
			st := applyTag(current(), tag, tok.Attr)
			if tt == html.SelfClosingTagToken || isVoid(tag) {
				if tag == "br" {
					appendBreak()
				}
				continue
			}
			push(tag, st)
			if isBlock(tag) {
				appendBreak()
			}
		case html.EndTagToken:
			tok := z.Token()
			if skip > 0 {
				skip--
				continue
			}
			for i, s := range slices.Backward(stack) {
				if s.tag == tok.Data {
					stack = stack[:i]
					break
				}
			}
			if isBlock(tok.Data) {
				appendBreak()
			}
		case html.TextToken:
			if skip > 0 {
				continue
			}
			appendText(z.Token().Data)
		}
	}
	if truncated {
		if len(out) > 0 && len(out[len(out)-1].Text) > 0 {
			out[len(out)-1].Text += "…"
		} else {
			out = append(out, ui.Span{Text: "…"})
		}
	}
	return out
}

func ignoredTag(tag string) bool {
	switch tag {
	case "style", "script", "head", "title", "meta", "link", "noscript":
		return true
	}
	return false
}

func isVoid(tag string) bool {
	switch tag {
	case "br", "hr", "img", "input", "wbr", "area", "base", "col", "embed", "param", "source", "track":
		return true
	}
	return false
}

func isBlock(tag string) bool {
	switch tag {
	case "p", "div", "li", "ul", "ol", "pre", "blockquote", "tr", "table", "section", "article", "h1", "h2", "h3", "h4", "h5", "h6":
		return true
	}
	return false
}

func applyTag(st textStyle, tag string, attrs []html.Attribute) textStyle {
	css := ""
	for _, a := range attrs {
		switch a.Key {
		case "style":
			css = a.Val
		case "color":
			if tag == "font" {
				st.color = a.Val
			}
		case "bgcolor":
			if tag == "font" {
				st.bg = a.Val
			}
		}
	}
	switch tag {
	case "b", "strong":
		st.bold = true
	case "i", "em":
		st.italic = true
	case "u", "ins":
		st.underline = true
	case "s", "del", "strike":
		st.strike = true
	case "mark":
		st.mark = true
		st.bg = "#FFF3A3"
	case "code", "pre", "kbd", "samp", "tt":
		st.mono = true
	case "sub", "sup":
		st.color = "" // 上下标不做偏移，保持行高稳定
	}
	applyCSS(&st, css)
	return st
}

func applyCSS(st *textStyle, css string) {
	for decl := range strings.SplitSeq(css, ";") {
		k, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.ToLower(strings.TrimSpace(v))
		switch k {
		case "color", "-webkit-text-fill-color":
			if parseColor(v) {
				st.color = v
			}
		case "background-color", "background":
			if parseColor(v) {
				st.bg = v
			}
		case "font-weight":
			if v == "bold" || v == "bolder" || v == "600" || v == "700" || v == "800" || v == "900" {
				st.bold = true
			}
		case "font-style":
			if v == "italic" || v == "oblique" {
				st.italic = true
			}
		case "text-decoration", "text-decoration-line":
			if strings.Contains(v, "line-through") {
				st.strike = true
			}
			if strings.Contains(v, "underline") {
				st.underline = true
			}
		case "font-family":
			if strings.Contains(v, "mono") || strings.Contains(v, "courier") ||
				strings.Contains(v, "menlo") || strings.Contains(v, "consolas") {
				st.mono = true
			}
		}
	}
}

func attrFor(st textStyle) s.Attr {
	var attrs []s.Attr
	if c, ok := color(st.color); ok {
		attrs = append(attrs, s.TextColor(c))
	}
	if c, ok := color(st.bg); ok {
		attrs = append(attrs, s.Background(c))
	}
	if st.bold {
		attrs = append(attrs, s.FontWeight(s.Bold))
	}
	if st.italic {
		attrs = append(attrs, s.Italic(true))
	}
	if st.underline {
		attrs = append(attrs, s.Underline(true))
	}
	if st.strike {
		attrs = append(attrs, s.Strikethrough(true))
	}
	if st.mono {
		attrs = append(attrs, s.Font("menlo"))
	}
	if len(attrs) == 0 {
		return s.Of()
	}
	return s.Of(attrs...)
}

func parseColor(v string) bool {
	_, ok := color(v)
	return ok
}

var namedColors = map[string]string{
	"white": "#FFFFFF", "black": "#000000", "red": "#FF0000", "green": "#008000",
	"blue": "#0000FF", "yellow": "#FFFF00", "orange": "#FFA500", "purple": "#800080",
	"gray": "#808080", "grey": "#808080", "silver": "#C0C0C0", "maroon": "#800000",
	"olive": "#808000", "lime": "#00FF00", "teal": "#008080", "navy": "#000080",
	"fuchsia": "#FF00FF", "magenta": "#FF00FF", "aqua": "#00FFFF", "cyan": "#00FFFF",
	"lightgray": "#D3D3D3", "lightgrey": "#D3D3D3", "darkgray": "#A9A9A9", "darkgrey": "#A9A9A9",
}

func color(v string) (s.Color, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" || v == "transparent" || v == "inherit" || v == "initial" || v == "unset" || v == "currentcolor" {
		return s.Color{}, false
	}
	if named, ok := namedColors[v]; ok {
		v = named
	}
	if strings.HasPrefix(v, "#") {
		hex := v[1:]
		if len(hex) == 3 || len(hex) == 4 {
			expanded := make([]byte, 0, len(hex)*2)
			for i := 0; i < len(hex); i++ {
				expanded = append(expanded, hex[i], hex[i])
			}
			hex = string(expanded)
		}
		if len(hex) == 6 {
			c, err := s.ParseHex("#" + hex)
			return c, err == nil
		}
		if len(hex) == 8 {
			r, err1 := strconv.ParseUint(hex[0:2], 16, 8)
			g, err2 := strconv.ParseUint(hex[2:4], 16, 8)
			b, err3 := strconv.ParseUint(hex[4:6], 16, 8)
			a, err4 := strconv.ParseUint(hex[6:8], 16, 8)
			if err1 == nil && err2 == nil && err3 == nil && err4 == nil {
				return s.RGBA(uint8(r), uint8(g), uint8(b), float32(a)/255), true
			}
		}
		return s.Color{}, false
	}
	for _, prefix := range []string{"rgba(", "rgb("} {
		if !strings.HasPrefix(v, prefix) {
			continue
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(v, prefix), ")")
		parts := strings.Split(inner, ",")
		if len(parts) < 3 || len(parts) > 4 {
			return s.Color{}, false
		}
		var nums [4]float64
		for i := range 3 {
			n, err := strconv.ParseFloat(strings.TrimSpace(parts[i]), 64)
			if err != nil {
				return s.Color{}, false
			}
			nums[i] = n
		}
		alpha := 1.0
		if len(parts) == 4 {
			n, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			if err != nil {
				return s.Color{}, false
			}
			alpha = n
		}
		return s.RGBA(uint8(nums[0]), uint8(nums[1]), uint8(nums[2]), float32(alpha)), true
	}
	return s.Color{}, false
}
