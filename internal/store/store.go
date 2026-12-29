// 本地索引存储：维护历史、看板与关联关系，负责去重、落盘和自动清理。
package store

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"

	"mini-paste/internal/config"
	"mini-paste/internal/model"
)

const (
	defaultBoardName = "剪贴板"
	FavoritesBoard   = "收藏"
	// 索引里只保留文本预览，全文落盘按需读取，避免历史全文常驻内存。
	maxIndexTextRunes = 1200
	maxIndexTextLen   = 200_000
	maxContentCache   = 4 << 20
	maxCompareText    = 4 << 20
)

type IndexStore struct {
	mu                sync.Mutex
	dir               string
	contentDir        string
	indexPath         string
	settings          *config.SettingsStore
	items             []model.ClipItem
	pinboards         []model.Pinboard
	boardItems        map[string]map[string]bool
	hiddenFromHistory map[string]bool
	contentCache      map[string]string
	contentCacheBytes int
	DefaultBoardID    string
}

func NewUUID() string {
	return uuid.New().String()
}

func NewIndexStore(dir string, settings *config.SettingsStore) *IndexStore {
	contentDir := filepath.Join(dir, "Store")
	_ = os.MkdirAll(contentDir, 0o755)
	s := &IndexStore{
		dir:               dir,
		contentDir:        contentDir,
		indexPath:         filepath.Join(dir, "index.json"),
		settings:          settings,
		items:             []model.ClipItem{},
		pinboards:         []model.Pinboard{},
		boardItems:        map[string]map[string]bool{},
		hiddenFromHistory: map[string]bool{},
		contentCache:      map[string]string{},
	}
	s.loadSnapshot()
	cfg := settings.Load()
	s.cleanupExpired(cfg.HistoryRetentionDays)
	s.cleanupExceeded(cfg.HistoryMaxItems)
	return s
}

func (s *IndexStore) loadSnapshot() {
	data, err := os.ReadFile(s.indexPath)
	if err == nil {
		var snap model.Snapshot
		if json.Unmarshal(data, &snap, jsontext.AllowInvalidUTF8(true)) == nil {
			s.items = snap.Items
			s.pinboards = snap.Pinboards
			for bid, ids := range snap.BoardItems {
				set := map[string]bool{}
				for _, id := range ids {
					set[id] = true
				}
				s.boardItems[bid] = set
			}
			for _, id := range snap.HiddenFromHistory {
				s.hiddenFromHistory[id] = true
			}
			for i := range s.items {
				s.items[i] = s.compactText(s.items[i])
			}
			var def *model.Pinboard
			for i := range s.pinboards {
				if s.pinboards[i].Name == defaultBoardName {
					def = &s.pinboards[i]
					break
				}
			}
			if def != nil {
				s.DefaultBoardID = def.ID
			}
		}
	}
	if s.DefaultBoardID == "" {
		def := model.Pinboard{ID: NewUUID(), Name: defaultBoardName, Order: 0}
		s.pinboards = append([]model.Pinboard{def}, s.pinboards...)
		s.DefaultBoardID = def.ID
	}
	if !s.hasBoardNamed(FavoritesBoard) {
		s.pinboards = append(s.pinboards, model.Pinboard{ID: NewUUID(), Name: FavoritesBoard, Order: len(s.pinboards)})
	}
	s.persist()
}

func (s *IndexStore) hasBoardNamed(name string) bool {
	return slices.ContainsFunc(s.pinboards, func(b model.Pinboard) bool { return b.Name == name })
}

func (s *IndexStore) persist() {
	snap := model.Snapshot{
		Items:             s.items,
		Pinboards:         s.pinboards,
		BoardItems:        map[string][]string{},
		HiddenFromHistory: []string{},
	}
	for bid, set := range s.boardItems {
		snap.BoardItems[bid] = slices.Sorted(maps.Keys(set))
	}
	snap.HiddenFromHistory = slices.Sorted(maps.Keys(s.hiddenFromHistory))
	data, err := json.Marshal(snap, jsontext.WithIndent("  "), jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return
	}
	tmp := s.indexPath + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		_ = os.Rename(tmp, s.indexPath)
	}
}

// Save 收录一条剪贴内容，重复内容替换旧条目并置顶。
func (s *IndexStore) Save(item model.ClipItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if item.ID == "" {
		item.ID = NewUUID()
	}
	item = s.ensurePermanentContent(item)
	item = s.compactText(item)
	if item.CopiedAt.IsZero() {
		item.CopiedAt = time.Now()
	}
	if item.Name == "" {
		item.Name = string(item.Type)
	}
	kept := make([]model.ClipItem, 0, len(s.items)+1)
	for _, old := range s.items {
		if old.ID != item.ID && !s.isDuplicate(old, item) {
			kept = append(kept, old)
		}
	}
	s.items = append([]model.ClipItem{item}, kept...)
	s.dropCached(item.ID)
	s.persist()
	cfg := s.settings.Load()
	s.cleanupExpired(cfg.HistoryRetentionDays)
	s.cleanupExceeded(cfg.HistoryMaxItems)
	_ = s.aggregatedTextLocked(item)
}

func (s *IndexStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = slices.DeleteFunc(s.items, func(it model.ClipItem) bool { return it.ID == id })
	for bid := range s.boardItems {
		delete(s.boardItems[bid], id)
	}
	delete(s.hiddenFromHistory, id)
	s.dropCached(id)
	s.persist()
}

// DeleteFromCurrentBoard 只从当前分组移除，不连带删除其他分组里的同一条目。
func (s *IndexStore) DeleteFromCurrentBoard(id, boardID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if boardID != "" && boardID != s.DefaultBoardID {
		if set := s.boardItems[boardID]; set != nil {
			delete(set, id)
		}
	} else {
		pinned := false
		for _, set := range s.boardItems {
			if set[id] {
				pinned = true
				break
			}
		}
		if pinned {
			s.hiddenFromHistory[id] = true
		} else {
			s.items = slices.DeleteFunc(s.items, func(it model.ClipItem) bool { return it.ID == id })
			s.dropCached(id)
		}
	}
	s.persist()
}

func (s *IndexStore) Item(id string) (model.ClipItem, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, it := range s.items {
		if it.ID == id {
			return it, true
		}
	}
	return model.ClipItem{}, false
}

func (s *IndexStore) Query(query string, filters model.SearchFilters, limit, offset int) []model.ClipItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []model.ClipItem
	for _, it := range s.items {
		if s.hiddenFromHistory[it.ID] {
			continue
		}
		if len(filters.Types) > 0 && !slices.Contains(filters.Types, it.Type) {
			continue
		}
		if len(filters.SourceApps) > 0 && !slices.Contains(filters.SourceApps, it.SourceApp) {
			continue
		}
		if query != "" {
			agg := s.aggregatedTextLocked(it)
			if !strings.Contains(strings.ToLower(agg), strings.ToLower(query)) {
				continue
			}
		}
		out = append(out, it)
	}
	if offset >= len(out) {
		return []model.ClipItem{}
	}
	out = out[offset:]
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *IndexStore) ListItems(boardID string) []model.ClipItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	if boardID == "" || boardID == s.DefaultBoardID {
		return append([]model.ClipItem{}, s.items...)
	}
	var out []model.ClipItem
	for _, it := range s.items {
		if s.boardItems[boardID][it.ID] {
			out = append(out, it)
		}
	}
	return out
}

func (s *IndexStore) Pin(id, boardID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.boardItems[boardID] == nil {
		s.boardItems[boardID] = map[string]bool{}
	}
	s.boardItems[boardID][id] = true
	s.persist()
}

func (s *IndexStore) IsPinned(id, boardID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.boardItems[boardID][id]
}

func (s *IndexStore) Unpin(id, boardID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if set := s.boardItems[boardID]; set != nil {
		delete(set, id)
	}
	s.persist()
}

func (s *IndexStore) ListPinboards() []model.Pinboard {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]model.Pinboard{}, s.pinboards...)
	slices.SortFunc(out, func(a, b model.Pinboard) int { return cmp.Compare(a.Order, b.Order) })
	return out
}

func (s *IndexStore) BoardByID(id string) (model.Pinboard, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.pinboards {
		if b.ID == id {
			return b, true
		}
	}
	return model.Pinboard{}, false
}

func (s *IndexStore) CreatePinboard(name string, color *string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := model.Pinboard{ID: NewUUID(), Name: name, Color: color, Order: len(s.pinboards)}
	s.pinboards = append(s.pinboards, b)
	s.persist()
	return b.ID
}

func (s *IndexStore) UpdatePinboardName(id, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == s.DefaultBoardID {
		return
	}
	for i := range s.pinboards {
		if s.pinboards[i].ID == id {
			s.pinboards[i].Name = name
			s.persist()
			return
		}
	}
}

func (s *IndexStore) UpdatePinboardColor(id string, color *string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == s.DefaultBoardID {
		return
	}
	for i := range s.pinboards {
		if s.pinboards[i].ID == id {
			s.pinboards[i].Color = color
			s.persist()
			return
		}
	}
}

func (s *IndexStore) DeletePinboard(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == s.DefaultBoardID {
		return
	}
	kept := s.pinboards[:0]
	for _, b := range s.pinboards {
		if b.ID != id {
			kept = append(kept, b)
		}
	}
	s.pinboards = kept
	delete(s.boardItems, id)
	s.persist()
}

func (s *IndexStore) MoveToFront(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, it := range s.items {
		if it.ID == id {
			s.items = append([]model.ClipItem{it}, append(s.items[:i], s.items[i+1:]...)...)
			s.persist()
			return
		}
	}
}

func (s *IndexStore) Rename(id, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Name = name
			s.persist()
			return
		}
	}
}

// UpdateText 用于预览浮层里的轻编辑。
func (s *IndexStore) UpdateText(id, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Text = text
			s.items[i].ContentRef = ""
			if s.items[i].Metadata != nil {
				delete(s.items[i].Metadata, "plainRef")
			}
			s.items[i] = s.compactText(s.items[i])
			s.dropCached(id)
			s.persist()
			return
		}
	}
}

func (s *IndexStore) isDuplicate(a, b model.ClipItem) bool {
	if a.Type != b.Type {
		return false
	}
	switch a.Type {
	case model.TypeText:
		ta := strings.TrimSpace(s.fullTextOf(a))
		tb := strings.TrimSpace(s.fullTextOf(b))
		return ta != "" && ta == tb
	case model.TypeLink:
		ua := a.Metadata["url"]
		if ua == "" {
			ua = a.ContentRef
		}
		if ua == "" {
			ua = strings.TrimSpace(a.Text)
		}
		ub := b.Metadata["url"]
		if ub == "" {
			ub = b.ContentRef
		}
		if ub == "" {
			ub = strings.TrimSpace(b.Text)
		}
		return ua != "" && ua == ub
	case model.TypeFile, model.TypeImage:
		return a.ContentRef != "" && a.ContentRef == b.ContentRef
	case model.TypeColor:
		return false
	}
	return false
}

func (s *IndexStore) ensurePermanentContent(item model.ClipItem) model.ClipItem {
	if item.ContentRef == "" {
		return item
	}
	tmpDir := os.TempDir()
	if !strings.HasPrefix(item.ContentRef, tmpDir) {
		return item
	}
	ext := filepath.Ext(item.ContentRef)
	if ext == "" {
		switch item.Type {
		case model.TypeImage:
			ext = ".png"
		case model.TypeText:
			ext = ".rtf"
		default:
			ext = ".dat"
		}
	}
	data, err := os.ReadFile(item.ContentRef)
	if err != nil {
		return item
	}
	dst := filepath.Join(s.contentDir, item.ID+ext)
	if os.WriteFile(dst, data, 0o644) != nil {
		return item
	}
	item.ContentRef = dst
	return item
}

func (s *IndexStore) aggregatedTextLocked(item model.ClipItem) string {
	if cached, ok := s.contentCache[item.ID]; ok {
		return cached
	}
	var parts []string
	if item.Text != "" {
		parts = append(parts, item.Text)
	}
	if u := item.Metadata["url"]; u != "" {
		parts = append(parts, u)
	}
	if item.Type == model.TypeText {
		ref := item.Metadata["plainRef"]
		if ref == "" {
			ref = item.ContentRef
		}
		if ref != "" {
			if text := readTextLimited(ref, maxIndexTextLen); text != "" {
				parts = append(parts, text)
			}
		}
	}
	joined := strings.Join(parts, " ")
	if len(joined) > maxIndexTextLen {
		joined = joined[:maxIndexTextLen]
	}
	if s.contentCacheBytes+len(joined) > maxContentCache {
		clear(s.contentCache)
		s.contentCacheBytes = 0
	}
	s.contentCache[item.ID] = joined
	s.contentCacheBytes += len(joined)
	return joined
}

func (s *IndexStore) dropCached(id string) {
	if old, ok := s.contentCache[id]; ok {
		s.contentCacheBytes -= len(old)
		if s.contentCacheBytes < 0 {
			s.contentCacheBytes = 0
		}
		delete(s.contentCache, id)
	}
}

// ClearCaches 释放按需文本缓存，面板隐藏时调用以降低常驻内存。
func (s *IndexStore) ClearCaches() {
	s.mu.Lock()
	defer s.mu.Unlock()
	clear(s.contentCache)
	s.contentCacheBytes = 0
}

// compactText 把超长文本移出索引：全文写入内容文件，索引仅保留预览。
func (s *IndexStore) compactText(item model.ClipItem) model.ClipItem {
	if item.Type != model.TypeText {
		return item
	}
	preview, truncated := truncateRunes(item.Text, maxIndexTextRunes)
	if !truncated {
		return item
	}
	if item.ID == "" {
		item.ID = NewUUID()
	}
	if item.Metadata == nil {
		item.Metadata = map[string]string{}
	}
	if item.Metadata["plainRef"] != "" {
		item.Text = preview
		return item
	}
	if item.ContentRef == "" {
		dst := filepath.Join(s.contentDir, item.ID+".txt")
		if err := os.WriteFile(dst, []byte(item.Text), 0o644); err != nil {
			return item
		}
		item.ContentRef = dst
	} else {
		dst := filepath.Join(s.contentDir, item.ID+".plain.txt")
		if err := os.WriteFile(dst, []byte(item.Text), 0o644); err != nil {
			return item
		}
		item.Metadata["plainRef"] = dst
	}
	item.Text = preview
	return item
}

func (s *IndexStore) fullTextOf(item model.ClipItem) string {
	if ref := item.Metadata["plainRef"]; ref != "" {
		if text := readTextLimited(ref, maxCompareText); text != "" {
			return text
		}
	}
	if item.ContentRef != "" && item.Metadata["rich"] != "html" {
		if text := readTextLimited(item.ContentRef, maxCompareText); text != "" {
			return text
		}
	}
	return item.Text
}

func readTextLimited(path string, limit int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)))
	if err != nil {
		return ""
	}
	return string(data)
}

func truncateRunes(text string, limit int) (string, bool) {
	runes := []rune(text)
	if len(runes) <= limit {
		return text, false
	}
	return string(runes[:limit]), true
}

func (s *IndexStore) pinnedIDs() map[string]bool {
	out := map[string]bool{}
	for _, set := range s.boardItems {
		for id := range set {
			out[id] = true
		}
	}
	return out
}

func (s *IndexStore) cleanupExpired(days int) {
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	pinned := s.pinnedIDs()
	before := len(s.items)
	kept := s.items[:0]
	for _, it := range s.items {
		if pinned[it.ID] || !it.CopiedAt.Before(cutoff) {
			kept = append(kept, it)
		}
	}
	s.items = kept
	if len(s.items) != before {
		s.persist()
	}
}

func (s *IndexStore) cleanupExceeded(limit int) {
	pinned := s.pinnedIDs()
	var nonPinned []model.ClipItem
	for _, it := range s.items {
		if !pinned[it.ID] {
			nonPinned = append(nonPinned, it)
		}
	}
	if limit == 0 {
		remove := map[string]bool{}
		for _, it := range nonPinned {
			remove[it.ID] = true
		}
		kept := s.items[:0]
		for _, it := range s.items {
			if !remove[it.ID] {
				kept = append(kept, it)
			}
		}
		s.items = kept
		s.persist()
		return
	}
	excess := len(nonPinned) - limit
	if excess <= 0 {
		return
	}
	slices.SortFunc(nonPinned, func(a, b model.ClipItem) int { return a.CopiedAt.Compare(b.CopiedAt) })
	remove := map[string]bool{}
	for _, it := range nonPinned[:excess] {
		remove[it.ID] = true
	}
	kept := s.items[:0]
	for _, it := range s.items {
		if !remove[it.ID] {
			kept = append(kept, it)
		}
	}
	s.items = kept
	s.persist()
}
