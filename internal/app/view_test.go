// 界面测试：在无窗口环境下验证面板与设置视图构建。
package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/model"
)

func TestPanelViewBuilds(t *testing.T) {
	a := NewApp(t.TempDir())
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now()},
		{ID: "b", Type: model.TypeColor, Name: "color", Metadata: map[string]string{"colorHex": "#FF8800"}, CopiedAt: time.Now()},
	})
	tt := ui.NewTester(a.panelView, 900, 326)
	if !tt.HasText("hello") {
		t.Fatalf("panel does not show text: %q", tt.Texts())
	}
}

func TestSettingsViewBuilds(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.settingsView, 460, 600)
	if !tt.HasText(i18n.L("settings.title")) {
		t.Fatalf("settings title missing: %q", tt.Texts())
	}
}
