// 应用生命周期：初始化服务、创建窗口与托盘、注册全局快捷键。
package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mini-paste/internal/i18n"
	"mini-paste/internal/icons"
	"mini-paste/internal/shortcuts"
)

// ⌘+, 仅在应用处于使用状态时生效：面板与设置窗口各自注册窗口内快捷键，托盘菜单显示同一组合键。
const (
	settingsMenuAccel = "CmdOrCtrl+,"
	quitMenuAccel     = "Cmd+Q"
)

var showPanelAccel, stackAccel string

func Run(trayIcon, appIcon []byte) error {

	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})

	mygo.App.WhenReady(func() {
		a := NewApp(appSupportDir())
		a.setAppIcon(appIcon)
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
		a.panel.OnResize(a.capturePanelSize)
		a.panel.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting {
				e.PreventDefault()
				a.hidePanel()
			}
		})

		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "Mini Paste",
			Menu:           buildTrayMenu(a),
		})
		if err != nil {
			log.Println("tray:", err)
		} else {
			a.tray = tray
		}

		a.updateGlobalShortcut()
	})

	return mygo.App.Run()
}

func buildTrayMenu(a *App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: i18n.L("menu.panel"), Icon: icons.PanelMenuIcon(), Accelerator: shortcuts.AcceleratorFor(a.cfg.ShowPanelShortcut), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.togglePanel()
		}},
		{Label: i18n.L("menu.settings"), Icon: icons.SettingsMenuIcon(), Accelerator: settingsMenuAccel, Click: func(*mygo.MenuItem, *mygo.Window) {
			a.openSettings()
		}},
		mygo.Separator(),
		// 退出项沿用系统角色行为，但显示中文标签，避免菜单中英文混杂、宽度被英文撑大。
		{Role: mygo.RoleQuit, Label: i18n.L("menu.quit"), Icon: icons.QuitMenuIcon(), Accelerator: quitMenuAccel},
	})
}

func (a *App) toggleStack() {
	if a.paste.IsStackActive() {
		a.paste.DeliverStack()
		a.toast(i18n.L("toast.stackOff"))
	} else {
		a.paste.ActivateStack(true)
		a.toast(i18n.L("toast.stackOn"))
	}
}

func (a *App) updateGlobalShortcut() {
	if !a.runtime {
		return
	}
	accel := shortcuts.AcceleratorFor(a.cfg.ShowPanelShortcut)
	if accel != showPanelAccel {
		if showPanelAccel != "" {
			mygo.GlobalShortcut.Unregister(showPanelAccel)
		}
		showPanelAccel = accel
		if accel != "" {
			if err := mygo.GlobalShortcut.Register(accel, a.togglePanel); err != nil {
				log.Println("show panel shortcut:", err)
			}
		}
	}
	stack := shortcuts.AcceleratorFor(a.cfg.StackShortcut)
	if stack == accel {
		stack = ""
	}
	if stack != stackAccel {
		if stackAccel != "" {
			mygo.GlobalShortcut.Unregister(stackAccel)
		}
		stackAccel = stack
		if stack != "" {
			if err := mygo.GlobalShortcut.Register(stack, a.toggleStack); err != nil {
				log.Println("stack shortcut:", err)
			}
		}
	}
	if a.tray != nil {
		a.tray.SetMenu(buildTrayMenu(a))
	}
}

func (a *App) openSettings() {
	a.refreshAccessibility()
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     i18n.L("settings.title"),
		Width:     760,
		Height:    540,
		MinWidth:  680,
		MinHeight: 440,
		Vibrancy:  mygo.VibrancySidebar,
		Content:   ui.View(a.settingsView),
	})
	a.settingsWin.OnClose(func(*mygo.CloseEvent) {
		a.settingsWin = nil
		a.panelSizeSignals = map[string]*ui.Signal[float64]{}
	})
	mygo.App.Focus()
	a.settingsWin.Show()
	a.settingsWin.Focus()
}
