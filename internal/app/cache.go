// 面板缓存：缩略图与富文本解析结果使用有上限的 LRU，面板隐藏时整体释放。
package app

import (
	"container/list"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"

	"mini-paste/internal/richtext"
)

type lruCache[K comparable, V any] struct {
	mu    sync.Mutex
	limit int
	ll    *list.List
	items map[K]*list.Element
}

type lruEntry[K comparable, V any] struct {
	key K
	val V
}

func newLRU[K comparable, V any](limit int) *lruCache[K, V] {
	return &lruCache[K, V]{limit: limit, ll: list.New(), items: map[K]*list.Element{}}
}

func (c *lruCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.ll.MoveToFront(el)
		return el.Value.(*lruEntry[K, V]).val, true
	}
	var zero V
	return zero, false
}

func (c *lruCache[K, V]) Add(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		el.Value.(*lruEntry[K, V]).val = val
		c.ll.MoveToFront(el)
		return
	}
	el := c.ll.PushFront(&lruEntry[K, V]{key: key, val: val})
	c.items[key] = el
	for c.ll.Len() > c.limit {
		old := c.ll.Back()
		if old == nil {
			break
		}
		c.ll.Remove(old)
		delete(c.items, old.Value.(*lruEntry[K, V]).key)
	}
}

func (c *lruCache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll.Init()
	clear(c.items)
}

const (
	thumbCacheLimit = 32
	spansCacheLimit = 24
)

var thumbCache = newLRU[string, *ui.Bitmap](thumbCacheLimit)
var spansCache = newLRU[string, []ui.Span](spansCacheLimit)

func thumbnail(path string) *ui.Bitmap {
	if b, ok := thumbCache.Get(path); ok {
		return b
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	b, err := ui.DecodeBitmapScaled(data, 256)
	if err != nil {
		return nil
	}
	thumbCache.Add(path, b)
	return b
}

// richSpans 解析并缓存富文本 HTML，避免每次刷新重复解析同一张卡片。
func richSpans(path string) []ui.Span {
	if spans, ok := spansCache.Get(path); ok {
		return spans
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	spans := richtext.Spans(string(data))
	if len(spans) == 0 {
		return nil
	}
	spansCache.Add(path, spans)
	return spans
}
