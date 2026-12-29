// 剪贴板监听：监听系统粘贴板变化，解析文本、链接、图片、文件与颜色并收录。
package clipboard

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"mini-clipboard-go/internal/config"
	"mini-clipboard-go/internal/model"
	"mini-clipboard-go/internal/platform"
	"mini-clipboard-go/internal/store"
)

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

type ClipboardMonitor struct {
	settings   *config.SettingsStore
	OnCaptured func(model.ClipItem)
	mu         sync.Mutex
	suppress   time.Time
	stop       func()
}

func NewClipboardMonitor(settings *config.SettingsStore) *ClipboardMonitor {
	return &ClipboardMonitor{settings: settings}
}

func (m *ClipboardMonitor) Start() {
	m.Stop()
	m.stop = mygo.Clipboard.OnChanged(func() { m.poll() })
}

func (m *ClipboardMonitor) Stop() {
	if m.stop != nil {
		m.stop()
		m.stop = nil
	}
}

func (m *ClipboardMonitor) Suppress(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.suppress = time.Now().Add(d)
}

func (m *ClipboardMonitor) isSuppressed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return time.Now().Before(m.suppress)
}

func (m *ClipboardMonitor) poll() {
	if m.isSuppressed() {
		return
	}
	appName, bundleID := platform.FrontmostAppInfo()
	cfg := m.settings.Load()
	ignored := append(append([]string{}, cfg.IgnoredApps...), "dev.luvx.miniclipboard.go")
	if slices.Contains(ignored, bundleID) {
		return
	}
	item := parseClipboard(appName, bundleID)
	if item == nil {
		return
	}
	if m.OnCaptured != nil {
		m.OnCaptured(*item)
	}
}

func parseClipboard(appName, bundleID string) *model.ClipItem {
	meta := map[string]string{}
	if bundleID != "" {
		meta["bundleID"] = bundleID
	}
	newItem := func(t model.ClipType, ref, text string) *model.ClipItem {
		return &model.ClipItem{
			ID:         store.NewUUID(),
			Type:       t,
			Name:       string(t),
			ContentRef: ref,
			Text:       text,
			SourceApp:  appName,
			CopiedAt:   time.Now(),
			Metadata:   meta,
		}
	}

	formats := mygo.Clipboard.Formats()
	has := func(f transfer.Format) bool {
		return slices.Contains(formats, f)
	}

	plain := mygo.Clipboard.ReadText()
	trimmed := strings.TrimSpace(plain)
	// 高亮代码通常同时带有 HTML 与纯文本，优先按富文本收录，避免被识别成 HTML 文件。
	if !(has(transfer.HTML) && trimmed != "") {
		if files, err := mygo.Clipboard.ReadFiles(); err == nil && len(files) > 0 {
			path := files[0]
			return newItem(model.TypeFile, path, filepath.Base(path))
		}
	}
	if hex := detectHexColor(trimmed); hex != "" {
		meta["colorHex"] = hex
		return newItem(model.TypeColor, "", "")
	}

	if has(transfer.HTML) {
		if data, err := mygo.Clipboard.ReadFormat(transfer.HTML); err == nil && len(data) > 0 {
			ref := writeTemp("html", data)
			meta["rich"] = "html"
			text := plain
			if text == "" {
				text = html.UnescapeString(strings.TrimSpace(htmlTagRe.ReplaceAllString(string(data), " ")))
			}
			meta["plainSource"] = "pb"
			return newItem(model.TypeText, ref, text)
		}
	}

	if has(transfer.PNG) {
		if data, err := mygo.Clipboard.ReadFormat(transfer.PNG); err == nil && len(data) > 0 {
			ref := writeTemp("png", data)
			return newItem(model.TypeImage, ref, "")
		}
	}

	if has(transfer.URIList) {
		if data, err := mygo.Clipboard.ReadFormat(transfer.URIList); err == nil {
			for line := range strings.SplitSeq(string(data), "\n") {
				u := strings.TrimSpace(line)
				if u == "" || strings.HasPrefix(u, "#") {
					continue
				}
				if strings.HasPrefix(u, "file://") {
					if parsed, err := url.Parse(u); err == nil {
						return newItem(model.TypeFile, parsed.Path, filepath.Base(parsed.Path))
					}
				}
				if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
					meta["url"] = u
					return newItem(model.TypeLink, u, u)
				}
			}
		}
	}

	if trimmed != "" {
		if u, ok := parseWebURL(trimmed); ok {
			meta["url"] = u
			return newItem(model.TypeLink, u, trimmed)
		}
		const threshold = 4000
		if len(plain) > threshold {
			ref := writeTemp("txt", []byte(plain))
			preview := plain
			if len(preview) > 1200 {
				preview = preview[:1200]
			}
			return newItem(model.TypeText, ref, preview)
		}
		return newItem(model.TypeText, "", plain)
	}
	return nil
}

func writeTemp(ext string, data []byte) string {
	f, err := os.CreateTemp("", "miniclipboard-*."+ext)
	if err != nil {
		return ""
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return ""
	}
	_ = f.Close()
	return f.Name()
}

func parseWebURL(s string) (string, bool) {
	if strings.ContainsAny(s, " \t\r\n") {
		return "", false
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if (scheme == "http" || scheme == "https") && u.Host != "" {
		return u.String(), true
	}
	return "", false
}

func detectHexColor(s string) string {
	h := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(s)), "#")
	if len(h) != 6 && len(h) != 8 {
		return ""
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return ""
	}
	if len(h) == 8 {
		return fmt.Sprintf("#%02X%02X%02X", (v>>16)&0xFF, (v>>8)&0xFF, v&0xFF)
	}
	return "#" + h
}
