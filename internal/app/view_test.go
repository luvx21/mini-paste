// 界面测试：在无窗口环境下验证面板与设置视图构建。
package app

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/config"
	"mini-paste/internal/i18n"
	"mini-paste/internal/model"
	"mini-paste/internal/shortcuts"
	"mini-paste/internal/store"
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

func TestSettingsShortcutAccelerators(t *testing.T) {
	// ⌘+, 打开设置：面板与设置窗口内用 ui.Shortcut 注册，托盘菜单显示同一组合键。
	menu, err := ui.ParseKeyShortcut(settingsMenuAccel)
	if err != nil || menu.Mods != ui.Cmd || menu.Key != ui.KeyComma {
		t.Fatalf("invalid menu settings accelerator %q: %+v (%v)", settingsMenuAccel, menu, err)
	}
}

func TestTrayMenuLocalizedQuit(t *testing.T) {
	// 托盘菜单文案统一中文，退出项不能回落到系统英文标签，避免菜单过宽。
	a := NewApp(t.TempDir())
	items := buildTrayMenu(a).Items()
	var labels []string
	for _, it := range items {
		if it.Type == mygo.MenuItemSeparator {
			continue
		}
		labels = append(labels, it.Label)
	}
	want := []string{i18n.L("menu.panel"), i18n.L("menu.settings"), "退出"}
	if !slices.Equal(labels, want) {
		t.Fatalf("tray menu labels = %q, want %q", labels, want)
	}
	quit := items[len(items)-1]
	if quit.Role != mygo.RoleQuit || quit.Accelerator != "Cmd+Q" {
		t.Fatalf("quit item should keep role and ⌘Q: %+v", quit)
	}
	for _, it := range items {
		if it.Type == mygo.MenuItemSeparator {
			continue
		}
		if it.Icon == nil {
			t.Fatalf("tray menu item %q has no icon", it.Label)
		}
	}
	if items[0].Icon == items[1].Icon || items[1].Icon == items[2].Icon {
		t.Fatalf("tray menu items should use distinct icons")
	}
}

func TestSettingsAccessibilityStatus(t *testing.T) {
	a := NewApp(t.TempDir())
	a.accessibility.Set(true)
	tt := ui.NewTester(a.settingsView, 760, 540)
	for _, label := range []string{
		i18n.AccessibilityL("settings.accessibility"), i18n.L("settings.permission.granted"),
	} {
		if !tt.HasText(label) {
			t.Fatalf("settings label %q missing: %q", label, tt.Texts())
		}
	}
	if tt.HasText(i18n.L("settings.permission.enable")) {
		t.Fatalf("enabled accessibility should not show action button: %q", tt.Texts())
	}

	a.accessibility.Set(false)
	tt.Frame()
	for _, label := range []string{
		i18n.L("settings.permission.denied"), i18n.L("settings.permission.enable"),
	} {
		if !tt.HasText(label) {
			t.Fatalf("settings label %q missing after revoking: %q", label, tt.Texts())
		}
	}
}

func TestSettingsViewBuilds(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.settingsView, 760, 540)
	for _, label := range []string{
		i18n.L("settings.title"), i18n.L("settings.section.general"),
		i18n.L("settings.panelPosition"), i18n.L("shortcuts.title"),
		i18n.L("settings.retentionDays"), i18n.L("settings.maxItems"),
		i18n.L("settings.unit.days"),
	} {
		if !tt.HasText(label) {
			t.Fatalf("settings label %q missing: %q", label, tt.Texts())
		}
	}
	// 左侧为四个入口，右侧按选中项切换内容。
	if !tt.HasText(i18n.L("shortcuts.ref")) {
		t.Fatalf("shortcut reference nav missing: %q", tt.Texts())
	}
	if tt.HasText(i18n.L("shortcuts.stack")) || tt.HasText("⌘,") {
		t.Fatalf("shortcut panes should not show on general pane: %q", tt.Texts())
	}
	if err := tt.Click(i18n.L("settings.panelPosition")); err != nil {
		t.Fatalf("click panel nav: %v", err)
	}
	if !tt.HasText(i18n.L("settings.panel.cornerRadius")) {
		t.Fatalf("panel section missing: %q", tt.Texts())
	}
	if err := tt.Click(i18n.L("shortcuts.title")); err != nil {
		t.Fatalf("click shortcuts nav: %v", err)
	}
	if !tt.HasText(i18n.L("shortcuts.panel")) || !tt.HasText(i18n.L("shortcuts.stack")) || tt.HasText("⌘,") {
		t.Fatalf("shortcuts section should only show editable shortcuts: %q", tt.Texts())
	}
	if err := tt.Click(i18n.L("shortcuts.ref")); err != nil {
		t.Fatalf("click shortcut reference nav: %v", err)
	}
	for _, label := range []string{
		i18n.L("shortcuts.ref.global"), i18n.L("shortcuts.ref.panel"),
		i18n.L("shortcuts.showPanel"), i18n.L("shortcuts.openSettings"), i18n.L("shortcuts.quickPaste"),
		i18n.L("shortcuts.pastePlain"), i18n.L("shortcuts.close"), i18n.L("shortcuts.move"),
		"⌘,", shortcuts.ParseStoredShortcut(a.cfg.ShowPanelShortcut).String(),
		shortcuts.ParseStoredShortcut(a.cfg.StackShortcut).String(), "⌘1…9",
	} {
		if !tt.HasText(label) {
			t.Fatalf("shortcut reference missing %q: %q", label, tt.Texts())
		}
	}
}

func TestSettingsAboutView(t *testing.T) {
	orig := mygo.App.Version()
	mygo.App.SetVersion("0.1.0")
	t.Cleanup(func() { mygo.App.SetVersion(orig) })

	icon, err := os.ReadFile(filepath.Join("..", "..", "resources", "icon.png"))
	if err != nil {
		t.Fatalf("read app icon: %v", err)
	}
	a := NewApp(t.TempDir())
	a.setAppIcon(icon)
	if a.appIcon == nil {
		t.Fatal("app icon was not decoded")
	}
	tt := ui.NewTester(a.settingsView, 620, 460)
	if err := tt.Click(i18n.L("settings.section.about")); err != nil {
		t.Fatalf("click about nav: %v", err)
	}
	for _, label := range []string{
		"Mini Paste", "v0.1.0", i18n.L("settings.about.summary"),
		i18n.L("settings.about.repo"), i18n.L("settings.about.repoLabel"),
		i18n.L("settings.about.stack"), i18n.L("settings.about.stackValue"),
	} {
		if !tt.HasText(label) {
			t.Fatalf("about view missing %q: %q", label, tt.Texts())
		}
	}
	if err := tt.Click(i18n.L("settings.about.repoLabel")); err != nil {
		t.Fatalf("click project link: %v", err)
	}
}

func TestRenameCardDialogStyleAndSubmit(t *testing.T) {
	a := NewApp(t.TempDir())
	a.store.Save(model.ClipItem{
		ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now(),
	})
	a.refresh()
	a.renameCardID.Set("a")
	a.renameCardName.Set("text")
	a.renameCardOpen.Set(true)
	tt := ui.NewTester(a.panelView, 760, 280)
	if !tt.HasText(i18n.L("panel.renameCardHint")) || !tt.HasText(i18n.L("timeline.rename.save")) {
		t.Fatalf("styled rename dialog missing content: %q", tt.Texts())
	}
	if err := tt.Click(i18n.L("timeline.rename.save")); err != nil {
		t.Fatalf("click save: %v", err)
	}
	if a.renameCardOpen.Peek() {
		t.Fatalf("dialog did not close on save")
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

func TestCardActionBarWithoutDirectPaste(t *testing.T) {
	a := NewApp(t.TempDir())
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now()},
	})
	a.selectedID.Set("a")
	tt := ui.NewTester(a.panelView, 900, 326)
	for _, label := range []string{
		i18n.L("timeline.help.copy"), i18n.L("timeline.help.pastePlain"),
		i18n.L("timeline.help.addToBoard"), i18n.L("timeline.help.delete"),
	} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("card action %q missing: %q", label, tt.Texts())
		}
	}
	if _, ok := tt.Find(i18n.L("timeline.help.directPaste")); ok {
		t.Fatalf("direct paste button should be removed from card action bar")
	}
}

func TestCardBodyClickMatchesArrowSelection(t *testing.T) {
	a := NewApp(t.TempDir())
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now()},
		{ID: "b", Type: model.TypeText, Text: "world", Name: "text2", CopiedAt: time.Now()},
	})
	a.selectedID.Set("a")
	tt := ui.NewTester(a.panelView, 900, 326)
	a.moveSelection(1)
	if a.selectedID.Peek() != "b" {
		t.Fatalf("arrow selection = %q, want b", a.selectedID.Peek())
	}
	wantMode, wantIDs := a.selectionMode.Peek(), len(a.selectedIDs.Peek())

	a.selectedID.Set("a")
	if err := tt.Click("hello"); err != nil {
		t.Fatalf("click card body: %v", err)
	}
	if a.selectedID.Peek() != "a" || a.selectionMode.Peek() != wantMode || len(a.selectedIDs.Peek()) != wantIDs {
		t.Fatalf("body click state differs from arrow selection: id=%q mode=%v ids=%v",
			a.selectedID.Peek(), a.selectionMode.Peek(), a.selectedIDs.Peek())
	}
}

func TestLongCardTextClickSelects(t *testing.T) {
	longText := strings.Repeat("这是一段很长的剪贴板文本内容，用于让卡片内部出现滚动条。", 80)
	a := NewApp(t.TempDir())
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: longText, Name: "long", CopiedAt: time.Now()},
		{ID: "b", Type: model.TypeText, Text: "short", Name: "short", CopiedAt: time.Now()},
	})
	a.selectedID.Set("b")
	tt := ui.NewTester(a.panelView, 900, 326)

	r, ok := tt.Find(longText)
	if !ok {
		t.Fatalf("long card text missing: %q", tt.Texts())
	}
	// 点文本可见区域，避开滚动条与其他卡片；单击与双击共用内容区的同一事件目标。
	tt.ClickAt(ui.Point{X: r.X + 30, Y: r.Y + 20})
	if a.selectedID.Peek() != "a" {
		t.Fatalf("click on long card text did not select card: id=%q", a.selectedID.Peek())
	}
}

func TestLongRichCardTextClickSelects(t *testing.T) {
	dir := t.TempDir()
	a := NewApp(dir)
	path := filepath.Join(dir, "rich.html")
	html := `<pre><code>` + strings.Repeat(`<span style="color: #d73a49">long rich text </span>`, 120) + `END_MARKER</code></pre>`
	if err := os.WriteFile(path, []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	a.items.Set([]model.ClipItem{
		{ID: "a", Type: model.TypeText, Text: "long rich text END_MARKER", Name: "rich",
			ContentRef: path, Metadata: map[string]string{"rich": "html", "plainSource": "pb"}, CopiedAt: time.Now()},
		{ID: "b", Type: model.TypeText, Text: "short", Name: "short", CopiedAt: time.Now()},
	})
	a.selectedID.Set("b")
	tt := ui.NewTester(a.panelView, 900, 326)
	tt.ClickAt(ui.Point{X: 400, Y: 130})
	if a.selectedID.Peek() != "a" {
		t.Fatalf("click on long rich card text did not select card: id=%q", a.selectedID.Peek())
	}
}

func TestSelectionActionsRowLayout(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.panelView, 900, 326)
	a.toggleSelectionMode()
	tt.Frame()

	labels := []string{
		i18n.L("panel.selection.plain"), i18n.L("panel.selection.rich"),
		i18n.L("panel.selection.direct"), i18n.L("panel.selection.board"),
		i18n.L("panel.selection.delete"), i18n.L("panel.selection.clear"),
	}
	var baseX, prevY float32
	for i, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("selection action %q missing: %q", label, tt.Texts())
		}
		if i == 0 {
			baseX, prevY = r.X, r.Y
			continue
		}
		if r.X != baseX {
			t.Fatalf("selection action %q not left aligned: x=%.1f, want %.1f", label, r.X, baseX)
		}
		if d := r.Y - prevY; d <= 0 || d > 40 {
			t.Fatalf("selection action %q should be its own row: y gap %.1f", label, d)
		}
		prevY = r.Y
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

func TestSidebarToolbarEvenSpacing(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.panelView, 900, 326)
	labels := []string{
		i18n.L("panel.collapse"),
		i18n.L("panel.pin"),
		i18n.L("panel.newBoard"),
		i18n.L("panel.layout"),
		i18n.L("panel.selection.mode"),
		i18n.L("panel.search"),
	}
	var rects []ui.Rect
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("toolbar button %q not found", label)
		}
		rects = append(rects, r)
	}
	for i := 1; i < len(rects); i++ {
		gap := rects[i].X - (rects[i-1].X + rects[i-1].W)
		if gap < 3 || gap > 5 {
			t.Fatalf("uneven toolbar gap %d->%d: %.1f (rects: %+v)", i-1, i, gap, rects)
		}
	}
	if right := rects[len(rects)-1].X + rects[len(rects)-1].W; right > 180 {
		t.Fatalf("toolbar overflows 180px sidebar: right=%.1f", right)
	}
}

func TestRichHTMLCardRendersStyledCode(t *testing.T) {
	dir := t.TempDir()
	a := NewApp(dir)
	path := filepath.Join(dir, "code.html")
	data := `<pre><code><span style="color: #d73a49; font-weight: bold">func</span> main()</code></pre>`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	a.items.Set([]model.ClipItem{{
		ID: "rich", Type: model.TypeText, Name: "text", Text: "func main()",
		ContentRef: path, Metadata: map[string]string{"rich": "html", "plainSource": "pb"},
		CopiedAt: time.Now(),
	}})
	tt := ui.NewTester(a.panelView, 900, 326)
	joined := strings.Join(tt.Texts(), " ")
	if !tt.HasText("func main()") {
		t.Fatalf("rich text not shown: %q", tt.Texts())
	}
	if strings.Contains(joined, "<span") || strings.Contains(joined, "color:") {
		t.Fatalf("html source leaked into card: %q", joined)
	}
}

func TestCardLongTextScrollable(t *testing.T) {
	a := NewApp(t.TempDir())
	long := strings.Repeat("这是一段用于验证卡片滚动的长文本。\n", 60) + "END_MARKER"
	a.items.Set([]model.ClipItem{{
		ID: "long", Type: model.TypeText, Name: "长文本", Text: long,
		CopiedAt: time.Now(),
	}})
	tt := ui.NewTester(a.panelView, 900, 326)
	if !tt.HasText("END_MARKER") {
		t.Fatalf("long text was truncated before END_MARKER: %q", tt.Texts())
	}
	tt.Scroll(ui.Point{X: 400, Y: 150}, 0, -600)
	if !tt.HasText("长文本") {
		t.Fatalf("card header missing after scroll: %q", tt.Texts())
	}
}

func TestCardContextMenu(t *testing.T) {
	a := NewApp(t.TempDir())
	a.store.Save(model.ClipItem{
		ID: "a", Type: model.TypeText, Text: "hello", Name: "text", CopiedAt: time.Now(),
	})
	a.refresh()
	tt := ui.NewTester(a.panelView, 900, 326)
	if err := tt.RightClick("hello"); err != nil {
		t.Fatalf("right click card: %v", err)
	}
	menu := tt.Menu()
	if !slices.Contains(menu, i18n.L("timeline.addToFavorites")) || !slices.Contains(menu, i18n.L("timeline.help.pastePlain")) {
		t.Fatalf("card context menu missing items: %v", menu)
	}
	if err := tt.ChooseMenuItem(i18n.L("timeline.addToFavorites")); err != nil {
		t.Fatalf("choose favorite: %v", err)
	}
	var favID string
	for _, b := range a.store.ListPinboards() {
		if b.Name == store.FavoritesBoard {
			favID = b.ID
		}
	}
	if favID == "" || !a.store.IsPinned("a", favID) {
		t.Fatalf("item not added to favorites board: %q", favID)
	}
}

func TestCollapsedSidebarMenu(t *testing.T) {
	a := NewApp(t.TempDir())
	a.sidebarCollapsed.Set(true)
	tt := ui.NewTester(a.panelView, 900, 326)
	for _, label := range []string{i18n.L("panel.expand"), i18n.L("panel.search")} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("collapsed sidebar button %q missing", label)
		}
	}
	for _, label := range []string{i18n.L("panel.pin"), i18n.L("panel.newBoard"), i18n.L("panel.layout")} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("collapsed sidebar button %q should be hidden", label)
		}
	}
	if err := tt.RightClick(i18n.L("panel.expand")); err != nil {
		t.Fatalf("right click collapsed sidebar: %v", err)
	}
	menu := tt.Menu()
	for _, label := range []string{i18n.L("panel.pin"), i18n.L("panel.newBoard"), i18n.L("panel.layout")} {
		if !slices.Contains(menu, label) {
			t.Fatalf("collapsed sidebar menu missing %q: %v", label, menu)
		}
	}
}

func TestPanelPositionCentersPerLayout(t *testing.T) {
	x, y := panelPosition(0, 0, 1920, 1080, "horizontal", 0, 0, 880, 260)
	if x != 520 || y != 410 {
		t.Fatalf("horizontal panel not centered: %d,%d", x, y)
	}
	x, y = panelPosition(0, 0, 1920, 1080, "grid", 0, 0, 1536, 864)
	if x != 192 || y != 108 {
		t.Fatalf("grid panel not centered: %d,%d", x, y)
	}
	x, y = panelPosition(0, 0, 1920, 1080, "vertical", 0, 50, 460, 972)
	if x != 1210 || y != 54 {
		t.Fatalf("vertical panel offset wrong: %d,%d", x, y)
	}
	// 偏移到极限时窗口必须完整留在工作区内，不能一半在屏幕外。
	x, y = panelPosition(0, 0, 1920, 1080, "vertical", 0, 100, 460, 1080)
	if x != 1460 || y != 0 {
		t.Fatalf("vertical panel should clamp to right edge: %d,%d", x, y)
	}
	x, y = panelPosition(0, 0, 1920, 1080, "horizontal", 100, 0, 1920, 260)
	if x != 0 || y != 820 {
		t.Fatalf("horizontal panel should clamp to bottom edge: %d,%d", x, y)
	}
	x, y = panelPosition(0, 0, 1920, 1080, "horizontal", -100, 0, 880, 260)
	if x != 520 || y != 0 {
		t.Fatalf("horizontal panel should clamp to top edge: %d,%d", x, y)
	}
	x, y = panelPosition(0, 0, 1920, 1080, "vertical", 0, -100, 460, 972)
	if x != 0 || y != 54 {
		t.Fatalf("vertical panel should clamp to left edge: %d,%d", x, y)
	}
	// 非主屏的工作区原点也要参与限制。
	x, y = panelPosition(1920, 0, 1920, 1080, "vertical", 0, 100, 460, 1080)
	if x != 3380 || y != 0 {
		t.Fatalf("secondary display clamp wrong: %d,%d", x, y)
	}
}

func TestPanelLiveSearchAndRestore(t *testing.T) {
	a := NewApp(t.TempDir())
	var items []model.ClipItem
	for i := 0; i < 12; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("note-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	items[8].Text = "needle-target"
	for _, it := range items {
		a.store.Save(it)
	}
	a.refresh()
	a.selectedID.Set("item-08")
	pasted := false
	a.paste.OnHidePanel = func() { pasted = true }

	tt := ui.NewTester(a.panelView, 900, 326)
	if err := tt.Click(i18n.L("panel.search")); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	tt.Frame()
	if got := a.query.Get(); got != "needle" {
		t.Fatalf("query = %q, want needle", got)
	}
	if len(a.items.Peek()) != 1 || a.items.Peek()[0].ID != "item-08" {
		t.Fatalf("live search did not filter items: %d", len(a.items.Peek()))
	}
	if tt.HasText("note-00") {
		t.Fatalf("filtered-out card still shown: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if pasted {
		t.Fatal("enter in search field should not paste")
	}
	for i := 0; i < len("needle"); i++ {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Frame()
	if len(a.items.Peek()) != 12 {
		t.Fatalf("clearing search did not restore full list: %d", len(a.items.Peek()))
	}
	if a.selectedID.Peek() != "item-08" {
		t.Fatalf("clearing search did not restore selection: %q", a.selectedID.Peek())
	}
}

func TestKeyboardSelectionScrollsIntoView(t *testing.T) {
	a := NewApp(t.TempDir())
	a.setLayout("vertical")
	var items []model.ClipItem
	for i := 0; i < 20; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("card-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	a.items.Set(items)
	a.selectedID.Set("item-00")
	tt := ui.NewTester(a.panelView, 900, 326)
	for i := 0; i < 10; i++ {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()
	if a.selectedID.Peek() != "item-10" {
		t.Fatalf("selection = %q, want item-10", a.selectedID.Peek())
	}
	r, ok := tt.Find("card-10")
	if !ok {
		t.Fatalf("selected card text missing: %q", tt.Texts())
	}
	if r.X < 0 || r.X >= 900 || r.Y < 0 || r.Y >= 326 {
		t.Fatalf("selected card scrolled out of view: %+v", r)
	}
}

func TestHorizontalKeyboardSelectionScrollsIntoView(t *testing.T) {
	a := NewApp(t.TempDir())
	var items []model.ClipItem
	for i := 0; i < 12; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("card-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	a.items.Set(items)
	a.selectedID.Set("item-00")
	tt := ui.NewTester(a.panelView, 900, 326)
	for i := 0; i < 8; i++ {
		tt.Key(0, ui.KeyRight)
	}
	tt.Frame()
	if a.selectedID.Peek() != "item-08" {
		t.Fatalf("selection = %q, want item-08", a.selectedID.Peek())
	}
	r, ok := tt.Find("card-08")
	if !ok {
		t.Fatalf("selected card text missing")
	}
	if r.X < 0 || r.X >= 900 {
		t.Fatalf("selected card scrolled out of view: %+v", r)
	}
}

func TestPanelSearchRestoresScrollPosition(t *testing.T) {
	a := NewApp(t.TempDir())
	a.setLayout("vertical")
	var items []model.ClipItem
	for i := 0; i < 20; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("card-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	items[8].Text = "needle-target"
	for _, it := range items {
		a.store.Save(it)
	}
	a.refresh()
	a.selectedID.Set("item-19")
	tt := ui.NewTester(a.panelView, 900, 326)
	for i := 0; i < 10; i++ {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()
	before, ok := tt.Find("card-09")
	if !ok {
		t.Fatal("card-09 missing before search")
	}
	if err := tt.Click(i18n.L("panel.search")); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	tt.Frame()
	if a.selectedID.Peek() != "item-08" {
		t.Fatalf("search selection = %q, want item-08", a.selectedID.Peek())
	}
	for i := 0; i < len("needle"); i++ {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Frame()
	if a.selectedID.Peek() != "item-09" {
		t.Fatalf("restored selection = %q, want item-09", a.selectedID.Peek())
	}
	after, ok := tt.Find("card-09")
	if !ok {
		t.Fatal("card-09 missing after clearing search")
	}
	if diff := after.Y - before.Y; diff < -2 || diff > 2 {
		t.Fatalf("scroll position not restored: before=%.1f after=%.1f", before.Y, after.Y)
	}
}

func TestSettingsPanelSizeInputsForAllLayouts(t *testing.T) {
	a := NewApp(t.TempDir())
	for _, layout := range []string{"horizontal", "grid", "vertical"} {
		a.setLayout(layout)
		a.cfg.PanelHorizontalWidthPercent = 70
		a.cfg.PanelGridWidthPercent = 70
		a.cfg.PanelVerticalWidthPercent = 70
		tt := ui.NewTester(a.settingsView, 760, 540)
		if err := tt.Click(i18n.L("settings.panelPosition")); err != nil {
			t.Fatal(err)
		}
		for _, label := range []string{
			i18n.L("settings.panel.width"), i18n.L("settings.panel.height"),
			i18n.L("settings.panel.cornerRadius"), i18n.L("settings.unit.percent"), i18n.L("settings.unit.px"),
		} {
			if !tt.HasText(label) {
				t.Fatalf("layout %s panel position missing %q: %q", layout, label, tt.Texts())
			}
		}
		if err := tt.Click("−"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		var got float64
		switch layout {
		case "horizontal":
			got = a.cfg.PanelHorizontalWidthPercent
		case "grid":
			got = a.cfg.PanelGridWidthPercent
		case "vertical":
			got = a.cfg.PanelVerticalWidthPercent
		}
		if got != 69 {
			t.Fatalf("layout %s width after decrease = %v, want 69", layout, got)
		}
		tt.Close()
	}
}

func TestSettingsNumberControlOrder(t *testing.T) {
	checkRow := func(tt *ui.Tester, label, value, unit string) {
		minus, ok := tt.Find("−")
		if !ok {
			t.Fatalf("decrease button missing for %q", label)
		}
		if !tt.HasText(value) {
			t.Fatalf("value %q missing for %q: %q", value, label, tt.Texts())
		}
		plus, ok := tt.Find("+")
		if !ok {
			t.Fatalf("increase button missing for %q", label)
		}
		u, ok := tt.Find(unit)
		if !ok {
			t.Fatalf("unit %q missing for %q", unit, label)
		}
		if !(minus.X < plus.X && plus.X < u.X) {
			t.Fatalf("%q control order wrong: −=%+v +=%+v unit=%+v", label, minus, plus, u)
		}
		for _, r := range []ui.Rect{plus, u} {
			if r.Y-minus.Y > 10 || minus.Y-r.Y > 10 {
				t.Fatalf("%q control not on one row: −=%+v other=%+v", label, minus, r)
			}
		}
	}

	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.settingsView, 760, 540)
	checkRow(tt, i18n.L("settings.retentionDays"), "30", i18n.L("settings.unit.days"))
	if err := tt.Click(i18n.L("settings.panelPosition")); err != nil {
		t.Fatal(err)
	}
	checkRow(tt, i18n.L("settings.panel.width"), "100", i18n.L("settings.unit.percent"))
}

func TestSettingsPanelPositionShowsLabels(t *testing.T) {
	a := NewApp(t.TempDir())
	tt := ui.NewTester(a.settingsView, 760, 540)
	if err := tt.Click(i18n.L("settings.panelPosition")); err != nil {
		t.Fatal(err)
	}
	labels := []string{
		i18n.L("settings.panel.width"), i18n.L("settings.panel.height"),
		i18n.L("settings.panelPosition.vert"), i18n.L("settings.panel.cornerRadius"),
	}
	var prevY float32
	for _, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("panel position label %q missing: %q", label, tt.Texts())
		}
		if prevY > 0 && r.Y <= prevY {
			t.Fatalf("label %q should be on its own row below previous: y=%.1f prev=%.1f", label, r.Y, prevY)
		}
		prevY = r.Y
	}
	for _, pair := range [][2]string{
		{i18n.L("settings.panel.width"), i18n.L("settings.unit.percent")},
		{i18n.L("settings.panelPosition.vert"), "上"},
		{i18n.L("settings.panel.cornerRadius"), i18n.L("settings.unit.px")},
	} {
		lr, ok := tt.Find(pair[0])
		if !ok {
			t.Fatalf("label %q missing", pair[0])
		}
		vr, ok := tt.Find(pair[1])
		if !ok {
			t.Fatalf("value %q missing", pair[1])
		}
		if lr.X >= vr.X || vr.Y-lr.Y > 10 || lr.Y-vr.Y > 10 {
			t.Fatalf("label %q and value %q not on the same row: %+v vs %+v", pair[0], pair[1], lr, vr)
		}
	}
}

func TestCardsSquareAndCountAdaptsToPanelSize(t *testing.T) {
	a := NewApp(t.TempDir())
	var items []model.ClipItem
	for i := 0; i < 12; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("card-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	a.items.Set(items)
	square := func(tt *ui.Tester, id string) ui.Rect {
		r, ok := tt.Find("card-" + id)
		if !ok {
			t.Fatalf("card %s missing: %q", id, tt.Texts())
		}
		if math.Abs(float64(r.W-r.H)) > 1.5 {
			t.Fatalf("card %s not square: %+v", id, r)
		}
		return r
	}

	a.setLayout("grid")
	grid := ui.NewTester(a.panelView, 900, 600)
	narrow := square(grid, "item-00")
	narrowCols := computeCardMetrics("grid", 900, 600, float32(a.sidebarWidth())).cols
	grid.Resize(1600, 600)
	grid.Frame()
	wide := square(grid, "item-00")
	wideCols := computeCardMetrics("grid", 1600, 600, float32(a.sidebarWidth())).cols
	if wideCols <= narrowCols {
		t.Fatalf("grid columns did not increase with panel width: %d -> %d", narrowCols, wideCols)
	}
	if math.Abs(float64(wide.W-narrow.W)) > 60 {
		t.Fatalf("grid card size changed too much: narrow=%.1f wide=%.1f", narrow.W, wide.W)
	}
	grid.Close()

	a.setLayout("vertical")
	vertical := ui.NewTester(a.panelView, 900, 400)
	vShort := square(vertical, "item-00")
	if vShort.W > verticalCardMaxW+1 {
		t.Fatalf("vertical card wider than cap: %.1f", vShort.W)
	}
	vertical.Resize(900, 900)
	vertical.Frame()
	vTall := square(vertical, "item-00")
	if math.Abs(float64(vTall.H-vShort.H)) > 1 {
		t.Fatalf("vertical card height stretched with panel: %.1f -> %.1f", vShort.H, vTall.H)
	}
	square(vertical, "item-01")
	vertical.Close()

	a.setLayout("horizontal")
	horizontal := ui.NewTester(a.panelView, 900, 326)
	hShort := square(horizontal, "item-00")
	rowsShort := computeCardMetrics("horizontal", 900, 326, float32(a.sidebarWidth())).rows
	horizontal.Resize(900, 900)
	horizontal.Frame()
	hTall := square(horizontal, "item-00")
	rowsTall := computeCardMetrics("horizontal", 900, 900, float32(a.sidebarWidth())).rows
	if rowsTall <= rowsShort {
		t.Fatalf("horizontal rows did not increase with panel height: %d -> %d", rowsShort, rowsTall)
	}
	if math.Abs(float64(hTall.H-hShort.H)) > 60 {
		t.Fatalf("horizontal card height stretched with panel: %.1f -> %.1f", hShort.H, hTall.H)
	}
	horizontal.Close()
}

func TestHorizontalMultiRowKeyboardSelection(t *testing.T) {
	a := NewApp(t.TempDir())
	var items []model.ClipItem
	for i := 0; i < 12; i++ {
		items = append(items, model.ClipItem{
			ID: fmt.Sprintf("item-%02d", i), Type: model.TypeText,
			Text: fmt.Sprintf("card-%02d", i), Name: "text", CopiedAt: time.Now(),
		})
	}
	a.items.Set(items)
	a.selectedID.Set("item-00")
	rows := computeCardMetrics("horizontal", 900, 900, float32(a.sidebarWidth())).rows
	if rows < 2 {
		t.Fatalf("expected multiple rows at 900 height, got %d", rows)
	}
	tt := ui.NewTester(a.panelView, 900, 900)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if want := fmt.Sprintf("item-%02d", rows); a.selectedID.Peek() != want {
		t.Fatalf("selection after right = %q, want %q", a.selectedID.Peek(), want)
	}
	tt.Close()
}

func TestPanelSizeMinPercent(t *testing.T) {
	wa := mygo.Rectangle{Width: 1920, Height: 1080}
	cfg := config.AppSettings{
		PanelHorizontalWidthPercent: 40, PanelHorizontalHeightPercent: 40,
	}
	w40, h40 := panelSizeForWorkArea(wa, "horizontal", cfg)
	cfg.PanelHorizontalWidthPercent = config.PanelSizeMinPercent
	cfg.PanelHorizontalHeightPercent = config.PanelSizeMinPercent
	w20, h20 := panelSizeForWorkArea(wa, "horizontal", cfg)
	if w20 >= w40 || h20 >= h40 {
		t.Fatalf("20%% panel not smaller than 40%%: 20=(%d,%d) 40=(%d,%d)", w20, h20, w40, h40)
	}
	if w20 != 384 || h20 != 220 {
		t.Fatalf("20%% panel size = (%d,%d), want (384,220)", w20, h20)
	}
	if wp, hp := panelSizePercentForDrag(672, 270, wa); wp != 35 || hp != 25 {
		t.Fatalf("drag percent = (%d,%d), want (35,25)", wp, hp)
	}
	if wp, hp := panelSizePercentForDrag(100, 100, wa); wp != 20 || hp != 20 {
		t.Fatalf("drag percent below minimum = (%d,%d), want (20,20)", wp, hp)
	}
}

func TestPanelDragSizePersistsAndSyncsSettings(t *testing.T) {
	dir := t.TempDir()
	a := NewApp(dir)
	a.setLayout("horizontal")
	tt := ui.NewTester(a.settingsView, 760, 540)
	if err := tt.Click(i18n.L("settings.panelPosition")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.applyPanelSizePercent(35, 25)
	tt.Frame()
	if a.cfg.PanelHorizontalWidthPercent != 35 || a.cfg.PanelHorizontalHeightPercent != 25 {
		t.Fatalf("drag size not saved: width=%v height=%v", a.cfg.PanelHorizontalWidthPercent, a.cfg.PanelHorizontalHeightPercent)
	}
	if !tt.HasText("35") || !tt.HasText("25") {
		t.Fatalf("settings inputs not synced after drag: %q", tt.Texts())
	}
	reloaded := a.settings.Load()
	if reloaded.PanelHorizontalWidthPercent != 35 || reloaded.PanelHorizontalHeightPercent != 25 {
		t.Fatalf("drag size not persisted: %+v", reloaded)
	}
}
