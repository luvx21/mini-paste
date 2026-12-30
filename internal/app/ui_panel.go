// 主面板：矢量工具栏、可拖拽侧栏、内嵌搜索、三种时间线布局与面板快捷键。
package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/i18n"
	"mini-paste/internal/icons"
	"mini-paste/internal/model"
	"mini-paste/internal/store"
	"mini-paste/internal/theme"
)

var (
	rootRow   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	toolBtn   = s.Of(s.Width(22), s.Height(26), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Pressed(s.Scale(0.92)))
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
	ui.Shortcut(0, ui.KeyLeft, func() { a.moveSelectionHorizontal(-1) })
	ui.Shortcut(0, ui.KeyRight, func() { a.moveSelectionHorizontal(1) })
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
		} else {
			a.forceHidePanel()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { a.searchOpen.Set(true) })

	// 输入即搜；开始搜索时记下选中项与滚动位置，清空搜索词后原样恢复。
	ui.Watch(a.query.Get, func(v, prev string) {
		if v == prev {
			return
		}
		if prev == "" && v != "" {
			a.preSearchSelected = a.selectedID.Peek()
			x, y, ok := a.panelScroll.Target()
			if !ok {
				x, y = a.panelScroll.X(), a.panelScroll.Y()
			}
			a.preSearchScroll = [2]float32{x, y}
		}
		a.refresh()
		if v == "" && prev != "" {
			if a.preSearchSelected != "" {
				for _, it := range a.items.Peek() {
					if it.ID == a.preSearchSelected {
						a.selectedID.Set(it.ID)
						break
					}
				}
			}
			a.panelScroll.ScrollTo(a.preSearchScroll[0], a.preSearchScroll[1])
			a.preSearchSelected = ""
		}
	})
	// 键盘移动选中后把卡片滚到可见区，避免选中项跑出窗口。
	ui.Watch(a.selectedID.Get, func(id, _ string) {
		if !a.scrollToSelected || id == "" {
			return
		}
		a.scrollToSelected = false
		if el, ok := a.cardElements[id]; ok {
			el.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, a.openSettings)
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
			field := ui.SearchField(a.query).OnSubmit(func() {})
			field.Placeholder(i18n.L("panel.search")).Label(i18n.L("panel.search"))
			field.AutoFocus().Ref(&a.searchField).Style(s.Width(s.Fill), s.Height(28), s.FontSize(12))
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

func toolButton[V ui.SVGValue](label string, icon V, onClick func()) {
	ui.Box().Style(toolBtn).Label(label).Tooltip(label).OnClick(onClick).Children(func() {
		ui.Icon(icon).Style(s.FontSize(13))
	})
}

func (a *App) collapsedSidebar(vibrant ui.Reader[bool]) {
	st := s.Of(s.Width(44), s.NoShrink(true), s.Padding(10, 6), s.Gap(10), s.Align(s.Center))
	if !vibrant.Peek() {
		st = s.Of(st, s.Background(theme.ThemeSidebar()))
	}
	ui.Column().Style(st).Tooltip(i18n.L("panel.collapsedHint")).ContextMenu(func(m *ui.Menu) {
		if a.pinned.Peek() {
			m.Item(i18n.L("panel.unpin")).OnClick(a.togglePin)
		} else {
			m.Item(i18n.L("panel.pin")).OnClick(a.togglePin)
		}
		m.Item(i18n.L("panel.newBoard")).OnClick(func() {
			a.newBoardName.Set("")
			a.newBoardOpen.Set(true)
		})
		m.Item(i18n.L("panel.layout")).OnClick(a.cycleLayout)
	}).Children(func() {
		toolButton(i18n.L("panel.expand"), icons.IconChevronR, func() {
			a.sidebarCollapsed.Set(false)
			a.cfg.SidebarCollapsed = false
			a.saveSettings()
		})
		toolButton(i18n.L("panel.search"), icons.IconSearch, func() {
			a.sidebarCollapsed.Set(false)
			a.cfg.SidebarCollapsed = false
			a.searchOpen.Set(true)
			a.saveSettings()
		})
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
	label := func() string {
		if a.pinned.Get() {
			return i18n.L("panel.unpin")
		}
		return i18n.L("panel.pin")
	}
	ui.Box().Style(s.Of(toolBtn,
		s.When(func() bool { return a.pinned.Get() }, s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)))).
		Label(label).Tooltip(label).OnClick(a.togglePin).Children(func() {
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
		toolButton(i18n.L("panel.collapse"), icons.IconChevronL, func() {
			a.sidebarCollapsed.Set(true)
			a.cfg.SidebarCollapsed = true
			a.saveSettings()
		})
		a.pinButton()
		toolButton(i18n.L("panel.newBoard"), icons.IconPlus, func() {
			a.newBoardName.Set("")
			a.newBoardOpen.Set(true)
		})
		toolButton(i18n.L("panel.layout"), func() *ui.SVG {
			switch a.layout.Get() {
			case "grid":
				return icons.IconList
			case "vertical":
				return icons.IconColumns
			default:
				return icons.IconGrid
			}
		}, a.cycleLayout)
		toolButton(i18n.L("panel.selection.mode"), func() *ui.SVG {
			if a.selectionMode.Get() {
				return icons.IconCheck
			}
			return icons.IconCheckOff
		}, a.toggleSelectionMode)
		toolButton(i18n.L("panel.search"), icons.IconSearch, func() {
			a.searchOpen.Set(!a.searchOpen.Peek())
		})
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
	ui.Row().Style(s.Of(sideRow, s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Height(30))).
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
		ui.Row().Style(s.Of(sideRow, s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Height(30))).Menu(func(m *ui.Menu) {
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
	size := ui.Current().Size()
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Background(theme.ThemeBackground())).Children(func() {
		ui.Dynamic(func() {
			sz := size.Get()
			m := computeCardMetrics(a.layout.Get(), sz.Width, sz.Height, float32(a.sidebarWidth()))
			a.cardElements = map[string]ui.Element{}
			switch a.layout.Get() {
			case "vertical":
				ui.ScrollView().Style(s.Grow(1), s.Padding(cardGap, cardGap)).TrackScroll(a.panelScroll).Children(func() {
					ui.Column().Style(s.Gap(cardGap), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
						ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
							a.cardView(it, m.cardW, m.cardW)
						})
					})
				})
			case "grid":
				ui.ScrollView().Style(s.Grow(1), s.Padding(cardGap, cardGap)).TrackScroll(a.panelScroll).Children(func() {
					ui.Box().Style(s.Columns(s.Repeat(m.cols, s.Fixed(m.cardW))), s.Gap(cardGap), s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
						ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
							a.cardView(it, m.cardW, m.cardW)
						})
					})
				})
			default:
				ui.ScrollView().Style(s.Grow(1), s.Padding(cardGap, cardGap), s.Direction(s.Horizontal), s.Overflow(s.ScrollX)).
					TrackScroll(a.panelScroll).Children(func() {
					ui.Box().Style(
						s.Rows(s.Repeat(m.rows, s.Fixed(m.cardW))),
						s.AutoColumns(s.Tracks(s.Fixed(m.cardW))),
						s.AutoFlow(s.FlowColumn),
						s.Gap(cardGap),
						s.AlignContent(s.Start),
					).Children(func() {
						ui.For(a.items, func(it model.ClipItem) string { return it.ID }, func(it model.ClipItem) {
							a.cardView(it, m.cardW, m.cardW)
						})
					})
				})
			}
		})
	})
}
