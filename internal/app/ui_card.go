// 卡片视图：渐变顶栏、真实来源图标、固定高度内容区与矢量操作栏。
package app

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/i18n"
	"mini-paste/internal/icons"
	"mini-paste/internal/model"
	"mini-paste/internal/paste"
	"mini-paste/internal/store"
	"mini-paste/internal/theme"
)

var (
	cardBase = s.Of(
		s.Radius(16),
		s.Background(theme.ThemeCard()),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		s.Overflow(s.Clip),
		s.Cursor(s.CursorPointer),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.LightDark(s.RGBA(0, 0, 0, 0.06), s.RGBA(0, 0, 0, 0.22))}),
		s.Hover(s.Translate(0, -2), s.Shadow(s.BoxShadow{Y: 6, Blur: 14, Color: s.LightDark(s.RGBA(0, 0, 0, 0.11), s.RGBA(0, 0, 0, 0.36))})),
		s.Pressed(s.Translate(0, 0), s.Scale(0.99)),
	)
	cardHeaderText = s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
	cardMetaText   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	cardBodyText   = s.Of(s.FontSize(13), s.LineHeight(1.35), s.TextColor(s.Palette.Text))
	cardAction     = s.Of(s.Grow(1), s.Height(34), s.MinWidth(0), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover), s.Scale(1.04)), s.Pressed(s.Scale(0.96)))
)

func iconAction(icon *ui.SVG, color s.Color, tooltip string, onClick func()) {
	ui.Box().Style(s.Of(cardAction, s.TextColor(color))).Tooltip(tooltip).
		OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(14))
	})
}

func (a *App) cardView(item model.ClipItem, width, height float32) {
	selected := func() bool { return a.selectedID.Get() == item.ID && !a.selectionMode.Get() }
	multi := func() bool { return a.selectedIDs.Get()[item.ID] }
	palette := theme.PaletteFor(item)
	if boardID := a.selectedBoardID.Peek(); boardID != "" && boardID != a.store.DefaultBoardID {
		if b, ok := a.store.BoardByID(boardID); ok {
			palette = theme.BoardPalette(b, palette)
		}
	}
	grad := theme.HeaderGradient(palette)
	widthStyle := s.Width(width)
	if width <= 0 {
		// 宽度为 0 时撑满容器，纵向布局折叠侧栏后不留空白。
		widthStyle = s.Width(s.Fill)
	}
	cardStyle := s.Of(
		cardBase,
		widthStyle,
		s.Height(height),
		s.NoShrink(true),
		s.When(func() bool { return selected() || multi() }, s.Of(
			s.BorderWidth(2),
			s.BorderColor(palette.Main),
			s.Shadow(s.BoxShadow{Y: 0, Blur: 10, Color: palette.Main.Alpha(0.35)}),
		)),
	)

	ui.Column().Style(cardStyle).Focusable().
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerPress || ev.Button != 0 {
				return
			}
			if ev.Clicks >= 2 {
				a.defaultAction(item)
				return
			}
			a.selectItem(item.ID, ev.Mods)
		}).ContextMenu(a.cardMenu(item)).Children(func() {
		// 顶部渐变条：单选时单击重命名，多选时可整条点击选中
		ui.Box().Style(s.Height(36), s.NoShrink(true), ui.GradientFill(grad), s.Cursor(s.CursorPointer)).
			OnClick(func() {
				if a.selectionMode.Get() {
					a.selectItem(item.ID, 0)
					return
				}
				a.openCardRename(item)
			}).
			Tooltip(func() string {
				if a.selectionMode.Get() {
					return ""
				}
				return i18n.L("panel.rename")
			}).Children(func() {
			ui.Row().Style(s.Padding(0, 10), s.Height(36), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(item.Name).Style(s.Of(cardHeaderText, s.Grow(1)))
			})
		})
		// 内容区：多选模式下整块可点击选中
		ui.Column().Style(s.Grow(1), s.Padding(10, 12, 8, 12), s.Gap(6), s.MinHeight(0), s.Overflow(s.Clip),
			s.When(func() bool { return a.selectionMode.Get() }, s.Cursor(s.CursorPointer))).
			OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind != ui.PointerPress || ev.Button != 0 {
					return
				}
				if ev.Clicks >= 2 && !a.selectionMode.Get() {
					a.defaultAction(item)
					return
				}
				a.selectItem(item.ID, ev.Mods)
			}).Children(func() {
			a.cardPreview(item)
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Textf("%d %s", len([]rune(paste.PlainTextOf(item))), i18n.L("timeline.count.chars")).
					Style(s.Of(cardMetaText, s.Grow(1)))
				ui.Text(relativeTime(item.CopiedAt)).Style(cardMetaText)
			})
		})
		// 选中操作栏
		ui.Show(selected, func() {
			ui.Column().Style(s.Gap(0), s.NoShrink(true)).Children(func() {
				ui.Divider()
				ui.Row().Style(s.Padding(3, 6), s.Gap(0), s.Align(s.Center)).Children(func() {
					iconAction(icons.IconClipboard, s.Hex("#007AFF"), i18n.L("timeline.help.copy"), func() {
						a.paste.Paste(item, false)
						a.hidePanel()
					})
					iconAction(icons.IconText, s.Hex("#30B0C0"), i18n.L("timeline.help.pastePlain"), func() {
						a.paste.Paste(item, true)
						a.hidePanel()
					})
					iconAction(icons.IconKeyboard, s.Hex("#FF9500"), i18n.L("timeline.help.directPaste"), func() {
						a.paste.DirectPaste(item)
					})
					ui.Box().Style(s.Of(cardAction, s.TextColor(s.Hex("#5856D6")))).
						Tooltip(i18n.L("timeline.help.addToBoard")).Menu(func(m *ui.Menu) {
						for _, b := range a.store.ListPinboards() {
							if b.ID == a.store.DefaultBoardID {
								continue
							}
							board := b
							name := b.Name
							if b.Name == store.FavoritesBoard {
								name = i18n.L("timeline.addToFavorites")
							}
							it := m.Item(name)
							if b.Name == store.FavoritesBoard {
								it.Icon(icons.StarMenuIcon())
							}
							it.OnClick(func() { a.addToBoard(item.ID, board.ID) })
						}
					}).Children(func() {
						ui.Icon(icons.IconFolderAdd).Style(s.FontSize(14))
					})
					iconAction(icons.IconTrash, s.Hex("#FF3B30"), i18n.L("timeline.help.delete"), func() {
						a.deleteFromCurrentBoard(item.ID)
					})
				})
			})
		})
		// 多选角标
		ui.Show(func() bool { return a.selectionMode.Get() || multi() }, func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(6), s.Left(6),
				s.Width(18), s.Height(18), s.Radius(9),
				s.Background(s.RGBA(0, 0, 0, 0.18)),
				s.When(multi, s.Background(s.Palette.Accent)),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Show(multi, func() {
					ui.Text(func() string {
						for i, id := range a.selectedOrder.Get() {
							if id == item.ID {
								return strconv.Itoa(i + 1)
							}
						}
						return "✓"
					}).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Hex("#FFFFFF")))
				})
			})
		})
		// 右上角来源应用图标
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(6), s.Right(6),
			s.Width(24), s.Height(24), s.Radius(6),
			s.Background(palette.Main),
			s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1), s.BorderColor(s.Hex("#FFFFFF")),
			s.Overflow(s.Clip),
		).Tooltip(item.SourceApp).Children(func() {
			bundleID := item.Metadata["bundleID"]
			if b := icons.AppIconBitmap(bundleID); b != nil {
				ui.Image(b).Fit(ui.Cover).Style(s.Width(24), s.Height(24))
				return
			}
			ui.Icon(typeIconFor(item)).Style(s.FontSize(12), s.TextColor(s.Hex("#FFFFFF")))
		})
	})
}

func typeIconFor(item model.ClipItem) *ui.SVG {
	switch item.Type {
	case model.TypeText:
		return icons.IconText
	case model.TypeLink:
		return icons.IconLink
	case model.TypeImage:
		return icons.IconPalette
	case model.TypeFile:
		return icons.IconFile
	case model.TypeColor:
		return icons.IconPalette
	}
	return icons.IconClipboard
}

func (a *App) cardMenu(item model.ClipItem) func(*ui.Menu) {
	return func(m *ui.Menu) {
		for _, b := range a.store.ListPinboards() {
			if b.Name != store.FavoritesBoard {
				continue
			}
			fav := b
			if a.store.IsPinned(item.ID, fav.ID) {
				m.Item(i18n.L("timeline.removeFromFavorites")).OnClick(func() {
					a.store.Unpin(item.ID, fav.ID)
					a.refresh()
					a.toast(i18n.L("toast.removedFromFavorites"))
				})
			} else {
				m.Item(i18n.L("timeline.addToFavorites")).OnClick(func() { a.addToBoard(item.ID, fav.ID) })
			}
			break
		}
		m.Item(i18n.L("timeline.help.pastePlain")).OnClick(func() {
			a.paste.Paste(item, true)
		})
	}
}

func (a *App) cardPreview(item model.ClipItem) {
	box := s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Radius(8))
	switch item.Type {
	case model.TypeImage:
		if b := thumbnail(item.ContentRef); b != nil {
			ui.Image(b).Fit(ui.Contain).Style(s.Of(box, s.Background(s.LightDark(s.Hex("#ECECF0"), s.Hex("#262626")))))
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
		ui.Box().Style(s.Of(box, s.Background(c), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
			if hex != "" {
				ui.Text(hex).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colorTextOn(hex)))
			}
		})
		return
	case model.TypeFile:
		name := item.Text
		if name == "" && item.ContentRef != "" {
			name = filepath.Base(item.ContentRef)
		}
		ui.Box().Style(s.Of(box, s.Background(s.LightDark(s.Hex("#EFEFF4"), s.Hex("#2A2A2A"))), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center), s.Gap(8))).Children(func() {
			if b := icons.FileIconBitmap(item.ContentRef); b != nil {
				ui.Image(b).Fit(ui.Contain).Style(s.Width(36), s.Height(36))
			} else {
				ui.Icon(icons.IconFile).Style(s.FontSize(30), s.TextColor(s.Hex("#007AFF")))
			}
			ui.Column().Style(s.Gap(2), s.MaxWidth(160)).Children(func() {
				ui.Text(fileExtLabel(item.ContentRef)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.NoWrap(true))
				ui.Text(name).Style(s.Of(cardMetaText, s.NoWrap(true)))
			})
		})
		return
	}
	// 文本超出卡片高度时在卡片内滚动查看，不截断行数与内容。
	scroll := s.Of(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Radius(8))
	txtStyle := s.Of(cardBodyText, s.Width(s.Fill))
	if item.Type == model.TypeLink {
		txtStyle = s.Of(txtStyle, s.TextColor(s.Hex("#007AFF")))
	}
	// 富文本（如高亮代码）按原样式渲染，不显示 HTML 源码，也不退化为纯文本。
	if item.Metadata["rich"] == "html" && item.ContentRef != "" {
		if spans := richSpans(item.ContentRef); len(spans) > 0 {
			ui.ScrollView().Style(scroll).Children(func() {
				ui.Show(func() bool { return !a.selectionMode.Get() }, func() {
					ui.Spans(spans).Style(txtStyle).Selectable().ContextMenu(a.cardMenu(item))
				}, func() {
					ui.Spans(spans).Style(txtStyle).ContextMenu(a.cardMenu(item))
				})
			})
			return
		}
	}
	text := paste.PlainTextOf(item)
	if runes := []rune(text); len(runes) > 20000 {
		text = string(runes[:20000]) + "…"
	}
	if text == "" {
		text = item.Name
	}
	ui.ScrollView().Style(scroll).Children(func() {
		ui.Show(func() bool { return !a.selectionMode.Get() }, func() {
			ui.Text(text).Style(txtStyle).Selectable().ContextMenu(a.cardMenu(item))
		}, func() {
			ui.Text(text).Style(txtStyle).ContextMenu(a.cardMenu(item))
		})
	})
}

func colorTextOn(hex string) s.Color {
	v, _ := strings.CutPrefix(strings.ToUpper(strings.TrimSpace(hex)), "#")
	if len(v) != 6 {
		return s.Hex("#FFFFFF")
	}
	n, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return s.Hex("#FFFFFF")
	}
	r, g, b := int(n>>16&0xFF), int(n>>8&0xFF), int(n&0xFF)
	if 0.299*float64(r)+0.587*float64(g)+0.114*float64(b) > 186 {
		return s.Hex("#000000")
	}
	return s.Hex("#FFFFFF")
}

func fileExtLabel(path string) string {
	ext, _ := strings.CutPrefix(strings.ToUpper(filepath.Ext(path)), ".")
	if ext == "" {
		return "FILE"
	}
	return ext
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + " 分钟前"
	case d < 24*time.Hour:
		return strconv.Itoa(int(d.Hours())) + " 小时前"
	default:
		return strconv.Itoa(int(d.Hours()/24)) + " 天前"
	}
}
