// 粘贴服务：写回系统剪贴板、模拟 Cmd+V 直接粘贴，以及顺序粘贴栈。
package paste

import (
	"context"
	"encoding/base64"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/transfer"

	"mini-clipboard-go/internal/clipboard"
	"mini-clipboard-go/internal/i18n"
	"mini-clipboard-go/internal/model"
	"mini-clipboard-go/internal/platform"
	"mini-clipboard-go/internal/store"
)

type PasteService struct {
	store       *store.IndexStore
	monitor     *clipboard.ClipboardMonitor
	OnHidePanel func()
	OnRefresh   func()
	OnToast     func(string)

	mu          sync.Mutex
	stack       []model.ClipItem
	stackActive bool
	stackAsc    bool
}

var accessibilityGuideOnce sync.Once

// AdviseAccessibility 提示一次权限引导，但不阻止尝试粘贴：
// CGEventPost 本身受系统 TCC 保护，权限检测未识别到授权时也可能实际可用。
func (p *PasteService) AdviseAccessibility() {
	if p.checkAccessibility() {
		return
	}
	log.Println("direct paste: accessibility check negative, attempting Cmd+V anyway")
	accessibilityGuideOnce.Do(func() {
		p.requestAccessibility()
		if p.OnToast != nil {
			p.OnToast(i18n.L("toast.accessibility"))
		}
	})
}

func NewPasteService(store *store.IndexStore, monitor *clipboard.ClipboardMonitor) *PasteService {
	return &PasteService{store: store, monitor: monitor, stackAsc: true}
}

func (p *PasteService) checkAccessibility() bool {
	return permissionflow.Allowed(permissionflow.Accessibility)
}

// requestAccessibility 先触发系统授权提示，再引导打开系统设置。
func (p *PasteService) requestAccessibility() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		st, err := permissionflow.Request(ctx, permissionflow.Accessibility)
		if err == nil && st == permissionflow.Granted {
			return
		}
		_, _ = permissionflow.Guide(ctx, permissionflow.Accessibility, permissionflow.GuideOptions{})
	}()
}

func (p *PasteService) Paste(item model.ClipItem, plain bool) {
	p.monitor.Suppress(time.Second)
	p.writeToPasteboard(item, plain)
	p.store.MoveToFront(item.ID)
	if p.OnRefresh != nil {
		p.OnRefresh()
	}
	if p.OnToast != nil {
		if plain {
			p.OnToast(i18n.L("toast.copiedPlain"))
		} else {
			p.OnToast(i18n.L("toast.copied"))
		}
	}
}

func (p *PasteService) DirectPaste(item model.ClipItem) {
	p.AdviseAccessibility()
	if p.OnHidePanel != nil {
		p.OnHidePanel()
	}
	p.monitor.Suppress(time.Second)
	p.writeToPasteboard(item, false)
	p.store.MoveToFront(item.ID)
	if p.OnRefresh != nil {
		p.OnRefresh()
	}
	p.TriggerPasteCommand()
}

func (p *PasteService) TriggerPasteCommand() {
	// 等待上一个应用恢复焦点（面板隐藏约 0.15s）
	go func() {
		time.Sleep(300 * time.Millisecond)
		if !platform.PostCommandV() {
			log.Println("direct paste: failed to post Cmd+V")
		}
	}()
}

func (p *PasteService) ActivateStack(asc bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stackActive = true
	p.stackAsc = asc
	p.stack = nil
}

func (p *PasteService) DeactivateStack() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stackActive = false
	p.stack = nil
}

func (p *PasteService) IsStackActive() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stackActive
}

func (p *PasteService) PushToStack(item model.ClipItem) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stackActive {
		p.stack = append(p.stack, item)
	}
}

// DeliverStack 依次把栈中条目写入剪贴板并粘贴，随后出栈并关闭栈。
func (p *PasteService) DeliverStack() {
	p.AdviseAccessibility()
	p.mu.Lock()
	seq := append([]model.ClipItem{}, p.stack...)
	asc := p.stackAsc
	p.stack = nil
	p.stackActive = false
	p.mu.Unlock()
	if len(seq) == 0 {
		return
	}
	if !asc {
		for i, j := 0, len(seq)-1; i < j; i, j = i+1, j-1 {
			seq[i], seq[j] = seq[j], seq[i]
		}
	}
	if p.OnHidePanel != nil {
		p.OnHidePanel()
	}
	p.monitor.Suppress(time.Duration(len(seq)+2) * time.Second)
	go func() {
		time.Sleep(300 * time.Millisecond)
		for _, item := range seq {
			p.writeToPasteboard(item, false)
			time.Sleep(120 * time.Millisecond)
			platform.PostCommandV()
			time.Sleep(180 * time.Millisecond)
		}
	}()
}

func (p *PasteService) CopyJoin(items []model.ClipItem, plain bool) {
	if len(items) == 0 {
		return
	}
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, PlainTextOf(it))
	}
	joined := strings.Join(parts, "\n\n")
	if plain {
		mygo.Clipboard.WriteText(joined)
	} else {
		d := transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte(joined)),
			transfer.Bytes(transfer.HTML, []byte(htmlAggregate(items))),
		))
		_ = mygo.Clipboard.Write(d)
	}
	p.monitor.Suppress(time.Second)
	if p.OnToast != nil {
		p.OnToast(i18n.L("toast.copied"))
	}
}

func (p *PasteService) writeToPasteboard(item model.ClipItem, plain bool) {
	if plain {
		mygo.Clipboard.WriteText(PlainTextOf(item))
		return
	}
	switch item.Type {
	case model.TypeText:
		if item.ContentRef != "" {
			data, err := os.ReadFile(item.ContentRef)
			if err == nil {
				switch strings.ToLower(filepath.Ext(item.ContentRef)) {
				case ".html":
					d := transfer.New(transfer.NewItem(
						transfer.Bytes(transfer.HTML, data),
						transfer.Bytes(transfer.Text, []byte(PlainTextOf(item))),
					))
					_ = mygo.Clipboard.Write(d)
					return
				case ".rtf":
					d := transfer.New(transfer.NewItem(
						transfer.Bytes(transfer.Format("application/rtf"), data),
						transfer.Bytes(transfer.Text, []byte(PlainTextOf(item))),
					))
					_ = mygo.Clipboard.Write(d)
					return
				default:
					mygo.Clipboard.WriteText(string(data))
					return
				}
			}
		}
		mygo.Clipboard.WriteText(PlainTextOf(item))
	case model.TypeLink:
		url := item.ContentRef
		if url == "" {
			url = item.Metadata["url"]
		}
		if url == "" {
			url = item.Text
		}
		d, err := transfer.URLData(url)
		if err == nil {
			_ = mygo.Clipboard.Write(d)
		} else {
			mygo.Clipboard.WriteText(url)
		}
	case model.TypeImage:
		if data, err := os.ReadFile(item.ContentRef); err == nil {
			_ = mygo.Clipboard.WriteImage(data)
		}
	case model.TypeFile:
		if item.ContentRef != "" {
			_ = mygo.Clipboard.WriteFiles(item.ContentRef)
		}
	case model.TypeColor:
		mygo.Clipboard.WriteText(PlainTextOf(item))
	}
}

func PlainTextOf(item model.ClipItem) string {
	switch item.Type {
	case model.TypeText:
		// 富文本条目保存的是 HTML 源文件，展示与纯文本复制应使用剪贴板原文。
		if item.Metadata["rich"] == "html" && item.Text != "" {
			return strings.TrimRight(item.Text, "\r\n")
		}
		if item.ContentRef != "" {
			if data, err := os.ReadFile(item.ContentRef); err == nil {
				return strings.TrimRight(string(data), "\r\n")
			}
		}
		return item.Text
	case model.TypeLink:
		if item.ContentRef != "" {
			return item.ContentRef
		}
		if u := item.Metadata["url"]; u != "" {
			return u
		}
		return item.Text
	case model.TypeImage:
		return item.Text
	case model.TypeFile:
		if item.Text != "" {
			return item.Text
		}
		return filepath.Base(item.ContentRef)
	case model.TypeColor:
		if c := item.Metadata["colorHex"]; c != "" {
			return c
		}
		return item.Text
	}
	return item.Text
}

func htmlAggregate(items []model.ClipItem) string {
	var parts []string
	for _, it := range items {
		switch it.Type {
		case model.TypeLink:
			u := PlainTextOf(it)
			parts = append(parts, "<a href=\""+escapeHTML(u)+"\">"+escapeHTML(u)+"</a>")
		case model.TypeImage:
			if data, err := os.ReadFile(it.ContentRef); err == nil {
				parts = append(parts, "<img src=\"data:image/png;base64,"+encodeBase64(data)+"\"/>")
			}
		default:
			parts = append(parts, strings.ReplaceAll(escapeHTML(PlainTextOf(it)), "\n", "<br>"))
		}
	}
	return "<html><body>" + strings.Join(parts, "<br><br>") + "</body></html>"
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;")
	return r.Replace(s)
}

func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
