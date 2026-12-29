// 主面板：矢量工具栏、可拖拽侧栏、内嵌搜索、三种时间线布局与面板快捷键。
package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/icons"
	"mini-clipboard-go/internal/model"
	"mini-clipboard-go/internal/store"
	"mini-clipboard-go/internal/theme"
)

var (
	rootRow   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	toolBtn   = s.Of(s.Width(26), s.Height(26), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Pressed(s.Scale(0.92)))
	sideRow   = s.Of(s.Padding(4, 10), s.Gap(8), s.Height(30), s.Radius(8), s.Align(s.Center), s.TextColor(s.Palette.Text), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
	sideRowOn = s.Of(s.Background(s.Transparent), s.TextColor(s.Hex("#FFFFFF")), s.Hover(s.Background(s.Transparent)))
)

func (a *App) panelView() {
	c := ui.Current()
	a.panelCtx = c
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(theme.ThemeBackground())
	}))

	// 方向键、默认动作、预览、删除与快速粘贴
	ui.Shortcut(0, ui.KeyLeft, func() { a.moveSelection(-1) })
	ui.Shortcut(0, ui.KeyRight, func() { a.moveSelection(1) })
	ui.Shortcut(0, ui.KeyUp, func() { a.moveSelectionVertical(-1) })
	ui.Shortcut(0, ui.KeyDown, func() { a.moveSelectionVertical(1) })
	ui.Shortcut(0, ui.KeyEnter, func() {
		if item, ok := a.selectedItem(); ok {
			a.defaultAction(item)
		}
	})
	ui.Shortcut(ui.Shift, ui.KeyEnter, func() {
		if item, ok := a.selectedItem(); ok {
			a.paste.Paste(item, true)
			a.hidePanel()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if item, ok := a.selectedItem(); ok {
			a.paste.DirectPaste(item)
		}
	})
	ui.Shortcut(0, ui.KeySpace, func() { a.openPreview() })
	ui.Shortcut(0, ui.KeyBackspace, func() {
		if id := a.selectedID.Peek(); id != "" {
			a.deleteFromCurrentBoard(id)
		}
	})
	ui.Shortcut(0, ui.KeyDelete, func() {
		if id := a.selectedID.Peek(); id != "" {
			a.deleteFromCurrentBoard(id)
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyBackspace, func() { a.confirmDeleteSelected() })
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.searchOpen.Peek() {
			a.query.Set("")
			a.searchOpen.Set(false)
			a.refresh()
		} else {
			a.forceHidePanel()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { a.searchOpen.Set(true) })
	for i := 1; i <= 9; i++ {
		key := ui.Key0 + ui.Key(i)
		idx := i
		ui.Shortcut(ui.Cmd, key, func() { a.quickPaste(idx, false) })
		ui.Shortcut(ui.Cmd|ui.Shift, key, func() { a.quickPaste(idx, true) })
	}

	ui.Row().Style(rootRow).Children(func() {
		ui.Show(func() bool { return !a.sidebarCollapsed.Get() }, func() {
			a.sidebar(vibrant)
		}, func() {
			a.collapsedSidebar(vibrant)
		})
		a.separator()
		a.mainArea()
	})

	a.overlays()
}

func (a *App) separator() {
	var dragging bool
	var startX, startW float32
	ui.Box().Style(s.Width(8), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorResizeEW)).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				dragging = true
				startX, startW = ev.Window.X, float32(a.sidebarWidth())
			case ui.PointerMove:
				if !dragging {
					return
				}
				w := startW + (ev.Window.X - startX)
				if w < 44 {
					w = 44
				}
				if w > 480 {
					w = 480
				}
				a.setSidebarWidth(w)
			case ui.PointerRelease, ui.PointerCancel:
				dragging = false
			}
		}).Children(func() {
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
	})
}

func (a *App) sidebar(vibrant ui.Reader[bool]) {
	st := s.Of(s.Width(float32(a.sidebarWidth())), s.NoShrink(true), s.Padding(10, 10), s.Gap(8))
	if !vibrant.Peek() {
		st = s.Of(st, s.Background(theme.ThemeSidebar()))
	}
	ui.Column().Style(st).Children(func() {
		a.sidebarToolbar()
		ui.Show(func() bool { return a.searchOpen.Get() }, func() {
			ui.SearchField(a.query).Label(i18n.L("panel.search")).Placeholder(i18n.L("panel.search")).
				AutoFocus().Ref(&a.searchField).Style(s.Width(s.Fill), s.Height(28), s.FontSize(12))
		})
		ui.Show(func() bool { return a.selectionMode.Get() || len(a.selectedIDs.Get()) > 0 }, func() {
			a.selectionActions()
		}, func() {
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.For(a.boards, func(b model.Pinboard) string { return b.ID }, func(b model.Pinboard) {
						a.boardRow(b)
					})
				})
			})
		})
	})
}

func (a *App) collapsedSidebar(vibrant ui.Reader[bool]) {
	st := s.Of(s.Width(44), s.NoShrink(true), s.Padding(10, 6), s.Gap(10), s.Align(s.Center))
	if !vibrant.Peek() {
		st = s.Of(st, s.Background(theme.ThemeSidebar()))
	}
	ui.Column().Style(st).Children(func() {
		ui.Box().Style(toolBtn).Tooltip(i18n.L("menu.panel")).OnClick(func() {
			a.sidebarCollapsed.Set(false)
			a.cfg.SidebarCollapsed = false
			a.saveSettings()
		}).Children(func() { ui.Icon(icons.IconChevronR).Style(s.FontSize(13)) })
		a.pinButton()
		ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.newBoard")).OnClick(func() {
			a.newBoardName.Set("")
			a.newBoardOpen.Set(true)
		}).Children(func() { ui.Icon(icons.IconPlus).Style(s.FontSize(13)) })
		ui.Box().Style(toolBtn).Tooltip(i18n.L("settings.historyLayout")).OnClick(a.cycleLayout).Children(func() {
			ui.Icon(func() *ui.SVG {
				switch a.layout.Get() {
				case "grid":
					return icons.IconList
				case "vertical":
					return icons.IconColumns
				default:
					return icons.IconGrid
				}
			}).Style(s.FontSize(13))
		})
		ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.search")).OnClick(func() {
			a.sidebarCollapsed.Set(false)
			a.cfg.SidebarCollapsed = false
			a.searchOpen.Set(true)
			a.saveSettings()
		}).Children(func() { ui.Icon(icons.IconSearch).Style(s.FontSize(13)) })
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.For(a.boards, func(b model.Pinboard) string { return b.ID }, func(b model.Pinboard) {
					active := func() bool { return a.selectedBoardID.Get() == b.ID }
					ui.Box().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
						Tooltip(b.Name).OnClick(func() { a.selectBoard(b.ID) }).Children(func() {
						ui.Box().Style(s.Width(12), s.Height(12), s.Radius(6), s.Background(s.Hex(theme.BoardColorHex(b.Color)))).
							Style(s.When(active, s.BorderWidth(2), s.BorderColor(s.Palette.Accent)))
					})
				})
			})
		})
	})
}

func (a *App) pinButton() {
	pinned := func() bool { return a.pinned.Get() }
	ui.Box().Style(s.Of(toolBtn,
		s.When(pinned, s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)))).
		Tooltip(func() string {
			if a.pinned.Peek() {
				return i18n.L("panel.unpin")
			}
			return i18n.L("panel.pin")
		}).OnClick(a.togglePin).Children(func() {
		ui.Icon(func() *ui.SVG {
			if a.pinned.Get() {
				return icons.IconPin
			}
			return icons.IconPinOff
		}).Style(s.FontSize(13))
	})
}

func (a *App) sidebarToolbar() {
	ui.Row().Style(s.Gap(4), s.Height(28), s.Align(s.Center)).Children(func() {
		ui.Box().Style(toolBtn).Tooltip(i18n.L("menu.panel")).OnClick(func() {
			a.sidebarCollapsed.Set(true)
			a.cfg.SidebarCollapsed = true
			a.saveSettings()
		}).Children(func() { ui.Icon(icons.IconChevronL).Style(s.FontSize(13)) })
		a.pinButton()
		if a.query.Peek() != "" {
			ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.clear")).OnClick(func() {
				a.query.Set("")
				a.refresh()
			}).Children(func() { ui.Icon(icons.IconClose).Style(s.FontSize(11)) })
		}
		ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.newBoard")).OnClick(func() {
			a.newBoardName.Set("")
			a.newBoardOpen.Set(true)
		}).Children(func() { ui.Icon(icons.IconPlus).Style(s.FontSize(13)) })
		ui.Box().Style(toolBtn).Tooltip(i18n.L("settings.historyLayout")).OnClick(a.cycleLayout).Children(func() {
			ui.Icon(func() *ui.SVG {
				switch a.layout.Get() {
				case "grid":
					return icons.IconList
				case "vertical":
					return icons.IconColumns
				default:
					return icons.IconGrid
				}
			}).Style(s.FontSize(13))
		})
		ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.selection.count", 0)).OnClick(a.toggleSelectionMode).Children(func() {
			ui.Icon(func() *ui.SVG {
				if a.selectionMode.Get() {
					return icons.IconCheck
				}
				return icons.IconCheckOff
			}).Style(s.FontSize(14))
		})
		ui.Spacer()
		ui.Box().Style(toolBtn).Tooltip(i18n.L("panel.search")).OnClick(func() {
			a.searchOpen.Set(!a.searchOpen.Peek())
		}).Children(func() { ui.Icon(icons.IconSearch).Style(s.FontSize(13)) })
	})
}

func (a *App) cycleLayout() {
	next := "grid"
	switch a.cfg.Layout {
	case "horizontal":
		next = "grid"
	case "grid":
		next = "vertical"
	default:
		next = "horizontal"
	}
	a.setLayout(next)
}

func (a *App) boardRow(b model.Pinboard) {
	active := func() bool { return a.selectedBoardID.Get() == b.ID }
	grad := theme.HeaderGradient(theme.Palettes[0])
	row := ui.Row().Style(
		s.Of(sideRow, s.When(active, s.Of(sideRowOn, ui.GradientFill(grad)))),
	).Children(func() {
		ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Hex(theme.BoardColorHex(b.Color))),
			s.When(active, s.BorderWidth(1), s.BorderColor(s.Hex("#FFFFFF"))))
		if b.Name == store.FavoritesBoard {
			ui.Icon(icons.IconStar).Style(s.FontSize(11), s.TextColor(s.Hex("#FBBF24")))
		}
		ui.Text(b.Name).Style(s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.NoWrap(true)))
	}).OnClick(func() { a.selectBoard(b.ID) })
	if b.ID != a.store.DefaultBoardID {
		row.ContextMenu(func(m *ui.Menu) {
			m.Item(i18n.L("panel.editName")).OnClick(func() {
				a.editBoard.Set(b)
				a.editBoardName.Set(b.Name)
				a.renameBoardOpen.Set(true)
			})
			m.Item(i18n.L("panel.changeColor")).OnClick(func() {
				a.editBoard.Set(b)
				a.colorBoardOpen.Set(true)
			})
			m.Item(i18n.L("panel.deleteBoard")).Danger().OnClick(func() {
				a.store.DeletePinboard(b.ID)
				a.selectedBoardID.Set(a.store.DefaultBoardID)
				a.refresh()
			})
		})
	}
}

func (a *App) selectBoard(id string) {
	a.selectedBoardID.Set(id)
	a.clearSelection()
	a.refresh()
}

func selectionAction(icon *ui.SVG, color s.Color, label string, onClick func()) {
	ui.Box().Style(s.Of(sideRow, s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Height(30))).
		OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(13), s.Width(16), s.TextColor(color))
		ui.Text(label).Style(s.FontSize(12), s.NoWrap(true), s.Grow(1))
	})
}

func (a *App) selectionActions() {
	ui.Column().Style(s.Gap(6), s.Padding(8), s.Width(s.Fill), s.Radius(10), s.Background(theme.ThemeCard()), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Textf(i18n.L("panel.selection.count"), len(a.selectedIDs.Get())).
			Style(s.FontSize(12), s.Padding(2, 4, 4, 4), s.TextColor(s.Palette.TextMuted))
		selectionAction(icons.IconText, s.Hex("#30B0C0"), i18n.L("panel.selection.plain"), func() { a.pasteSelected(true) })
		selectionAction(icons.IconClipboard, s.Hex("#007AFF"), i18n.L("panel.selection.rich"), func() { a.pasteSelected(false) })
		selectionAction(icons.IconKeyboard, s.Hex("#FF9500"), i18n.L("panel.selection.direct"), a.directPasteSelected)
		ui.Box().Style(s.Of(sideRow, s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Height(30))).Menu(func(m *ui.Menu) {
			for _, b := range a.store.ListPinboards() {
				if b.ID == a.store.DefaultBoardID {
					continue
				}
				board := b
				m.Item(b.Name).OnClick(func() { a.addSelectedToBoard(board.ID) })
			}
		}).Children(func() {
			ui.Icon(icons.IconFolderAdd).Style(s.FontSize(13), s.Width(16), s.TextColor(s.Hex("#5856D6")))
			ui.Text(i18n.L("panel.selection.board")).Style(s.FontSize(12), s.NoWrap(true), s.Grow(1))
		})
		selectionAction(icons.IconTrash, s.Palette.Danger, i18n.L("panel.selection.delete"), a.confirmDeleteSelected)
		selectionAction(icons.IconClose, s.Palette.TextMuted, i18n.L("panel.selection.clear"), a.clearSelection)
	})
}

func (a *App) mainArea() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Background(theme.ThemeBackground())).Children(func() {
		ui.Dynamic(func() {
			switch a.layout.Get() {
			case "vertical":
				ui.ScrollView().Style(s.Grow(1), s.Padding(12, 12)).Children(func() {
					ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
						ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
							a.cardView(it, 240, 220)
						})
					})
				})
			case "grid":
				ui.ScrollView().Style(s.Grow(1), s.Padding(12, 12)).Children(func() {
					ui.Box().Style(s.Columns(s.Repeat(a.gridColumns(), s.Fr(1))), s.Gap(12), s.Width(s.Fill)).Children(func() {
						ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
							a.cardView(it, 240, 220)
						})
					})
				})
			default:
				ui.Row().Style(s.Grow(1), s.Gap(12), s.Padding(12, 12), s.Align(s.Start), s.Justify(s.Start)).Children(func() {
					ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
						a.cardView(it, 300, 236)
					})
				})
			}
		})
	})
}
