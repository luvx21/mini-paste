// 应用状态与行为：串联存储、剪贴板监听、粘贴服务与原生 UI 信号。
package app

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/clipboard"
	"mini-clipboard-go/internal/config"
	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/model"
	"mini-clipboard-go/internal/paste"
	"mini-clipboard-go/internal/store"
)

type App struct {
	settings *config.SettingsStore
	store    *store.IndexStore
	monitor  *clipboard.ClipboardMonitor
	paste    *paste.PasteService
	cfg      config.AppSettings

	panel       *mygo.Window
	settingsWin *mygo.Window
	tray        *mygo.Tray
	panelCtx    *ui.Context

	items             *ui.Signal[[]model.ClipItem]
	boards            *ui.Signal[[]model.Pinboard]
	query             *ui.Signal[string]
	selectedBoardID   *ui.Signal[string]
	selectedID        *ui.Signal[string]
	selectedIDs       *ui.Signal[map[string]bool]
	selectedOrder     *ui.Signal[[]string]
	selectionMode     *ui.Signal[bool]
	layout            *ui.Signal[string]
	sidebarCollapsed  *ui.Signal[bool]
	searchOpen        *ui.Signal[bool]
	newBoardOpen      *ui.Signal[bool]
	renameBoardOpen   *ui.Signal[bool]
	newBoardName      *ui.Signal[string]
	editBoard         *ui.Signal[model.Pinboard]
	editBoardName     *ui.Signal[string]
	editBoardColor    *ui.Signal[string]
	previewOpen       *ui.Signal[bool]
	previewItem       *ui.Signal[model.ClipItem]
	renameCardOpen    *ui.Signal[bool]
	renameCardID      *ui.Signal[string]
	renameCardName    *ui.Signal[string]
	colorBoardOpen    *ui.Signal[bool]
	deleteConfirmOpen *ui.Signal[bool]
	searchField       ui.Element
	pinned            *ui.Signal[bool]
	runtime           bool
}

func NewApp(dir string) *App {
	settings := config.NewSettingsStore(dir)
	cfg := settings.Load()
	store := store.NewIndexStore(dir, settings)
	monitor := clipboard.NewClipboardMonitor(settings)
	paste := paste.NewPasteService(store, monitor)

	a := &App{
		settings:          settings,
		store:             store,
		monitor:           monitor,
		paste:             paste,
		cfg:               cfg,
		items:             ui.NewSignalFunc([]model.ClipItem{}, nil),
		boards:            ui.NewSignalFunc([]model.Pinboard{}, nil),
		query:             ui.NewSignal(""),
		selectedBoardID:   ui.NewSignal(store.DefaultBoardID),
		selectedID:        ui.NewSignal(""),
		selectedIDs:       ui.NewSignalFunc(map[string]bool{}, nil),
		selectedOrder:     ui.NewSignalFunc([]string{}, nil),
		selectionMode:     ui.NewSignal(false),
		layout:            ui.NewSignal(cfg.Layout),
		sidebarCollapsed:  ui.NewSignal(cfg.SidebarCollapsed),
		searchOpen:        ui.NewSignal(false),
		newBoardOpen:      ui.NewSignal(false),
		renameBoardOpen:   ui.NewSignal(false),
		newBoardName:      ui.NewSignal(""),
		editBoard:         ui.NewSignalFunc(model.Pinboard{}, nil),
		editBoardName:     ui.NewSignal(""),
		editBoardColor:    ui.NewSignal(""),
		previewOpen:       ui.NewSignal(false),
		previewItem:       ui.NewSignalFunc(model.ClipItem{}, nil),
		renameCardOpen:    ui.NewSignal(false),
		renameCardID:      ui.NewSignal(""),
		renameCardName:    ui.NewSignal(""),
		colorBoardOpen:    ui.NewSignal(false),
		deleteConfirmOpen: ui.NewSignal(false),
		pinned:            ui.NewSignal(false),
	}
	monitor.OnCaptured = func(item model.ClipItem) {
		store.Save(item)
		paste.PushToStack(item)
		a.refresh()
	}
	paste.OnHidePanel = func() { a.hidePanel() }
	paste.OnRefresh = func() { a.refresh() }
	paste.OnToast = func(msg string) { a.toast(msg) }
	a.refresh()
	return a
}

func (a *App) saveSettings() {
	_ = a.settings.Save(a.cfg)
	if a.runtime {
		applyThemeSource(a.cfg.Appearance)
	}
}

func applyThemeSource(mode string) {
	switch mode {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (a *App) refresh() {
	boards := a.store.ListPinboards()
	a.boards.Set(boards)
	q := a.query.Peek()
	boardID := a.selectedBoardID.Peek()
	var list []model.ClipItem
	if boardID != "" && boardID != a.store.DefaultBoardID {
		for _, it := range a.store.ListItems(boardID) {
			if q == "" || strings.Contains(strings.ToLower(paste.PlainTextOf(it)+" "+it.Metadata["url"]), strings.ToLower(q)) {
				list = append(list, it)
			}
		}
		if len(list) > 200 {
			list = list[:200]
		}
	} else {
		list = a.store.Query(q, model.SearchFilters{}, 200, 0)
	}
	if list == nil {
		list = []model.ClipItem{}
	}
	a.items.Set(list)
	if len(list) == 0 {
		a.selectedID.Set("")
		return
	}
	cur := a.selectedID.Peek()
	for _, it := range list {
		if it.ID == cur {
			return
		}
	}
	a.selectedID.Set(list[0].ID)
}

func (a *App) toast(msg string) {
	if a.panelCtx != nil {
		a.panelCtx.AddToast(ui.Toast{Title: msg, Timeout: 1800 * time.Millisecond})
	}
}

func (a *App) showPanel() {
	if a.panel == nil {
		return
	}
	w, h := a.panelSize()
	d := a.targetDisplay()
	x := d.WorkArea.X + (d.WorkArea.Width-w)/2
	y := d.WorkArea.Y + (d.WorkArea.Height-h)/2
	switch a.cfg.Layout {
	case "horizontal":
		y += int(float64(d.WorkArea.Height) * a.cfg.PanelPositionVertical / 200)
	case "vertical":
		x += int(float64(d.WorkArea.Width) * a.cfg.PanelPositionHorizontal / 200)
	}
	a.panel.SetSize(w, h)
	a.panel.SetPosition(x, y)
	a.panel.Show()
	a.panel.Focus()
}

func (a *App) hidePanel() {
	if a.pinned.Peek() {
		return
	}
	a.forceHidePanel()
}

func (a *App) forceHidePanel() {
	if a.panel != nil && a.panel.IsVisible() {
		a.panel.Hide()
	}
}

func (a *App) togglePin() {
	a.pinned.Set(!a.pinned.Peek())
}

func (a *App) togglePanel() {
	if a.panel != nil && a.panel.IsVisible() {
		a.forceHidePanel()
		return
	}
	a.showPanel()
}

func (a *App) targetDisplay() mygo.Display {
	disp := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	return disp
}

func (a *App) panelSize() (int, int) {
	d := a.targetDisplay()
	wa := d.WorkArea
	switch a.cfg.Layout {
	case "horizontal":
		w := min(max(int(float64(wa.Width)*a.cfg.PanelHorizontalWidthPercent/100), 880), wa.Width)
		return w, 260
	case "vertical":
		h := max(int(float64(wa.Height)*a.cfg.PanelVerticalHeightPercent/100), 360)
		return 460, h
	default:
		w := int(float64(wa.Width) * a.cfg.PanelGridWidthPercent / 100)
		h := int(float64(wa.Height) * a.cfg.PanelGridHeightPercent / 100)
		if w < 880 {
			w = 880
		}
		if h < 360 {
			h = 360
		}
		return w, h
	}
}

func (a *App) setLayout(v string) {
	a.cfg.Layout = v
	a.layout.Set(v)
	a.saveSettings()
	if a.panel != nil {
		w, h := a.panelSize()
		a.panel.SetSize(w, h)
	}
}

func (a *App) selectedItem() (model.ClipItem, bool) {
	id := a.selectedID.Peek()
	if id == "" {
		return model.ClipItem{}, false
	}
	return a.store.Item(id)
}

func (a *App) moveSelection(delta int) {
	list := a.items.Peek()
	if len(list) == 0 {
		return
	}
	idx := 0
	for i, it := range list {
		if it.ID == a.selectedID.Peek() {
			idx = i
			break
		}
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(list) {
		idx = len(list) - 1
	}
	a.selectedID.Set(list[idx].ID)
}

func (a *App) moveSelectionVertical(delta int) {
	cols := a.gridColumns()
	if a.cfg.Layout == "grid" {
		a.moveSelection(delta * cols)
	} else if a.cfg.Layout == "vertical" {
		a.moveSelection(delta)
	}
}

func (a *App) gridColumns() int {
	if a.panel == nil {
		return 3
	}
	w, _ := a.panel.ContentSize()
	cols := max((w-int(a.sidebarWidth())-24+12)/(240+12), 1)
	return cols
}

func (a *App) sidebarWidth() float64 {
	if a.sidebarCollapsed.Peek() {
		return 44
	}
	return a.cfg.SidebarWidth
}

func (a *App) setSidebarWidth(w float32) {
	collapsed := w <= 48
	if collapsed {
		w = 44
	} else if w < 180 {
		w = 180
	}
	a.cfg.SidebarWidth = float64(w)
	a.cfg.SidebarCollapsed = collapsed
	a.sidebarCollapsed.Set(collapsed)
	a.saveSettings()
}

func (a *App) selectItem(id string, mods ui.Modifiers) {
	if a.selectionMode.Peek() || mods&ui.Cmd != 0 {
		a.toggleMultiSelect(id)
		return
	}
	if mods&ui.Shift != 0 {
		a.extendMultiSelect(id)
		return
	}
	a.clearSelection()
	a.selectedID.Set(id)
}

func (a *App) toggleMultiSelect(id string) {
	sel := map[string]bool{}
	maps.Copy(sel, a.selectedIDs.Peek())
	order := append([]string{}, a.selectedOrder.Peek()...)
	if sel[id] {
		delete(sel, id)
		order = removeString(order, id)
	} else {
		sel[id] = true
		order = append(order, id)
	}
	a.selectedIDs.Set(sel)
	a.selectedOrder.Set(order)
	a.selectedID.Set(id)
}

func (a *App) extendMultiSelect(id string) {
	anchor := a.selectedID.Peek()
	list := a.items.Peek()
	ai, bi := -1, -1
	for i, it := range list {
		if it.ID == anchor {
			ai = i
		}
		if it.ID == id {
			bi = i
		}
	}
	if ai < 0 || bi < 0 {
		a.toggleMultiSelect(id)
		return
	}
	sel := map[string]bool{}
	maps.Copy(sel, a.selectedIDs.Peek())
	order := append([]string{}, a.selectedOrder.Peek()...)
	lo, hi := ai, bi
	if lo > hi {
		lo, hi = hi, lo
	}
	for i := lo; i <= hi; i++ {
		sid := list[i].ID
		if !sel[sid] {
			sel[sid] = true
			order = append(order, sid)
		}
	}
	a.selectedIDs.Set(sel)
	a.selectedOrder.Set(order)
	a.selectedID.Set(id)
}

func (a *App) clearSelection() {
	a.selectedIDs.Set(map[string]bool{})
	a.selectedOrder.Set([]string{})
	a.selectionMode.Set(false)
}

func (a *App) toggleSelectionMode() {
	v := !a.selectionMode.Peek()
	a.selectionMode.Set(v)
	if !v {
		a.clearSelection()
	}
}

func (a *App) selectedItems() []model.ClipItem {
	var ids []string
	if a.selectedIDs.Peek() != nil && len(a.selectedIDs.Peek()) > 0 {
		seen := map[string]bool{}
		for _, id := range a.selectedOrder.Peek() {
			if a.selectedIDs.Peek()[id] {
				ids = append(ids, id)
				seen[id] = true
			}
		}
		for id := range a.selectedIDs.Peek() {
			if !seen[id] {
				ids = append(ids, id)
			}
		}
	} else if id := a.selectedID.Peek(); id != "" {
		ids = []string{id}
	}
	var out []model.ClipItem
	for _, id := range ids {
		if it, ok := a.store.Item(id); ok {
			out = append(out, it)
		}
	}
	return out
}

func (a *App) pasteSelected(plain bool) {
	selected := a.selectedItems()
	if len(selected) == 1 {
		a.paste.Paste(selected[0], plain)
		a.hidePanel()
		return
	}
	a.paste.CopyJoin(selected, plain)
	a.clearSelection()
}

func (a *App) defaultAction(item model.ClipItem) {
	if a.cfg.DefaultAction == "paste" {
		a.paste.DirectPaste(item)
	} else {
		a.paste.Paste(item, false)
		a.hidePanel()
	}
}

func (a *App) directPasteSelected() {
	selected := a.selectedItems()
	if len(selected) == 0 {
		return
	}
	a.paste.AdviseAccessibility()
	if len(selected) == 1 {
		a.paste.DirectPaste(selected[0])
		a.clearSelection()
		return
	}
	a.paste.CopyJoin(selected, true)
	a.hidePanel()
	a.paste.TriggerPasteCommand()
	a.clearSelection()
}

func (a *App) deleteFromCurrentBoard(id string) {
	item, ok := a.store.Item(id)
	if !ok {
		return
	}
	a.store.DeleteFromCurrentBoard(id, a.selectedBoardID.Peek())
	if a.selectedID.Peek() == id {
		a.selectedID.Set("")
	}
	a.refresh()
	a.toast(i18n.L("toast.deleted"))
	_ = item
}

func (a *App) confirmDeleteSelected() {
	if len(a.selectedIDs.Peek()) > 0 {
		a.deleteConfirmOpen.Set(true)
	}
}

func (a *App) deleteSelectedIDs() {
	for id := range a.selectedIDs.Peek() {
		a.store.Delete(id)
	}
	a.clearSelection()
	a.refresh()
	a.toast(i18n.L("toast.deleted"))
}

func (a *App) openCardRename(item model.ClipItem) {
	a.renameCardID.Set(item.ID)
	a.renameCardName.Set(item.Name)
	a.renameCardOpen.Set(true)
}

func (a *App) addToBoard(id, boardID string) {
	a.store.Pin(id, boardID)
	a.refresh()
	a.toast(i18n.L("toast.addedToBoard"))
}

func (a *App) addSelectedToBoard(boardID string) {
	for id := range a.selectedIDs.Peek() {
		a.store.Pin(id, boardID)
	}
	a.clearSelection()
	a.refresh()
	a.toast(i18n.L("toast.addedToBoard"))
}

func (a *App) quickPaste(idx int, plain bool) {
	list := a.items.Peek()
	if idx < 1 || idx > len(list) {
		return
	}
	item := list[idx-1]
	a.monitor.Suppress(time.Second)
	a.paste.Paste(item, plain)
	a.store.MoveToFront(item.ID)
	a.refresh()
}

func (a *App) openPreview() {
	if a.previewOpen.Peek() {
		a.previewOpen.Set(false)
		return
	}
	item, ok := a.selectedItem()
	if !ok {
		return
	}
	a.previewItem.Set(item)
	a.previewOpen.Set(true)
}

func removeString(list []string, s string) []string {
	out := list[:0]
	for _, v := range list {
		if v != s {
			out = append(out, v)
		}
	}
	return out
}

func appSupportDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "MiniClipboardGo")
	}
	dir := filepath.Join(home, "Library", "Application Support", "MiniClipboardGo")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}
