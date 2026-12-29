package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/model"
)

func TestRenderPanelPreview(t *testing.T) {
	a := NewApp(t.TempDir())
	t.Logf("sidebarWidth=%v collapsed=%v layout=%v", a.cfg.SidebarWidth, a.cfg.SidebarCollapsed, a.cfg.Layout)
	now := time.Now()
	meta := func(bid string) map[string]string { return map[string]string{"bundleID": bid} }
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "MyGo 原生 UI 的渐变顶栏与矢量图标已经就位，卡片间距和层级更清楚了。\n第二行示例文本用于检查多行排版效果。", Name: "文本片段", SourceApp: "Safari", CopiedAt: now, Metadata: meta("com.apple.Safari")},
		{ID: "b", Type: model.TypeColor, Name: "颜色", SourceApp: "Figma", CopiedAt: now.Add(-3 * time.Minute), Metadata: map[string]string{"colorHex": "#8C7CF0", "bundleID": "com.figma.Desktop"}},
		{ID: "c", Type: model.TypeLink, Name: "链接", SourceApp: "Chrome", ContentRef: "https://mygo.run/docs/ui", Text: "https://mygo.run/docs/ui", CopiedAt: now.Add(-8 * time.Minute), Metadata: map[string]string{"url": "https://mygo.run/docs/ui", "bundleID": "com.google.Chrome"}},
		{ID: "d", Type: model.TypeFile, Name: "文件", SourceApp: "Finder", ContentRef: "/tmp/example.pdf", Text: "example.pdf", CopiedAt: now.Add(-20 * time.Minute), Metadata: meta("com.apple.finder")},
	})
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
	img := ui.Render(a.settingsView, 780, 540, 2)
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
