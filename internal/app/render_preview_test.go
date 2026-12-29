package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/model"
)

func TestRenderPanelPreview(t *testing.T) {
	a := NewApp(t.TempDir())
	t.Logf("sidebarWidth=%v collapsed=%v layout=%v", a.cfg.SidebarWidth, a.cfg.SidebarCollapsed, a.cfg.Layout)
	now := time.Now()
	meta := func(bid string) map[string]string { return map[string]string{"bundleID": bid} }
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "MyGo 原生 UI 的渐变顶栏与矢量图标已经就位，卡片间距和层级更清楚了。\n第二行示例文本用于检查多行排版效果。\n第三行：文本超出卡片高度时可在卡片内滚动查看。\n第四行：顶栏、字符数与底部操作栏保持固定。\n第五行：高亮代码等富文本同样支持滚动。\n第六行：长日志与文档段落无需打开预览浮层。\n第七行：滚动区域不会影响整卡点击选中。\n第八行：滚动区域不会影响右键菜单。", Name: "长文本片段", SourceApp: "Safari", CopiedAt: now, Metadata: meta("com.apple.Safari")},
		{ID: "b", Type: model.TypeColor, Name: "颜色", SourceApp: "Figma", CopiedAt: now.Add(-3 * time.Minute), Metadata: map[string]string{"colorHex": "#8C7CF0", "bundleID": "com.figma.Desktop"}},
		{ID: "c", Type: model.TypeLink, Name: "链接", SourceApp: "Chrome", ContentRef: "https://mygo.run/docs/ui", Text: "https://mygo.run/docs/ui", CopiedAt: now.Add(-8 * time.Minute), Metadata: map[string]string{"url": "https://mygo.run/docs/ui", "bundleID": "com.google.Chrome"}},
		{ID: "d", Type: model.TypeFile, Name: "文件", SourceApp: "Finder", ContentRef: "/tmp/example.pdf", Text: "example.pdf", CopiedAt: now.Add(-20 * time.Minute), Metadata: meta("com.apple.finder")},
	})
	htmlPath := filepath.Join(t.TempDir(), "code.html")
	_ = os.WriteFile(htmlPath, []byte(`<pre><code><span style="color: #d73a49; font-weight: bold">func</span> <span style="color: #6f42c1">main</span>() {
	<span style="color: #032f62">"hello"</span>
}</code></pre>`), 0o644)
	a.items.Set(append(a.items.Peek(), model.ClipItem{
		ID: "e", Type: model.TypeText, Name: "高亮代码", SourceApp: "VS Code", ContentRef: htmlPath,
		Text: "func main() {\n\t\"hello\"\n}", CopiedAt: now.Add(-30 * time.Minute),
		Metadata: map[string]string{"rich": "html", "plainSource": "pb", "bundleID": "com.microsoft.VSCode"},
	}))
	a.selectedID.Set("a")
	img := ui.Render(a.panelView, 980, 260, 2)
	out := os.Getenv("MYGO_PREVIEW_OUT")
	if out == "" {
		out = filepath.Join(t.TempDir(), "panel.png")
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestRenderSettingsPreview(t *testing.T) {
	a := NewApp(t.TempDir())
	img := ui.Render(a.settingsView, 760, 540, 2)
	out := os.Getenv("MYGO_SETTINGS_PREVIEW_OUT")
	if out == "" {
		out = filepath.Join(t.TempDir(), "settings.png")
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestRenderShortcutRefPreview(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.settingsView, 760, 540)
	if err := tt.Click(i18n.L("shortcuts.ref")); err != nil {
		t.Fatal(err)
	}
	img := tt.Image()
	out := os.Getenv("MYGO_SHORTCUT_REF_PREVIEW_OUT")
	if out == "" {
		out = filepath.Join(t.TempDir(), "shortcut-ref.png")
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
