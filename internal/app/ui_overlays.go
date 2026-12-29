// 浮层：新建分组、重命名、颜色选择、卡片重命名、预览与删除确认。
package app

import (
	"os"
	"strings"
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
	overlayBackdrop = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(0, 0, 0, 0.16)))
	overlayPanel    = s.Of(
		s.Padding(16), s.Radius(16), s.MinWidth(280), s.MaxWidth(420),
		s.Background(theme.ThemeCard()),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.18)}),
	)
	overlayTitle    = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	overlaySubtitle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	overlayIconBox  = s.Of(s.Width(30), s.Height(30), s.Radius(9), s.Align(s.Center), s.Justify(s.Center))
	fieldStyle      = s.Of(s.Height(30), s.Radius(8), s.FontSize(13))
	overlayBtn      = s.Of(
		s.Height(28), s.Padding(0, 12), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(12), s.FontWeight(s.Medium), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.96)),
	)
	overlayPrimaryBtn = s.Of(overlayBtn,
		s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent),
		s.TextColor(s.Hex("#FFFFFF")), s.Hover(s.Opacity(0.88)),
	)
	boardColors = []string{"red", "orange", "yellow", "green", "blue", "indigo", "purple", "pink"}
)

type dialogAction struct {
	label   string
	onClick func()
	primary bool
}

func styledDialog(open *ui.Signal[bool], build func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(overlayBackdrop)
		panel.Style(overlayPanel)
		build()
	})
}

func dialogHeader(icon *ui.SVG, tint s.Color, title, subtitle string) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Of(overlayIconBox, s.Background(tint))).Children(func() {
			ui.Icon(icon).Style(s.FontSize(15), s.TextColor(s.Hex("#FFFFFF")))
		})
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(overlayTitle)
			if subtitle != "" {
				ui.Text(subtitle).Style(overlaySubtitle)
			}
		})
	})
}

func dialogActions(items ...dialogAction) {
	ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
		for _, it := range items {
			label, onClick, primary := it.label, it.onClick, it.primary
			st := overlayBtn
			if primary {
				st = overlayPrimaryBtn
			}
			ui.Button(label).Style(st).OnClick(onClick)
		}
	})
}

func (a *App) overlays() {
	// 新建分组
	styledDialog(a.newBoardOpen, func() {
		create := func() {
			name := a.newBoardName.Peek()
			if name == "" {
				name = i18n.L("panel.newBoard")
			}
			c := boardColors[int(time.Now().UnixNano()/1e9)%len(boardColors)]
			a.store.CreatePinboard(name, &c)
			a.newBoardOpen.Set(false)
			a.refresh()
		}
		ui.Column().Style(s.Gap(12)).Children(func() {
			dialogHeader(icons.IconPlus, s.Palette.Accent, i18n.L("panel.newBoard"), "")
			ui.TextInput(a.newBoardName).OnSubmit(create).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).
				Style(fieldStyle).AutoFocus()
			dialogActions(
				dialogAction{label: i18n.L("panel.cancel"), onClick: func() { a.newBoardOpen.Set(false) }},
				dialogAction{label: i18n.L("panel.add"), onClick: create, primary: true},
			)
		})
	})

	// 编辑分组名称
	styledDialog(a.renameBoardOpen, func() {
		b := a.editBoard.Peek()
		tint := s.Hex(theme.BoardColorHex(b.Color))
		ui.Column().Style(s.Gap(12)).Children(func() {
			dialogHeader(icons.IconStar, tint, i18n.L("panel.renameBoard"), b.Name)
			ui.TextInput(a.editBoardName).OnSubmit(func() {
				if name := a.editBoardName.Peek(); name != "" {
					a.store.UpdatePinboardName(b.ID, name)
				}
				a.renameBoardOpen.Set(false)
				a.refresh()
			}).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).Style(fieldStyle).AutoFocus()
			dialogActions(
				dialogAction{label: i18n.L("panel.cancel"), onClick: func() { a.renameBoardOpen.Set(false) }},
				dialogAction{label: i18n.L("timeline.rename.save"), primary: true, onClick: func() {
					if name := a.editBoardName.Peek(); name != "" {
						a.store.UpdatePinboardName(b.ID, name)
					}
					a.renameBoardOpen.Set(false)
					a.refresh()
				}},
			)
		})
	})

	// 编辑分组颜色
	styledDialog(a.colorBoardOpen, func() {
		b := a.editBoard.Peek()
		hex := ui.NewSignal(theme.BoardColorHex(b.Color))
		save := func() {
			v := hex.Peek()
			if v == "" {
				a.store.UpdatePinboardColor(b.ID, nil)
			} else {
				a.store.UpdatePinboardColor(b.ID, &v)
			}
			a.colorBoardOpen.Set(false)
			a.refresh()
		}
		ui.Column().Style(s.Gap(12)).Children(func() {
			dialogHeader(icons.IconPalette, s.Hex(theme.BoardColorHex(b.Color)), i18n.L("panel.changeColor"), b.Name)
			ui.Text(i18n.L("panel.colorHint")).Style(overlaySubtitle)
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				for _, name := range boardColors {
					colorName := name
					value := theme.BoardColorHex(&colorName)
					active := func() bool { return strings.EqualFold(hex.Get(), value) }
					ui.Box().Style(s.Of(
						s.Width(24), s.Height(24), s.Radius(12), s.Background(s.Hex(value)),
						s.Cursor(s.CursorPointer),
						s.When(active, s.BorderWidth(2), s.BorderColor(s.Palette.Text), s.Scale(1.1)),
						s.Hover(s.Scale(1.15)),
					)).Tooltip(colorName).OnClick(func() { hex.Set(value) })
				}
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(24), s.Height(24), s.Radius(7),
					s.Background(func() s.Color {
						if c, err := s.ParseHex(hex.Get()); err == nil {
							return c
						}
						return s.Hex(theme.BoardColorHex(b.Color))
					}), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
				ui.TextInput(hex).OnSubmit(save).Placeholder(i18n.L("panel.color.hexPlaceholder")).Label(i18n.L("panel.color.hexPlaceholder")).
					Style(s.Of(fieldStyle, s.Grow(1)))
			})
			dialogActions(
				dialogAction{label: i18n.L("panel.clear"), onClick: func() {
					a.store.UpdatePinboardColor(b.ID, nil)
					a.colorBoardOpen.Set(false)
					a.refresh()
				}},
				dialogAction{label: i18n.L("panel.cancel"), onClick: func() { a.colorBoardOpen.Set(false) }},
				dialogAction{label: i18n.L("timeline.rename.save"), primary: true, onClick: save},
			)
		})
	})

	// 卡片顶栏重命名
	styledDialog(a.renameCardOpen, func() {
		id := a.renameCardID.Peek()
		save := func() {
			if n := a.renameCardName.Peek(); n != "" {
				a.store.Rename(id, n)
				a.refresh()
			}
			a.renameCardOpen.Set(false)
		}
		ui.Column().Style(s.Gap(12)).Children(func() {
			dialogHeader(icons.IconText, s.Palette.Accent, i18n.L("panel.rename"), i18n.L("panel.renameCardHint"))
			ui.TextInput(a.renameCardName).OnSubmit(save).Placeholder(i18n.L("panel.name")).Label(i18n.L("panel.name")).
				Style(fieldStyle).AutoFocus()
			dialogActions(
				dialogAction{label: i18n.L("panel.cancel"), onClick: func() { a.renameCardOpen.Set(false) }},
				dialogAction{label: i18n.L("timeline.rename.save"), primary: true, onClick: save},
			)
		})
	})

	// 预览浮层
	styledDialog(a.previewOpen, func() {
		item := a.previewItem.Peek()
		name := ui.NewSignal(item.Name)
		text := ui.NewSignal(paste.PlainTextOf(item))
		save := func() {
			if n := name.Peek(); n != "" {
				a.store.Rename(item.ID, n)
			}
			if item.Type == model.TypeText && text.Peek() != paste.PlainTextOf(item) {
				a.store.UpdateText(item.ID, text.Peek())
			}
			a.previewOpen.Set(false)
			a.refresh()
		}
		ui.Column().Style(s.Gap(12), s.MaxHeight(500)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Box().Style(s.Of(overlayIconBox, s.Background(s.Palette.Accent))).Children(func() {
					ui.Icon(typeIconFor(item)).Style(s.FontSize(15), s.TextColor(s.Hex("#FFFFFF")))
				})
				ui.Text(i18n.L("preview.title")).Style(s.Of(overlayTitle, s.Grow(1)))
				ui.Text(relativeTime(item.CopiedAt)).Style(overlaySubtitle)
				ui.Box().Style(toolBtn).OnClick(func() { a.previewOpen.Set(false) }).Children(func() {
					ui.Icon(icons.IconClose).Style(s.FontSize(12))
				})
			})
			ui.TextInput(name).Label(i18n.L("panel.name")).Style(fieldStyle)
			a.previewBody(item)
			ui.Show(func() bool { return item.Type == model.TypeText }, func() {
				ui.Text(i18n.L("preview.edit")).Style(overlaySubtitle)
				ui.TextArea(text).Label(i18n.L("preview.edit")).Style(s.FontSize(12), s.MinHeight(80), s.MaxHeight(200))
			})
			dialogActions(
				dialogAction{label: i18n.L("timeline.rename.cancel"), onClick: func() { a.previewOpen.Set(false) }},
				dialogAction{label: i18n.L("timeline.help.copy"), onClick: func() {
					a.paste.Paste(item, false)
					a.previewOpen.Set(false)
				}},
				dialogAction{label: i18n.L("timeline.help.directPaste"), onClick: func() {
					a.paste.DirectPaste(item)
					a.previewOpen.Set(false)
				}},
				dialogAction{label: i18n.L("timeline.rename.save"), onClick: save, primary: true},
			)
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
