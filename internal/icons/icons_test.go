// 图标测试：托盘菜单图标可正常渲染为模板图。
package icons

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/egoist/mygo"
)

func TestTrayMenuIcons(t *testing.T) {
	for name, icon := range map[string]func() *mygo.MenuIcon{
		"panel":    PanelMenuIcon,
		"settings": SettingsMenuIcon,
		"quit":     QuitMenuIcon,
	} {
		ic := icon()
		if ic == nil {
			t.Fatalf("%s menu icon is nil", name)
		}
		p := ic.PlatformMenuIcon()
		if p == nil || !p.Template || len(p.PNG) == 0 {
			t.Fatalf("%s menu icon is not a template PNG: %+v", name, p)
		}
		img, err := png.Decode(bytes.NewReader(p.PNG))
		if err != nil {
			t.Fatalf("%s menu icon PNG: %v", name, err)
		}
		if img.Bounds().Dx() < 16 || img.Bounds().Dy() < 16 {
			t.Fatalf("%s menu icon too small: %v", name, img.Bounds())
		}
		var ink int
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
					ink++
				}
			}
		}
		ratio := float64(ink) / float64(b.Dx()*b.Dy())
		if ratio < 0.05 || ratio > 0.9 {
			t.Fatalf("%s menu icon ink ratio %.2f, looks blank or solid", name, ratio)
		}
	}
}
