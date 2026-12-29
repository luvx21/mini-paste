// 主题配色：复刻原应用的卡片渐变条、看板颜色与深浅色背景。
package theme

import (
	"hash/fnv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mini-clipboard-go/internal/icons"
	"mini-clipboard-go/internal/model"
)

type HeaderPalette struct {
	Main      s.Color
	Secondary s.Color
}

var (
	bgLight      = s.Hex("#F5F5F7")
	bgDark       = s.Hex("#252525")
	sidebarLight = s.Hex("#F0F0F5")
	sidebarDark  = s.Hex("#2C2C2C")
	cardLight    = s.Hex("#FFFFFF")
	cardDark     = s.Hex("#333333")
)

func ThemeBackground() s.Color { return s.LightDark(bgLight, bgDark) }
func ThemeSidebar() s.Color    { return s.LightDark(sidebarLight, sidebarDark) }
func ThemeCard() s.Color       { return s.LightDark(cardLight, cardDark) }

var Palettes = []HeaderPalette{
	{Main: s.LightDark(s.Hex("#8C7CF0"), s.Hex("#7C6CE0")), Secondary: s.LightDark(s.Hex("#C6B9FF"), s.Hex("#5A4BC0"))},
	{Main: s.LightDark(s.Hex("#60A5FA"), s.Hex("#2563EB")), Secondary: s.LightDark(s.Hex("#93C5FD"), s.Hex("#1E40AF"))},
	{Main: s.LightDark(s.Hex("#34D399"), s.Hex("#059669")), Secondary: s.LightDark(s.Hex("#6EE7B7"), s.Hex("#065F46"))},
	{Main: s.LightDark(s.Hex("#FB923C"), s.Hex("#EA580C")), Secondary: s.LightDark(s.Hex("#FDBA74"), s.Hex("#9A3412"))},
	{Main: s.LightDark(s.Hex("#F472B6"), s.Hex("#DB2777")), Secondary: s.LightDark(s.Hex("#FBCFE8"), s.Hex("#9D174D"))},
	{Main: s.LightDark(s.Hex("#2DD4BF"), s.Hex("#0D9488")), Secondary: s.LightDark(s.Hex("#5EEAD4"), s.Hex("#115E59"))},
	{Main: s.LightDark(s.Hex("#FBBF24"), s.Hex("#D97706")), Secondary: s.LightDark(s.Hex("#FDE68A"), s.Hex("#92400E"))},
	{Main: s.LightDark(s.Hex("#F87171"), s.Hex("#DC2626")), Secondary: s.LightDark(s.Hex("#FCA5A5"), s.Hex("#991B1B"))},
}

// paletteRefs 与 Palettes 一一对应，用于在浅色模式下匹配应用图标主色。
var paletteRefs = [][3]float64{
	{140, 124, 240},
	{96, 165, 250},
	{52, 211, 153},
	{251, 146, 60},
	{244, 114, 182},
	{45, 212, 191},
	{251, 191, 36},
	{248, 113, 113},
}

// PaletteFor 优先按来源应用图标主色选择渐变，取不到时按 bundleID 稳定哈希。
func PaletteFor(item model.ClipItem) HeaderPalette {
	key := item.Metadata["bundleID"]
	if key == "" {
		key = item.SourceApp
	}
	if key == "" {
		return Palettes[0]
	}
	if c, ok := icons.AppIconColor(key); ok {
		best, bestDist := 0, 1e18
		for i, ref := range paletteRefs {
			d := colorDist(c, ref)
			if d < bestDist {
				best, bestDist = i, d
			}
		}
		return Palettes[best]
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return Palettes[int(h.Sum32())%len(Palettes)]
}

func colorDist(a, b [3]float64) float64 {
	var sum float64
	for i := range 3 {
		d := a[i] - b[i]
		sum += d * d
	}
	return sum
}

func HeaderGradient(p HeaderPalette) ui.LinearGradient {
	return ui.LinearGradient{
		Angle: 135,
		Stops: []ui.GradientStop{
			{Color: p.Main, At: 0},
			{Color: p.Secondary, At: 1},
		},
	}
}

var boardColors = map[string]string{
	"red":    "#F87171",
	"orange": "#FB923C",
	"yellow": "#FBBF24",
	"green":  "#34D399",
	"blue":   "#60A5FA",
	"indigo": "#8C7CF0",
	"purple": "#C084FC",
	"pink":   "#F472B6",
}

func BoardColorHex(c *string) string {
	if c == nil || *c == "" {
		return "#8C7CF0"
	}
	if v, ok := boardColors[strings.ToLower(*c)]; ok {
		return v
	}
	return *c
}

func BoardPalette(b model.Pinboard, fallback HeaderPalette) HeaderPalette {
	c := s.Hex(BoardColorHex(b.Color))
	return HeaderPalette{Main: c, Secondary: c.Alpha(0.75)}
}
