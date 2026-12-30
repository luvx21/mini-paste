// 设置页：左侧五个导航入口，右侧展示对应设置区域，修改后立即保存并生效。
package app

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/config"
	"mini-paste/internal/i18n"
	"mini-paste/internal/icons"
	"mini-paste/internal/shortcuts"
	"mini-paste/internal/theme"
)

const (
	settingsControlWidth = 264
	aboutRepoURL         = "https://github.com/luvx21/mini-paste"
)

var (
	settingsSection = s.Of(
		s.Padding(4, 16), s.Radius(16),
		s.Background(theme.ThemeCard()),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.LightDark(s.RGBA(0, 0, 0, 0.06), s.RGBA(0, 0, 0, 0.22))}),
	)
	settingsRow   = s.Of(s.Align(s.Center), s.Gap(10), s.MinHeight(44))
	settingsLabel = s.Of(s.FontSize(13), s.Grow(1), s.NoWrap(true))
	settingsUnit  = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(16))
	settingsSep   = s.Of(s.Height(1), s.Background(s.Palette.Border))
	refKeyBadge   = s.Of(s.FontSize(10), s.FontWeight(s.Medium), s.Font("SF Mono"),
		s.TextColor(s.Palette.TextMuted), s.Background(theme.ThemeCard()), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(4), s.Padding(2, 5), s.NoWrap(true))
	settingsControlRow = s.Of(s.Width(settingsControlWidth), s.Align(s.Center), s.Justify(s.End), s.Gap(6))
	permissionBadge    = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.Radius(6), s.Padding(3, 8), s.NoWrap(true))
	permissionGranted  = s.Of(permissionBadge,
		s.TextColor(s.Hex("#34C759")), s.Background(s.Hex("#34C759").Alpha(0.14)))
	permissionDenied = s.Of(permissionBadge,
		s.TextColor(s.Hex("#FF9500")), s.Background(s.Hex("#FF9500").Alpha(0.14)))
)

func (a *App) settingsView() {
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(theme.ThemeBackground())
	}))
	ui.Shortcut(ui.Cmd, ui.KeyComma, a.openSettings)
	cfg := a.cfg
	section := ui.NewSignal(0)
	days := ui.NewSignal(float64(cfg.HistoryRetentionDays))
	maxItems := ui.NewSignal(float64(cfg.HistoryMaxItems))
	appearance := ui.NewSignal(max(0, slices.Index([]string{"system", "light", "dark"}, cfg.Appearance)))
	defaultAction := ui.NewSignal(max(0, slices.Index([]string{"copy", "paste"}, cfg.DefaultAction)))
	layout := ui.NewSignal(max(0, slices.Index([]string{"horizontal", "grid", "vertical"}, cfg.Layout)))
	vOffset := ui.NewSignal(cfg.PanelPositionVertical)
	hOffset := ui.NewSignal(cfg.PanelPositionHorizontal)
	hWidth := ui.NewSignal(cfg.PanelHorizontalWidthPercent)
	hHeight := ui.NewSignal(cfg.PanelHorizontalHeightPercent)
	vWidth := ui.NewSignal(cfg.PanelVerticalWidthPercent)
	vHeight := ui.NewSignal(cfg.PanelVerticalHeightPercent)
	gWidth := ui.NewSignal(cfg.PanelGridWidthPercent)
	gHeight := ui.NewSignal(cfg.PanelGridHeightPercent)
	radius := ui.NewSignal(cfg.PanelCornerRadius)
	shortcut := ui.NewSignal(shortcuts.ParseStoredShortcut(cfg.ShowPanelShortcut))
	stackShortcut := ui.NewSignal(shortcuts.ParseStoredShortcut(cfg.StackShortcut))

	ui.Effect(func() {
		a.cfg.HistoryRetentionDays = int(days.Get())
		a.cfg.HistoryMaxItems = int(maxItems.Get())
		a.cfg.Appearance = []string{"system", "light", "dark"}[appearance.Get()]
		a.cfg.DefaultAction = []string{"copy", "paste"}[defaultAction.Get()]
		a.cfg.Layout = []string{"horizontal", "grid", "vertical"}[layout.Get()]
		a.cfg.PanelPositionVertical = vOffset.Get()
		a.cfg.PanelPositionHorizontal = hOffset.Get()
		a.cfg.PanelHorizontalWidthPercent = hWidth.Get()
		a.cfg.PanelHorizontalHeightPercent = hHeight.Get()
		a.cfg.PanelVerticalWidthPercent = vWidth.Get()
		a.cfg.PanelVerticalHeightPercent = vHeight.Get()
		a.cfg.PanelGridWidthPercent = gWidth.Get()
		a.cfg.PanelGridHeightPercent = gHeight.Get()
		a.cfg.PanelCornerRadius = radius.Get()
		a.cfg.ShowPanelShortcut = shortcuts.ShortcutToStored(shortcut.Get())
		a.cfg.StackShortcut = shortcuts.ShortcutToStored(stackShortcut.Get())
		if a.cfg.ShowPanelShortcut == a.cfg.StackShortcut {
			a.cfg.StackShortcut = ""
		}
		a.saveSettings()
		a.layout.Set(a.cfg.Layout)
		a.refresh()
		a.updateGlobalShortcut()
		a.applyPanelFrame()
	})

	ui.Row().Style(rootRow).Children(func() {
		sideStyle := s.Of(s.Width(180), s.NoShrink(true), s.Padding(16, 12), s.Gap(14))
		ui.Column().Style(s.Dynamic(func() s.Attr {
			if vibrant.Get() {
				return sideStyle
			}
			return s.Of(sideStyle, s.Background(theme.ThemeSidebar()))
		})).Children(func() {
			grad := theme.HeaderGradient(theme.Palettes[0])
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(0, 4)).Children(func() {
				ui.Box().Style(
					s.Width(30), s.Height(30), s.Radius(9), ui.GradientFill(grad),
					s.Align(s.Center), s.Justify(s.Center),
					s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: theme.Palettes[0].Main.Alpha(0.35)}),
				).Children(func() {
					ui.Icon(icons.IconClipboard).Style(s.FontSize(15), s.TextColor(s.Hex("#FFFFFF")))
				})
				ui.Text(i18n.L("settings.title")).Style(s.FontSize(16), s.FontWeight(s.Bold))
			})
			ui.Column().Style(s.Gap(4)).Children(func() {
				settingsNavItem(section, 0, icons.IconClipboard, i18n.L("settings.section.general"))
				settingsNavItem(section, 1, icons.IconColumns, i18n.L("settings.panelPosition"))
				settingsNavItem(section, 2, icons.IconKeyboard, i18n.L("shortcuts.title"))
				settingsNavItem(section, 3, icons.IconList, i18n.L("shortcuts.ref"))
				settingsNavItem(section, 4, icons.IconInfo, i18n.L("settings.section.about"))
			})
		})
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
		ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(22, 26)).Children(func() {
			ui.Dynamic(func() {
				cur := section.Get()
				title, hint := "", ""
				switch cur {
				case 1:
					title, hint = i18n.L("settings.panelPosition"), i18n.L("settings.section.panel.hint")
				case 2:
					title, hint = i18n.L("shortcuts.title"), i18n.L("settings.section.shortcuts.hint")
				case 3:
					title, hint = i18n.L("shortcuts.ref"), i18n.L("settings.section.ref.hint")
				case 4:
					title = i18n.L("settings.section.about")
				default:
					title, hint = i18n.L("settings.section.general"), i18n.L("settings.section.general.hint")
				}
				ui.Column().Style(s.Gap(14), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Gap(3)).Children(func() {
						ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
						if hint != "" {
							ui.Text(hint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						}
					})
					switch cur {
					case 1:
						var width, height *ui.Signal[float64]
						switch layout.Get() {
						case 1:
							width, height = gWidth, gHeight
						case 2:
							width, height = vWidth, vHeight
						default:
							width, height = hWidth, hHeight
						}
						a.panelSizeSignals = map[string]*ui.Signal[float64]{"width": width, "height": height}
						ui.Column().Style(settingsSection).Children(func() {
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.panel.width")).Style(settingsLabel)
								settingsNumber(width, config.PanelSizeMinPercent, config.PanelSizeMaxPercent, 1, i18n.L("settings.panel.width"), i18n.L("settings.unit.percent"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.panel.height")).Style(settingsLabel)
								settingsNumber(height, config.PanelSizeMinPercent, config.PanelSizeMaxPercent, 1, i18n.L("settings.panel.height"), i18n.L("settings.unit.percent"))
							})
							if layout.Get() != 1 {
								ui.Box().Style(settingsSep)
								offsets := []float64{-100, 0, 100}
								if layout.Get() == 2 {
									settingsPreset(i18n.L("settings.panelPosition.hori"), hOffset, offsets,
										[]string{i18n.L("settings.mark.left"), i18n.L("settings.mark.center"), i18n.L("settings.mark.right")})
								} else {
									settingsPreset(i18n.L("settings.panelPosition.vert"), vOffset, offsets,
										[]string{i18n.L("settings.mark.top"), i18n.L("settings.mark.center"), i18n.L("settings.mark.bottom")})
								}
							}
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.panel.cornerRadius")).Style(settingsLabel)
								settingsNumber(radius, 0, 48, 1, i18n.L("settings.panel.cornerRadius"), i18n.L("settings.unit.px"))
							})
						})
					case 2:
						ui.Column().Style(settingsSection).Children(func() {
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("shortcuts.panel")).Style(settingsLabel)
								ui.Row().Style(settingsControlRow).Children(func() {
									ui.ShortcutRecorder(shortcut).Label(i18n.L("shortcuts.panel")).
										Style(s.Width(settingsControlWidth), s.Height(30))
								})
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("shortcuts.stack")).Style(settingsLabel)
								ui.Row().Style(settingsControlRow).Children(func() {
									ui.ShortcutRecorder(stackShortcut).Label(i18n.L("shortcuts.stack")).
										Style(s.Width(settingsControlWidth), s.Height(30))
								})
							})
						})
					case 3:
						a.settingsShortcutRef()
					case 4:
						a.settingsAboutView()
					default:
						ui.Column().Style(settingsSection).Children(func() {
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.retentionDays")).Style(settingsLabel)
								settingsNumber(days, 7, 365, 1, i18n.L("settings.retentionDays"), i18n.L("settings.unit.days"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.maxItems")).Style(settingsLabel)
								settingsNumber(maxItems, 50, 500, 50, i18n.L("settings.maxItems"), i18n.L("settings.unit.items"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.appearance")).Style(settingsLabel)
								settingsSegmented(appearance, i18n.L("settings.appearance"),
									i18n.L("appearance.system"), i18n.L("appearance.light"), i18n.L("appearance.dark"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.defaultAction")).Style(settingsLabel)
								settingsSegmented(defaultAction, i18n.L("settings.defaultAction"),
									i18n.L("defaultAction.copy"), i18n.L("defaultAction.paste"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.L("settings.historyLayout")).Style(settingsLabel)
								settingsSegmented(layout, i18n.L("settings.historyLayout"),
									i18n.L("layout.horizontal"), i18n.L("layout.grid"), i18n.L("layout.vertical"))
							})
							ui.Box().Style(settingsSep)
							ui.Row().Style(settingsRow).Children(func() {
								ui.Text(i18n.AccessibilityL("settings.accessibility")).Style(settingsLabel)
								ui.Row().Style(settingsControlRow).Children(func() {
									ui.Show(a.accessibility, func() {
										ui.Text(i18n.L("settings.permission.granted")).Style(permissionGranted)
									}, func() {
										ui.Text(i18n.L("settings.permission.denied")).Style(permissionDenied)
										ui.Button(i18n.L("settings.permission.enable")).Style(overlayBtn).OnClick(a.requestAccessibility)
									})
								})
							})
						})
					}
				})
			})
		})
	})
}

func settingsNavItem(sel *ui.Signal[int], idx int, icon *ui.SVG, label string) {
	active := func() bool { return sel.Get() == idx }
	grad := theme.HeaderGradient(theme.Palettes[0])
	ui.Row().Style(s.Of(sideRow, s.Height(36), s.Gap(10),
		s.When(active, s.Of(sideRowOn, ui.GradientFill(grad))))).
		OnClick(func() { sel.Set(idx) }).Children(func() {
		ui.Icon(icon).Style(s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted),
			s.When(active, s.TextColor(s.Hex("#FFFFFF")))))
		ui.Text(label).Style(s.Of(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.NoWrap(true)))
	})
}

// settingsAboutView 展示应用图标、名称、打包版本、简介、项目主页与技术栈。
func (a *App) settingsAboutView() {
	version := mygo.App.Version()
	if version == "" {
		version = "dev"
	}
	ui.Column().Style(settingsSection).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(14), s.Padding(8, 4, 12, 4)).Children(func() {
			if a.appIcon != nil {
				ui.Image(a.appIcon).Style(s.Width(64), s.Height(64), s.Radius(16))
			} else {
				grad := theme.HeaderGradient(theme.Palettes[0])
				ui.Box().Style(s.Width(64), s.Height(64), s.Radius(16), ui.GradientFill(grad),
					s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(icons.IconClipboard).Style(s.FontSize(30), s.TextColor(s.Hex("#FFFFFF")))
				})
			}
			ui.Column().Style(s.Gap(3), s.Grow(1)).Children(func() {
				ui.Text("Mini Paste").Style(s.FontSize(20), s.FontWeight(s.Bold))
				ui.Text("v"+version).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Text(i18n.L("settings.about.summary")).Style(s.Padding(0, 4, 12, 4), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Box().Style(settingsSep)
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(i18n.L("settings.about.repo")).Style(settingsLabel)
			ui.Row().Style(settingsControlRow).Children(func() {
				ui.Link(i18n.L("settings.about.repoLabel"), aboutRepoURL).Style(s.FontSize(12))
			})
		})
		ui.Box().Style(settingsSep)
		ui.Row().Style(settingsRow).Children(func() {
			ui.Text(i18n.L("settings.about.stack")).Style(settingsLabel)
			ui.Row().Style(settingsControlRow).Children(func() {
				ui.Text(i18n.L("settings.about.stackValue")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

func settingsNumber(value *ui.Signal[float64], lo, hi, step float64, label, unit string) {
	ui.Row().Style(settingsControlRow).Children(func() {
		num := ui.NumberInput(value, lo, hi, step).Label(label)
		// 减号排到输入框左侧，保持「− 数值 + 单位」的顺序。
		num.Decrease().Style(s.Order(-1), s.Width(28), s.Height(28), s.Padding(0))
		num.Input().Style(s.Width(64), s.Height(28), s.Align(s.Center), s.FontSize(12))
		num.Increase().Style(s.Width(28), s.Height(28), s.Padding(0))
		if unit != "" {
			ui.Text(unit).Style(settingsUnit)
		}
	})
}

func settingsSegmented(value *ui.Signal[int], label string, labels ...string) {
	ui.Row().Style(settingsControlRow).Children(func() {
		ui.Segmented(value, labels...).FillEqually().Label(label).
			Style(s.Width(settingsControlWidth), s.Height(30))
	})
}

// settingsPreset 用分段按钮在预设档位间切换，避免拖动条在尺寸设置上难以对准。
func settingsPreset(label string, value *ui.Signal[float64], steps []float64, labels []string) {
	if len(steps) != len(labels) || len(steps) == 0 {
		return
	}
	idx := max(0, slices.IndexFunc(steps, func(step float64) bool { return step == value.Peek() }))
	sel := ui.NewSignal(idx)
	ui.Effect(func() {
		if i := sel.Get(); i >= 0 && i < len(steps) {
			value.Set(steps[i])
		}
	})
	ui.Watch(value.Get, func(v, _ float64) {
		if i := slices.IndexFunc(steps, func(step float64) bool { return step == v }); i >= 0 && i != sel.Peek() {
			sel.Set(i)
		}
	})
	ui.Row().Style(settingsRow).Children(func() {
		ui.Text(label).Style(settingsLabel)
		ui.Row().Style(settingsControlRow).Children(func() {
			ui.Segmented(sel, labels...).FillEqually().Label(label).
				Style(s.Width(settingsControlWidth), s.Height(30))
		})
	})
}

func (a *App) settingsShortcutRef() {
	panelKey := func() string {
		if text := shortcuts.ParseStoredShortcut(a.cfg.ShowPanelShortcut).String(); text != "" {
			return text
		}
		return i18n.L("shortcuts.unset")
	}
	stackKey := func() string {
		if text := shortcuts.ParseStoredShortcut(a.cfg.StackShortcut).String(); text != "" {
			return text
		}
		return i18n.L("shortcuts.unset")
	}

	globalRows := []struct {
		label string
		key   any
	}{
		{i18n.L("shortcuts.showPanel"), panelKey},
		{i18n.L("shortcuts.stack"), stackKey},
	}
	panelRows := []struct {
		label string
		key   string
	}{
		{i18n.L("shortcuts.openSettings"), "⌘,"},
		{i18n.L("shortcuts.quickPaste"), "⌘1…9"},
		{i18n.L("shortcuts.pastePlain"), "⇧↵ / ⇧⌘1…9"},
		{i18n.L("shortcuts.directPaste"), "⌘↵"},
		{i18n.L("shortcuts.defaultAction"), "↵"},
		{i18n.L("shortcuts.search"), "⌘F"},
		{i18n.L("shortcuts.preview"), "Space"},
		{i18n.L("shortcuts.close"), "Esc"},
		{i18n.L("shortcuts.delete"), "⌘⌫"},
		{i18n.L("shortcuts.move"), "← ↑ ↓ →"},
	}
	ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text(i18n.L("shortcuts.ref.global")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(settingsSection).Children(func() {
				for i, r := range globalRows {
					if i > 0 {
						ui.Box().Style(settingsSep)
					}
					settingsShortcutRow(r.label, r.key)
				}
			})
		})
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text(i18n.L("shortcuts.ref.panel")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(settingsSection).Children(func() {
				for i, r := range panelRows {
					if i > 0 {
						ui.Box().Style(settingsSep)
					}
					settingsShortcutRow(r.label, r.key)
				}
			})
		})
	})
}

func settingsShortcutRow(label string, key any) {
	ui.Row().Style(settingsRow).Children(func() {
		ui.Text(label).Style(settingsLabel)
		switch k := key.(type) {
		case string:
			ui.Text(k).Style(refKeyBadge)
		case func() string:
			ui.Text(k).Style(refKeyBadge)
		}
	})
}

func (a *App) refreshAccessibility() {
	a.accessibility.Set(permissionflow.Allowed(permissionflow.Accessibility))
}

func (a *App) requestAccessibility() {
	a.paste.RequestAccessibility()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		st, err := permissionflow.Wait(ctx, permissionflow.Accessibility)
		if err != nil {
			log.Println("accessibility status:", err)
			return
		}
		if st == permissionflow.Granted {
			mygo.RunOnMain(func() { a.accessibility.Set(true) })
		}
	}()
}
