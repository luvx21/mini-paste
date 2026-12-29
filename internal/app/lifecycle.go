// 应用生命周期：初始化服务、创建窗口与托盘、注册全局快捷键。
package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/icons"
	"mini-clipboard-go/internal/shortcuts"
)

var showPanelAccel string

func Run(trayIcon []byte) error {

	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})

	mygo.App.WhenReady(func() {
		a := NewApp(appSupportDir())
		a.runtime = true
		icons.SetRuntimeReady(true)
		applyThemeSource(a.cfg.Appearance)
		a.monitor.Start()

		w, h := a.panelSize()
		a.panel = mygo.NewWindow(mygo.WindowOptions{
			Panel:        true,
			Hidden:       true,
			Frameless:    true,
			Transparent:  true,
			Vibrancy:     mygo.VibrancyPopover,
			CornerRadius: int(a.cfg.PanelCornerRadius),
			Width:        w,
			Height:       h,
			Content:      ui.View(a.panelView),
		})
		a.panel.OnBlur(a.hidePanel)
		a.panel.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting {
				e.PreventDefault()
				a.hidePanel()
			}
		})

		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "Mini Clipboard",
			Menu:           buildTrayMenu(a),
		})
		if err != nil {
			log.Println("tray:", err)
		} else {
			a.tray = tray
		}

		a.updateGlobalShortcut()
		if err := mygo.GlobalShortcut.Register("Cmd+Shift+C", func() {
			if a.paste.IsStackActive() {
				a.paste.DeliverStack()
				a.toast(i18n.L("toast.stackOff"))
			} else {
				a.paste.ActivateStack(true)
				a.toast(i18n.L("toast.stackOn"))
			}
		}); err != nil {
			log.Println("stack shortcut:", err)
		}
	})

	return mygo.App.Run()
}

func buildTrayMenu(a *App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: i18n.L("menu.panel"), Accelerator: shortcuts.AcceleratorFor(a.cfg.ShowPanelShortcut), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.togglePanel()
		}},
		{Label: i18n.L("menu.settings"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.openSettings()
		}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
}

func (a *App) updateGlobalShortcut() {
	if !a.runtime {
		return
	}
	accel := shortcuts.AcceleratorFor(a.cfg.ShowPanelShortcut)
	if accel == showPanelAccel {
		return
	}
	if showPanelAccel != "" {
		mygo.GlobalShortcut.Unregister(showPanelAccel)
	}
	showPanelAccel = accel
	if accel != "" {
		if err := mygo.GlobalShortcut.Register(accel, a.togglePanel); err != nil {
			log.Println("show panel shortcut:", err)
		}
	}
	if a.tray != nil {
		a.tray.SetMenu(buildTrayMenu(a))
	}
}

func (a *App) openSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     i18n.L("settings.title"),
		Width:     780,
		Height:    480,
		MinWidth:  680,
		MinHeight: 440,
		Content:   ui.View(a.settingsView),
	})
}
