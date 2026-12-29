// 界面测试：在无窗口环境下验证面板与设置视图构建。
package app

import (
	"slices"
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

func TestSelectionModeWholeCardClick(t *testing.T) {
	a := NewApp(t.TempDir())
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now()},
		{ID: "b", Type: model.TypeColor, Name: "color", Metadata: map[string]string{"colorHex": "#FF8800"}, CopiedAt: time.Now()},
	})
	a.selectedID.Set("a")
	tt := ui.NewTester(a.panelView, 900, 326)
	a.toggleSelectionMode()
	tt.Frame()

	if err := tt.Click("hello"); err != nil {
		t.Fatalf("click card body: %v", err)
	}
	if !a.selectedIDs.Peek()["a"] {
		t.Fatalf("card body click did not select item: %v", a.selectedIDs.Peek())
	}
	if err := tt.Click("color"); err != nil {
		t.Fatalf("click card header: %v", err)
	}
	if !a.selectedIDs.Peek()["b"] {
		t.Fatalf("card header click did not select item: %v", a.selectedIDs.Peek())
	}
}

func TestBoardContextMenu(t *testing.T) {
	a := NewApp(t.TempDir())
	a.store.CreatePinboard("工作", nil)
	a.refresh()
	tt := ui.NewTester(a.panelView, 900, 326)
	if err := tt.RightClick("工作"); err != nil {
		t.Fatalf("right click board: %v", err)
	}
	menu := tt.Menu()
	if !slices.Contains(menu, i18n.L("panel.editName")) || !slices.Contains(menu, i18n.L("panel.deleteBoard")) {
		t.Fatalf("board context menu missing items: %v", menu)
	}
}
