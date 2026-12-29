// 快捷键转换：在设置文件的按键写法与 MyGo 快捷键之间互转。
package shortcuts

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

func ParseStoredShortcut(s string) ui.KeyShortcut {
	var mods ui.Modifiers
	var key ui.Key
	for p := range strings.SplitSeq(strings.ToLower(strings.TrimSpace(s)), "+") {
		switch p {
		case "cmd", "command", "super", "meta":
			mods |= ui.Cmd
		case "shift":
			mods |= ui.Shift
		case "ctrl", "control":
			mods |= ui.Ctrl
		case "alt", "option":
			mods |= ui.Alt
		case "return", "enter":
			key = ui.KeyEnter
		case "space":
			key = ui.KeySpace
		case "escape", "esc":
			key = ui.KeyEscape
		case "backspace":
			key = ui.KeyBackspace
		case "delete", "del":
			key = ui.KeyDelete
		case "tab":
			key = ui.KeyTab
		default:
			rs := []rune(p)
			if len(rs) == 1 {
				c := rs[0]
				if c >= 'a' && c <= 'z' {
					key = ui.KeyA + ui.Key(c-'a')
				} else if c >= '0' && c <= '9' {
					key = ui.Key0 + ui.Key(c-'0')
				}
			}
		}
	}
	return ui.KeyShortcut{Mods: mods, Key: key}
}

func ShortcutToStored(k ui.KeyShortcut) string {
	var parts []string
	if k.Mods&ui.Ctrl != 0 && k.Mods&ui.Cmd != ui.Ctrl {
		parts = append(parts, "ctrl")
	}
	if k.Mods&ui.Alt != 0 {
		parts = append(parts, "alt")
	}
	if k.Mods&ui.Shift != 0 {
		parts = append(parts, "shift")
	}
	if k.Mods&ui.Cmd != 0 {
		parts = append(parts, "cmd")
	}
	if k.Key >= ui.KeyA && k.Key <= ui.KeyZ {
		parts = append(parts, string(rune('a'+int(k.Key-ui.KeyA))))
	} else if k.Key >= ui.Key0 && k.Key <= ui.Key9 {
		parts = append(parts, string(rune('0'+int(k.Key-ui.Key0))))
	} else if k.Key == ui.KeyEnter {
		parts = append(parts, "return")
	} else if k.Key == ui.KeySpace {
		parts = append(parts, "space")
	} else if k.Key == ui.KeyEscape {
		parts = append(parts, "escape")
	} else if k.Key == ui.KeyBackspace {
		parts = append(parts, "backspace")
	} else if k.Key == ui.KeyDelete {
		parts = append(parts, "delete")
	} else if k.Key == ui.KeyTab {
		parts = append(parts, "tab")
	}
	return strings.Join(parts, "+")
}

func AcceleratorFor(s string) string {
	return ParseStoredShortcut(s).Accelerator()
}
