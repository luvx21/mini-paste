// 存储测试：验证去重、看板与历史隐藏逻辑。
package store

import (
	"testing"
	"time"

	"mini-clipboard-go/internal/config"
	"mini-clipboard-go/internal/model"
)

func TestStoreDedupAndBoards(t *testing.T) {
	dir := t.TempDir()
	settings := config.NewSettingsStore(dir)
	store := NewIndexStore(dir, settings)

	first := model.ClipItem{ID: NewUUID(), Type: model.TypeText, Text: "hello", Name: "text", SourceApp: "Safari", CopiedAt: time.Now()}
	store.Save(first)
	second := model.ClipItem{ID: NewUUID(), Type: model.TypeText, Text: "hello", Name: "text", SourceApp: "Safari", CopiedAt: time.Now()}
	store.Save(second)
	list := store.Query("", model.SearchFilters{}, 100, 0)
	if len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("dedup should keep the newest item: %+v", list)
	}

	board := store.CreatePinboard("工作", nil)
	store.Pin(second.ID, board)
	if got := len(store.ListItems(board)); got != 1 {
		t.Fatalf("item not pinned to board")
	}
	store.DeleteFromCurrentBoard(second.ID, store.DefaultBoardID)
	if got := len(store.Query("", model.SearchFilters{}, 100, 0)); got != 0 {
		t.Fatalf("pinned item should be hidden from history, got %d", got)
	}
	if got := len(store.ListItems(board)); got != 1 {
		t.Fatalf("board item should not be deleted from other boards")
	}
	store.DeleteFromCurrentBoard(second.ID, board)
	if got := len(store.ListItems(board)); got != 0 {
		t.Fatalf("item still in board")
	}
	store.Unpin(second.ID, board)
	if got := len(store.Query("", model.SearchFilters{}, 100, 0)); got != 0 {
		t.Fatalf("removed-from-history item should stay hidden after unpin, got %d", got)
	}
}
