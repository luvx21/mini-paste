// 图标：内置 SVG 矢量图标，并通过 MyGo Shell 获取真实的应用与文件类型图标。
package icons

import (
	"bytes"
	"image/png"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// SetRuntimeReady 标记 MyGo 主循环已启动；Shell 图标 API 需要在运行态调用。
func SetRuntimeReady(v bool) { runtimeReady = v }

var runtimeReady bool

func mustSVG(doc string) *ui.SVG {
	return ui.MustParseSVG([]byte(doc))
}

var (
	IconClipboard = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M9 3h6a2 2 0 0 1 2 2v1h2a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h2V5a2 2 0 0 1 2-2zm0 2v1h6V5H9zM7 11h10v2H7zm0 4h7v2H7z"/></svg>`)
	IconText      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M4 4h16v2.5h-6.75V20h-2.5V6.5H4z"/></svg>`)
	IconKeyboard  = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M3 6a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2zm3 3v2h2V9zm3 0v2h2V9zm3 0v2h2V9zm3 0v2h2V9zM6 13v2h12v-2zm-1 4v1.5h3V17zm4 0v1.5h6V17zm7 0v1.5h3V17z"/></svg>`)
	IconTrash     = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M9 3h6l1 2h5v2H3V5h5zm-4 5h14l-1 12a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2zm4 3v8h2v-8zm4 0v8h2v-8z"/></svg>`)
	IconFolderAdd = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M3 6a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v1H3zm0 4h18v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2zm8 2v2h-2v2h2v2h2v-2h2v-2h-2v-2z"/></svg>`)
	IconSearch    = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M10.5 3a7.5 7.5 0 0 1 5.95 12.06l4.25 4.24-1.4 1.41-4.24-4.25A7.5 7.5 0 1 1 10.5 3zm0 2a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11z"/></svg>`)
	IconPlus      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M11 4h2v7h7v2h-7v7h-2v-7H4v-2h7z"/></svg>`)
	IconChevronL  = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M14.7 4.3 8 11l6.7 6.7-1.4 1.4L5.2 11l8.1-8.1z"/></svg>`)
	IconChevronR  = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M9.3 4.3 16 11l-6.7 6.7 1.4 1.4L18.8 11l-8.1-8.1z"/></svg>`)
	IconGrid      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M4 4h7v7H4zm9 0h7v7h-7zM4 13h7v7H4zm9 0h7v7h-7z"/></svg>`)
	IconList      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M4 5h16v2H4zm0 6h16v2H4zm0 6h16v2H4z"/></svg>`)
	IconColumns   = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M4 4h16v16H4zm2 2v12h3V6zm5 0v12h3V6zm5 0v12h2V6z"/></svg>`)
	IconCheck     = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm-1.2 14.2-4-4 1.4-1.4 2.6 2.6 5.6-5.6 1.4 1.4z"/></svg>`)
	IconCheckOff  = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20zm0 2a8 8 0 1 1 0 16 8 8 0 0 1 0-16zm-1.2 12.2-4-4 1.4-1.4 2.6 2.6 5.6-5.6 1.4 1.4z"/></svg>`)
	IconPin       = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M16 3a5 5 0 0 1 5 5c0 3.5-2.5 6-5 6.7V20l-2 1-1-2-3 1-1-1 2.5-4.2A7 7 0 0 1 3 8a5 5 0 0 1 5-5zm-3 2H8a3 3 0 0 0-3 3 5 5 0 0 0 3.2 4.6l3.6-6.1A3 3 0 0 0 13 5z"/></svg>`)
	IconPinOff    = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M16 3a5 5 0 0 1 5 5c0 3.4-2.4 5.9-5 6.7V20l-2 1-1-2-3 1-1-1 2.5-4.2A7 7 0 0 1 3 8a5 5 0 0 1 5-5zm0 2h-3a3 3 0 0 0-3 3 5 5 0 0 0 3.2 4.6l3.6-6.1A3 3 0 0 0 16 5z"/></svg>`)
	IconStar      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21l1.2-6.8-5-4.9 6.9-1z"/></svg>`)
	IconClose     = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="m5.6 4.2 6.4 6.4 6.4-6.4 1.4 1.4-6.4 6.4 6.4 6.4-1.4 1.4-6.4-6.4-6.4 6.4-1.4-1.4 6.4-6.4-6.4-6.4z"/></svg>`)
	IconFile      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M5 2h9l5 5v15H5zm9 2v5h5z"/></svg>`)
	IconLink      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M9.5 14.5a4 4 0 0 1 0-5.66l3.54-3.54a4 4 0 0 1 5.66 5.66l-1.42 1.41-1.41-1.41 1.41-1.42a2 2 0 0 0-2.83-2.83L8.32 9.85a2 2 0 0 0 0 2.83zm5-5a4 4 0 0 1 0 5.66l-3.54 3.54a4 4 0 0 1-5.66-5.66l1.42-1.41 1.41 1.41-1.41 1.42a2 2 0 0 0 2.83 2.83l3.54-3.54a2 2 0 0 0 0-2.83z"/></svg>`)
	IconPalette   = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2a10 10 0 0 0 0 20h1.5a2 2 0 0 0 1.6-3.2 1.6 1.6 0 0 1 1.3-2.6H18a4 4 0 0 0 4-4A10 10 0 0 0 12 2zm-4.5 9a1.5 1.5 0 1 1 0-3 1.5 1.5 0 0 1 0 3zm3-4a1.5 1.5 0 1 1 0-3 1.5 1.5 0 0 1 0 3zm4 0a1.5 1.5 0 1 1 0-3 1.5 1.5 0 0 1 0 3zm3.5 4a1.5 1.5 0 1 1 0-3 1.5 1.5 0 0 1 0 3z"/></svg>`)
	IconSettings  = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33 1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82 1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>`)
	IconPower     = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 3v9"/><path d="M6.4 6.4a8 8 0 1 0 11.2 0"/></svg>`)
	IconInfo      = mustSVG(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 11v5"/><path d="M12 8h.01"/></svg>`)
)

var (
	appPathsOnce sync.Once
	appPaths     map[string]string
	iconCache    = struct {
		sync.Mutex
		apps   map[string]*ui.Bitmap
		types  map[string]*ui.Bitmap
		colors map[string][3]float64
	}{apps: map[string]*ui.Bitmap{}, types: map[string]*ui.Bitmap{}, colors: map[string][3]float64{}}
)

func newMenuIcon(svg *ui.SVG) *mygo.MenuIcon {
	icon, err := mygo.NewMenuIconSVG(svg, true)
	if err != nil {
		return nil
	}
	return icon
}

var (
	StarMenuIcon     = sync.OnceValue(func() *mygo.MenuIcon { return newMenuIcon(IconStar) })
	PanelMenuIcon    = sync.OnceValue(func() *mygo.MenuIcon { return newMenuIcon(IconClipboard) })
	SettingsMenuIcon = sync.OnceValue(func() *mygo.MenuIcon { return newMenuIcon(IconSettings) })
	QuitMenuIcon     = sync.OnceValue(func() *mygo.MenuIcon { return newMenuIcon(IconPower) })
)

func loadAppPaths() {
	appPathsOnce.Do(func() {
		appPaths = map[string]string{}
		if !runtimeReady {
			return
		}
		apps, err := mygo.Shell.InstalledApps()
		if err != nil {
			return
		}
		for _, a := range apps {
			if a.ID != "" && a.Path != "" {
				appPaths[a.ID] = a.Path
			}
		}
	})
}

// AppIconBitmap 取来源应用的系统图标，按 bundleID 缓存。
func AppIconBitmap(bundleID string) *ui.Bitmap {
	if !runtimeReady || bundleID == "" {
		return nil
	}
	iconCache.Lock()
	if b, ok := iconCache.apps[bundleID]; ok {
		iconCache.Unlock()
		return b
	}
	iconCache.Unlock()

	loadAppPaths()
	path := appPaths[bundleID]
	if path == "" {
		return nil
	}
	data, err := mygo.Shell.FileIcon(path, 48)
	if err != nil || len(data) == 0 {
		return nil
	}
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	iconCache.Lock()
	iconCache.apps[bundleID] = b
	if c, ok := dominantColor(data); ok {
		iconCache.colors[bundleID] = c
	}
	iconCache.Unlock()
	return b
}

// AppIconColor 返回以应用图标主色为准的 RGB（0~255）。
func AppIconColor(bundleID string) ([3]float64, bool) {
	iconCache.Lock()
	c, ok := iconCache.colors[bundleID]
	iconCache.Unlock()
	return c, ok
}

func dominantColor(data []byte) ([3]float64, bool) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return [3]float64{}, false
	}
	bounds := img.Bounds()
	var sumR, sumG, sumB, weight float64
	for y := bounds.Min.Y; y < bounds.Max.Y; y += 2 {
		for x := bounds.Min.X; x < bounds.Max.X; x += 2 {
			r, g, b, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			rf, gf, bf := float64(r>>8), float64(g>>8), float64(b>>8)
			// 忽略接近灰白的像素，保留图标的主题色。
			max, min := rf, rf
			if gf > max {
				max = gf
			}
			if bf > max {
				max = bf
			}
			if gf < min {
				min = gf
			}
			if bf < min {
				min = bf
			}
			if max-min < 24 || min > 220 {
				continue
			}
			w := (max - min) / 255.0
			sumR += rf * w
			sumG += gf * w
			sumB += bf * w
			weight += w
		}
	}
	if weight < 1 {
		return [3]float64{}, false
	}
	return [3]float64{sumR / weight, sumG / weight, sumB / weight}, true
}

// FileIconBitmap 取文件类型的系统图标，按扩展名缓存。
func FileIconBitmap(path string) *ui.Bitmap {
	if !runtimeReady || path == "" {
		return nil
	}
	ext, _ := strings.CutPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if ext == "" {
		return nil
	}
	iconCache.Lock()
	if b, ok := iconCache.types[ext]; ok {
		iconCache.Unlock()
		return b
	}
	iconCache.Unlock()

	data, err := mygo.Shell.TypeIcon(ext, 48)
	if err != nil || len(data) == 0 {
		return nil
	}
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	iconCache.Lock()
	iconCache.types[ext] = b
	iconCache.Unlock()
	return b
}
