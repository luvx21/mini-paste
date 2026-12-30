// 应用状态与行为：串联存储、剪贴板监听、粘贴服务与原生 UI 信号。
package app

import (
	"bytes"
	"image/png"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/clipboard"
	"mini-paste/internal/config"
	"mini-paste/internal/i18n"
	"mini-paste/internal/model"
	"mini-paste/internal/paste"
	"mini-paste/internal/store"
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
	panelScroll       *ui.ScrollState
	cardElements      map[string]ui.Element
	preSearchSelected string
	preSearchScroll   [2]float32
	scrollToSelected  bool
	panelExpectedSize [2]int
	panelSizeSignals  map[string]*ui.Signal[float64]
	pinned            *ui.Signal[bool]
	accessibility     *ui.Signal[bool]
	appIcon           *ui.Bitmap
	runtime           bool
}

// setAppIcon 解码应用图标供「关于」页展示；解码失败时保留 nil，由界面回退到渐变图标。
func (a *App) setAppIcon(data []byte) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		log.Printf("解码应用图标失败: %v", err)
		return
	}
	a.appIcon = ui.NewBitmap(img)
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
		panelScroll:       ui.NewScrollState(),
		cardElements:      map[string]ui.Element{},
		panelSizeSignals:  map[string]*ui.Signal[float64]{},
		pinned:            ui.NewSignal(false),
		accessibility:     ui.NewSignal(permissionflow.Allowed(permissionflow.Accessibility)),
	}
	monitor.OnCaptured = func(item model.ClipItem) {
		store.Save(item)
		paste.PushToStack(item)
		a.refresh()
	}
	// 直接粘贴与顺序粘贴栈投递必须让出焦点，即使面板处于钉住状态也要隐藏。
	paste.OnHidePanel = func() { a.forceHidePanel() }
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

func panelPosition(waX, waY, waW, waH int, layout string, vOffset, hOffset float64, w, h int) (int, int) {
	x := waX + (waW-w)/2
	y := waY + (waH-h)/2
	switch layout {
	case "horizontal":
		y += int(float64(waH) * vOffset / 200)
	case "vertical":
		x += int(float64(waW) * hOffset / 200)
	}
	// 偏移到极限时窗口可能超出工作区：限制窗口完整留在屏幕内，避免部分内容被裁掉。
	if w < waW {
		x = min(max(x, waX), waX+waW-w)
	} else {
		x = waX
	}
	if h < waH {
		y = min(max(y, waY), waY+waH-h)
	} else {
		y = waY
	}
	return x, y
}

// panelFrame 按当前布局与面板设置计算窗口位置和尺寸，切换布局时也要重新居中。
func (a *App) panelFrame() (x, y, w, h int) {
	w, h = a.panelSize()
	d := a.targetDisplay()
	x, y = panelPosition(d.WorkArea.X, d.WorkArea.Y, d.WorkArea.Width, d.WorkArea.Height,
		a.cfg.Layout, a.cfg.PanelPositionVertical, a.cfg.PanelPositionHorizontal, w, h)
	return x, y, w, h
}

func (a *App) setPanelFrameSize() {
	x, y, w, h := a.panelFrame()
	a.panelExpectedSize = [2]int{w, h}
	a.panel.SetSize(w, h)
	a.panel.SetPosition(x, y)
}

func (a *App) applyPanelFrame() {
	if a.panel == nil {
		return
	}
	a.setPanelFrameSize()
}

func (a *App) showPanel() {
	if a.panel == nil {
		return
	}
	a.setPanelFrameSize()
	a.panel.Show()
	a.panel.Focus()
}

// capturePanelSize 在用户拖动面板边缘改尺寸后保存比例，程序自己设置的尺寸不重复写入。
func (a *App) capturePanelSize() {
	if a.panel == nil {
		return
	}
	w, h := a.panel.Size()
	if w <= 0 || h <= 0 || a.panelExpectedSize == [2]int{w, h} {
		return
	}
	a.applyPanelDragSize(w, h)
}

// applyPanelDragSize 把拖动后的窗口尺寸换算成当前布局的百分比并同步设置输入框。
func (a *App) applyPanelDragSize(w, h int) {
	wa := a.targetDisplay().WorkArea
	if wa.Width <= 0 || wa.Height <= 0 {
		return
	}
	wp, hp := panelSizePercentForDrag(w, h, wa)
	a.applyPanelSizePercent(wp, hp)
	a.panelExpectedSize = [2]int{w, h}
}

func panelSizePercentForDrag(w, h int, wa mygo.Rectangle) (int, int) {
	wp := min(max(int(math.Round(float64(w)*100/float64(wa.Width))), config.PanelSizeMinPercent), config.PanelSizeMaxPercent)
	hp := min(max(int(math.Round(float64(h)*100/float64(wa.Height))), config.PanelSizeMinPercent), config.PanelSizeMaxPercent)
	return wp, hp
}

func (a *App) applyPanelSizePercent(wp, hp int) {
	switch a.cfg.Layout {
	case "horizontal":
		a.cfg.PanelHorizontalWidthPercent, a.cfg.PanelHorizontalHeightPercent = float64(wp), float64(hp)
	case "vertical":
		a.cfg.PanelVerticalWidthPercent, a.cfg.PanelVerticalHeightPercent = float64(wp), float64(hp)
	default:
		a.cfg.PanelGridWidthPercent, a.cfg.PanelGridHeightPercent = float64(wp), float64(hp)
	}
	a.saveSettings()
	if sig := a.panelSizeSignals["width"]; sig != nil {
		sig.Set(float64(wp))
	}
	if sig := a.panelSizeSignals["height"]; sig != nil {
		sig.Set(float64(hp))
	}
}

func (a *App) hidePanel() {
	if a.pinned.Peek() {
		return
	}
	a.forceHidePanel()
}

func (a *App) forceHidePanel() {
	if a.panel == nil || !a.panel.IsVisible() {
		return
	}
	a.panel.Hide()
	// 面板隐藏后释放缩略图、富文本与检索缓存，并让运行时尽快归还内存。
	thumbCache.Clear()
	spansCache.Clear()
	a.store.ClearCaches()
	time.AfterFunc(500*time.Millisecond, debug.FreeOSMemory)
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
	return panelSizeForWorkArea(a.targetDisplay().WorkArea, a.cfg.Layout, a.cfg)
}

func panelSizeForWorkArea(wa mygo.Rectangle, layout string, cfg config.AppSettings) (int, int) {
	var w, h int
	switch layout {
	case "horizontal":
		w = int(float64(wa.Width) * cfg.PanelHorizontalWidthPercent / 100)
		h = int(float64(wa.Height) * cfg.PanelHorizontalHeightPercent / 100)
	case "vertical":
		w = int(float64(wa.Width) * cfg.PanelVerticalWidthPercent / 100)
		h = int(float64(wa.Height) * cfg.PanelVerticalHeightPercent / 100)
	default:
		w = int(float64(wa.Width) * cfg.PanelGridWidthPercent / 100)
		h = int(float64(wa.Height) * cfg.PanelGridHeightPercent / 100)
	}
	return min(max(w, 320), wa.Width), min(max(h, 220), wa.Height)
}

func (a *App) setLayout(v string) {
	a.cfg.Layout = v
	a.layout.Set(v)
	a.saveSettings()
	a.applyPanelFrame()
}

func (a *App) selectedItem() (model.ClipItem, bool) {
	id := a.selectedID.Peek()
	if id == "" {
		return model.ClipItem{}, false
	}
	return a.store.Item(id)
}

const (
	cardGap          = 12.0
	cardBaseSize     = 240.0
	cardMinSize      = 220.0
	cardMaxSize      = 280.0
	verticalCardMaxW = 360.0
)

type cardLayout struct {
	cols, rows int
	cardW      float32
}

// squareCountAndSize 按面板可用空间推算方形卡片数量与边长，边长限制在 220~280，超出就增减数量。
func squareCountAndSize(avail float32) (int, float32) {
	n := max(1, int(math.Round(float64(avail+cardGap)/(cardBaseSize+cardGap))))
	size := (avail - float32(n-1)*cardGap) / float32(n)
	if size < cardMinSize && n > 1 {
		n--
		size = (avail - float32(n-1)*cardGap) / float32(n)
	}
	return n, min(max(size, cardMinSize), cardMaxSize)
}

func computeCardMetrics(layout string, panelW, panelH, sidebarW float32) cardLayout {
	availW := max(240.0, panelW-sidebarW-8-cardGap*2)
	availH := max(220.0, panelH-cardGap*2)
	switch layout {
	case "vertical":
		return cardLayout{cols: 1, cardW: min(availW, verticalCardMaxW)}
	case "grid":
		cols, size := squareCountAndSize(availW)
		return cardLayout{cols: cols, cardW: size}
	default:
		rows, size := squareCountAndSize(availH)
		return cardLayout{rows: rows, cardW: size}
	}
}

func (a *App) cardMetrics() cardLayout {
	if a.panel != nil {
		w, h := a.panel.ContentSize()
		return computeCardMetrics(a.cfg.Layout, float32(w), float32(h), float32(a.sidebarWidth()))
	}
	if a.panelCtx != nil {
		sz := a.panelCtx.Size().Peek()
		return computeCardMetrics(a.cfg.Layout, sz.Width, sz.Height, float32(a.sidebarWidth()))
	}
	return computeCardMetrics(a.cfg.Layout, 0, 0, float32(a.sidebarWidth()))
}

func (a *App) moveSelectionHorizontal(delta int) {
	if a.cfg.Layout == "horizontal" {
		a.moveSelection(delta * max(1, a.cardMetrics().rows))
		return
	}
	a.moveSelection(delta)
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
	if list[idx].ID != a.selectedID.Peek() {
		a.scrollToSelected = true
		a.selectedID.Set(list[idx].ID)
	}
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
	return a.cardMetrics().cols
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
	a.selectedID.Set(id)
}

func (a *App) toggleMultiSelect(id string) {
	sel := map[string]bool{}
	maps.Copy(sel, a.selectedIDs.Peek())
	order := append([]string{}, a.selectedOrder.Peek()...)
	if sel[id] {
		delete(sel, id)
		order = slices.DeleteFunc(order, func(v string) bool { return v == id })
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
	a.forceHidePanel()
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

func appSupportDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		dir := filepath.Join(os.TempDir(), "MiniPaste")
		_ = os.MkdirAll(dir, 0o755)
		return dir
	}
	dir := filepath.Join(base, "MiniPaste")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}
