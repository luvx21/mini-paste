// 设置页：宽窗口双栏原生表单，修改后立即保存并生效。
package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/icons"
	"mini-clipboard-go/internal/shortcuts"
	"mini-clipboard-go/internal/theme"
)

var (
	settingsSection = s.Of(s.Padding(14, 16), s.Gap(10), s.Radius(12), s.Background(theme.ThemeCard()), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	settingsHeader  = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.Gap(8), s.Align(s.Center))
	settingsRow     = s.Of(s.Align(s.Center), s.Gap(10))
	settingsLabel   = s.Of(s.FontSize(13), s.Grow(1))
)

func (a *App) settingsView() {
	c := ui.Current()
	cfg := a.cfg
	days := ui.NewSignal(float64(cfg.HistoryRetentionDays))
	maxItems := ui.NewSignal(float64(cfg.HistoryMaxItems))
	appearance := ui.NewSignal(indexOf([]string{"system", "light", "dark"}, cfg.Appearance))
	defaultAction := ui.NewSignal(indexOf([]string{"copy", "paste"}, cfg.DefaultAction))
	layout := ui.NewSignal(indexOf([]string{"horizontal", "grid", "vertical"}, cfg.Layout))
	vOffset := ui.NewSignal(cfg.PanelPositionVertical)
	hOffset := ui.NewSignal(cfg.PanelPositionHorizontal)
	hWidth := ui.NewSignal(cfg.PanelHorizontalWidthPercent)
	vHeight := ui.NewSignal(cfg.PanelVerticalHeightPercent)
	gWidth := ui.NewSignal(cfg.PanelGridWidthPercent)
	gHeight := ui.NewSignal(cfg.PanelGridHeightPercent)
	radius := ui.NewSignal(cfg.PanelCornerRadius)
	shortcut := ui.NewSignal(shortcuts.ParseStoredShortcut(cfg.ShowPanelShortcut))

	ui.Effect(func() {
		a.cfg.HistoryRetentionDays = int(days.Get())
		a.cfg.HistoryMaxItems = int(maxItems.Get())
		a.cfg.Appearance = []string{"system", "light", "dark"}[appearance.Get()]
		a.cfg.DefaultAction = []string{"copy", "paste"}[defaultAction.Get()]
		a.cfg.Layout = []string{"horizontal", "grid", "vertical"}[layout.Get()]
		a.cfg.PanelPositionVertical = vOffset.Get()
		a.cfg.PanelPositionHorizontal = hOffset.Get()
		a.cfg.PanelHorizontalWidthPercent = hWidth.Get()
		a.cfg.PanelVerticalHeightPercent = vHeight.Get()
		a.cfg.PanelGridWidthPercent = gWidth.Get()
		a.cfg.PanelGridHeightPercent = gHeight.Get()
		a.cfg.PanelCornerRadius = radius.Get()
		a.cfg.ShowPanelShortcut = shortcuts.ShortcutToStored(shortcut.Get())
		a.saveSettings()
		a.layout.Set(a.cfg.Layout)
		a.refresh()
		a.updateGlobalShortcut()
		_ = c
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(18, 20)).Children(func() {
		ui.Column().Style(s.Gap(14), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(28), s.Height(28), s.Radius(8), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(icons.IconClipboard).Style(s.FontSize(15), s.TextColor(s.Hex("#FFFFFF")))
				})
				ui.Text(i18n.L("settings.title")).Style(s.FontSize(19), s.FontWeight(s.Bold))
			})
			ui.Row().Style(s.Gap(12), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(12)).Children(func() {
					ui.Column().Style(settingsSection).Children(func() {
						ui.Row().Style(settingsHeader).Children(func() {
							ui.Icon(icons.IconClipboard).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
							ui.Text(i18n.L("settings.section.general"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Textf("%s: %d", i18n.L("settings.retentionDays"), int(days.Get())).Style(settingsLabel)
							ui.Stepper(days, 7, 365, 1).Label(i18n.L("settings.retentionDays"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Textf("%s: %d", i18n.L("settings.maxItems"), int(maxItems.Get())).Style(settingsLabel)
							ui.Stepper(maxItems, 50, 500, 50).Label(i18n.L("settings.maxItems"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Text(i18n.L("settings.appearance")).Style(settingsLabel)
							ui.Segmented(appearance, i18n.L("appearance.system"), i18n.L("appearance.light"), i18n.L("appearance.dark")).Label(i18n.L("settings.appearance"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Text(i18n.L("settings.defaultAction")).Style(settingsLabel)
							ui.Segmented(defaultAction, i18n.L("defaultAction.copy"), i18n.L("defaultAction.paste")).Label(i18n.L("settings.defaultAction"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Text(i18n.L("settings.historyLayout")).Style(settingsLabel)
							ui.Segmented(layout, i18n.L("layout.horizontal"), i18n.L("layout.grid"), i18n.L("layout.vertical")).Label(i18n.L("settings.historyLayout"))
						})
					})
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(12)).Children(func() {
					ui.Column().Style(settingsSection).Children(func() {
						ui.Row().Style(settingsHeader).Children(func() {
							ui.Icon(icons.IconColumns).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
							ui.Text(i18n.L("settings.panelPosition"))
						})
						ui.Dynamic(func() {
							switch layout.Get() {
							case 1:
								a.settingsSlider(i18n.L("settings.panel.width"), gWidth, 40, 100)
								a.settingsSlider(i18n.L("settings.panel.height"), gHeight, 40, 100)
							case 2:
								a.settingsSlider(i18n.L("settings.panelPosition.hori"), hOffset, -100, 100)
								a.settingsSlider(i18n.L("settings.panel.height"), vHeight, 40, 100)
							default:
								a.settingsSlider(i18n.L("settings.panelPosition.vert"), vOffset, -100, 100)
								a.settingsSlider(i18n.L("settings.panel.length"), hWidth, 40, 100)
							}
							a.settingsSlider(i18n.L("settings.panel.cornerRadius"), radius, 0, 48)
						})
					})
					ui.Column().Style(settingsSection).Children(func() {
						ui.Row().Style(settingsHeader).Children(func() {
							ui.Icon(icons.IconKeyboard).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
							ui.Text(i18n.L("shortcuts.title"))
						})
						ui.Row().Style(settingsRow).Children(func() {
							ui.Text(i18n.L("shortcuts.panel")).Style(settingsLabel)
							ui.ShortcutRecorder(shortcut).Label(i18n.L("shortcuts.panel")).Style(s.Width(190))
						})
					})
				})
			})
		})
	})
}

func (a *App) settingsSlider(label string, value *ui.Signal[float64], lo, hi float64) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Textf("%s: %.0f", label, value.Get()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Slider(value, lo, hi).Label(label).Style(s.Width(s.Fill))
	})
}

func indexOf(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	return 0
}
