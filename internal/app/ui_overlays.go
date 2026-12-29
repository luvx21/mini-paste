// 浮层：新建分组、重命名、颜色选择、卡片重命名、预览与删除确认。
package app

import (
	"os"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/icons"
	"mini-clipboard-go/internal/model"
	"mini-clipboard-go/internal/paste"
	"mini-clipboard-go/internal/theme"
)

var (
	overlayCard = s.Of(s.Padding(14), s.Radius(14), s.Background(theme.ThemeCard()), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.18)}))
	fieldStyle  = s.Of(s.Height(28), s.FontSize(13))
	smallBtn    = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(12), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn  = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(12), s.Background(s.Palette.Accent), s.TextColor(s.Hex("#FFFFFF")), s.Cursor(s.CursorPointer), s.Hover(s.Opacity(0.88)))
)

func (a *App) overlays() {
	// 新建分组
	ui.Dialog(a.newBoardOpen, func(panel ui.Element) {
		ui.Column().Style(s.Of(overlayCard, s.Width(240), s.Gap(8))).Children(func() {
			ui.Text(i18n.L("panel.newBoard")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.TextInput(a.newBoardName).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).Style(fieldStyle).AutoFocus()
			ui.Row().Style(s.Justify(s.End), s.Gap(4)).Children(func() {
				ui.Button(i18n.L("panel.cancel")).Style(smallBtn).OnClick(func() { a.newBoardOpen.Set(false) })
				ui.Button(i18n.L("panel.add")).Style(primaryBtn).OnClick(func() {
					name := a.newBoardName.Peek()
					if name == "" {
						name = i18n.L("panel.newBoard")
					}
					colors := []string{"red", "orange", "yellow", "green", "blue", "indigo", "purple", "pink"}
					c := colors[int(time.Now().UnixNano()/1e9)%len(colors)]
					a.store.CreatePinboard(name, &c)
					a.newBoardOpen.Set(false)
					a.refresh()
				})
			})
		})
	})

	// 编辑分组名称
	ui.Dialog(a.renameBoardOpen, func(panel ui.Element) {
		b := a.editBoard.Peek()
		ui.Column().Style(s.Of(overlayCard, s.Width(280), s.Gap(10))).Children(func() {
			ui.Text(b.Name).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text(i18n.L("panel.editName")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.editBoardName).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).Style(fieldStyle).AutoFocus()
			ui.Row().Style(s.Justify(s.End), s.Gap(4)).Children(func() {
				ui.Button(i18n.L("panel.cancel")).Style(smallBtn).OnClick(func() { a.renameBoardOpen.Set(false) })
				ui.Button(i18n.L("timeline.rename.save")).Style(primaryBtn).OnClick(func() {
					name := a.editBoardName.Peek()
					if name != "" {
						a.store.UpdatePinboardName(b.ID, name)
					}
					a.renameBoardOpen.Set(false)
					a.refresh()
				})
			})
		})
	})

	// 编辑分组颜色
	ui.Dialog(a.colorBoardOpen, func(panel ui.Element) {
		b := a.editBoard.Peek()
		hex := ui.NewSignal(theme.BoardColorHex(b.Color))
		ui.Column().Style(s.Of(overlayCard, s.Width(280), s.Gap(10))).Children(func() {
			ui.Text(i18n.L("panel.changeColor")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				for _, name := range []string{"red", "orange", "yellow", "green", "blue", "indigo", "purple", "pink"} {
					colorName := name
					ui.Box().Style(s.Width(20), s.Height(20), s.Radius(10), s.Background(s.Hex(theme.BoardColorHex(&colorName))), s.Cursor(s.CursorPointer), s.Hover(s.Scale(1.2))).
						Tooltip(colorName).OnClick(func() { hex.Set(theme.BoardColorHex(&colorName)) })
				}
			})
			ui.TextInput(hex).Placeholder(i18n.L("panel.color.hexPlaceholder")).Label(i18n.L("panel.color.hexPlaceholder")).Style(fieldStyle)
			ui.Row().Style(s.Justify(s.End), s.Gap(4)).Children(func() {
				ui.Button(i18n.L("panel.clear")).Style(smallBtn).OnClick(func() { a.store.UpdatePinboardColor(b.ID, nil); a.colorBoardOpen.Set(false); a.refresh() })
				ui.Button(i18n.L("panel.cancel")).Style(smallBtn).OnClick(func() { a.colorBoardOpen.Set(false) })
				ui.Button(i18n.L("timeline.rename.save")).Style(primaryBtn).OnClick(func() {
					v := hex.Peek()
					if v == "" {
						a.store.UpdatePinboardColor(b.ID, nil)
					} else {
						a.store.UpdatePinboardColor(b.ID, &v)
					}
					a.colorBoardOpen.Set(false)
					a.refresh()
				})
			})
		})
	})

	// 卡片顶栏重命名
	ui.Dialog(a.renameCardOpen, func(panel ui.Element) {
		id := a.renameCardID.Peek()
		ui.Column().Style(s.Of(overlayCard, s.Width(280), s.Gap(10))).Children(func() {
			ui.Text(i18n.L("panel.rename")).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.TextInput(a.renameCardName).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).Style(fieldStyle).AutoFocus()
			ui.Row().Style(s.Justify(s.End), s.Gap(4)).Children(func() {
				ui.Button(i18n.L("panel.cancel")).Style(smallBtn).OnClick(func() { a.renameCardOpen.Set(false) })
				ui.Button(i18n.L("timeline.rename.save")).Style(primaryBtn).OnClick(func() {
					if n := a.renameCardName.Peek(); n != "" {
						a.store.Rename(id, n)
						a.refresh()
					}
					a.renameCardOpen.Set(false)
				})
			})
		})
	})

	// 预览浮层
	ui.Dialog(a.previewOpen, func(panel ui.Element) {
		item := a.previewItem.Peek()
		name := ui.NewSignal(item.Name)
		text := ui.NewSignal(paste.PlainTextOf(item))
		ui.Column().Style(s.Of(overlayCard, s.Width(480), s.MaxHeight(500), s.Gap(10))).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(typeIconFor(item)).Style(s.FontSize(16), s.TextColor(s.Palette.Accent))
				ui.Text(i18n.L("preview.title")).Style(s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.Grow(1)))
				ui.Text(relativeTime(item.CopiedAt)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.Box().Style(toolBtn).OnClick(func() { a.previewOpen.Set(false) }).Children(func() {
					ui.Icon(icons.IconClose).Style(s.FontSize(12))
				})
			})
			ui.TextInput(name).Label(i18n.L("panel.name")).Style(fieldStyle)
			a.previewBody(item)
			ui.Show(func() bool { return item.Type == model.TypeText }, func() {
				ui.Text(i18n.L("preview.edit")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextArea(text).Label(i18n.L("preview.edit")).Style(s.FontSize(12), s.MinHeight(80), s.MaxHeight(200))
			})
			ui.Row().Style(s.Justify(s.End), s.Gap(6)).Children(func() {
				ui.Button(i18n.L("timeline.rename.cancel")).Style(smallBtn).OnClick(func() { a.previewOpen.Set(false) })
				ui.Button(i18n.L("timeline.help.copy")).Style(smallBtn).OnClick(func() {
					a.paste.Paste(item, false)
					a.previewOpen.Set(false)
				})
				ui.Button(i18n.L("timeline.help.directPaste")).Style(primaryBtn).OnClick(func() {
					a.paste.DirectPaste(item)
					a.previewOpen.Set(false)
				})
				ui.Button(i18n.L("timeline.rename.save")).Style(smallBtn).OnClick(func() {
					if n := name.Peek(); n != "" {
						a.store.Rename(item.ID, n)
					}
					if item.Type == model.TypeText && text.Peek() != paste.PlainTextOf(item) {
						a.store.UpdateText(item.ID, text.Peek())
					}
					a.previewOpen.Set(false)
					a.refresh()
				})
			})
		})
	})

	// 多选删除确认
	ui.AlertDialog(a.deleteConfirmOpen,
		i18n.L("alert.deleteTitle"),
		func() string { return i18n.L("alert.deleteMessage", len(a.selectedIDs.Peek())) },
		ui.AlertButton{Label: i18n.L("alert.cancel")},
		ui.AlertButton{Label: i18n.L("alert.delete"), Destructive: true, OnClick: a.deleteSelectedIDs},
	)
}

func (a *App) previewBody(item model.ClipItem) {
	switch item.Type {
	case model.TypeImage:
		if b := thumbnail(item.ContentRef); b != nil {
			ui.Image(b).Fit(ui.Contain).Style(s.Width(s.Fill), s.MaxHeight(300), s.Radius(8))
			return
		}
	case model.TypeColor:
		hex := item.Metadata["colorHex"]
		c := s.Hex("#8C7CF0")
		if hex != "" {
			if parsed, err := s.ParseHex(hex); err == nil {
				c = parsed
			}
		}
		ui.Box().Style(s.Width(s.Fill), s.Height(120), s.Radius(8), s.Background(c), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(hex).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(colorTextOn(hex)))
		})
		return
	case model.TypeFile:
		if b := icons.FileIconBitmap(item.ContentRef); b != nil {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Image(b).Fit(ui.Contain).Style(s.Width(40), s.Height(40))
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text(filepathExt(item.ContentRef)).Style(s.FontSize(14), s.FontWeight(s.Semibold))
					ui.Text(paste.PlainTextOf(item)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			return
		}
	}
	if item.Type == model.TypeFile && item.ContentRef != "" {
		if data, err := os.ReadFile(item.ContentRef); err == nil && len(data) < 2_000_000 {
			if b, err := ui.DecodeBitmapScaled(data, 600); err == nil {
				ui.Image(b).Fit(ui.Contain).Style(s.Width(s.Fill), s.MaxHeight(300), s.Radius(8))
				return
			}
		}
	}
	ui.Text(paste.PlainTextOf(item)).Style(s.FontSize(13), s.LineHeight(1.4), s.MaxHeight(240), s.Width(s.Fill)).Selectable()
}
