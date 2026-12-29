// 存储测试：验证去重、看板与历史隐藏逻辑。
package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"mini-paste/internal/config"
	"mini-paste/internal/model"
)

func TestNewUUID(t *testing.T) {
	id := NewUUID()
	u, err := uuid.Parse(id)
	if err != nil {
		t.Fatalf("invalid uuid %q: %v", id, err)
	}
	if u.String() != id {
		t.Fatalf("uuid round-trip mismatch: %q != %q", u.String(), id)
	}
	if id == NewUUID() {
		t.Fatal("uuid should be unique")
	}
}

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

func TestStoreCompactsLongText(t *testing.T) {
	dir := t.TempDir()
	settings := config.NewSettingsStore(dir)
	st := NewIndexStore(dir, settings)
	full := strings.Repeat("长文本", 800) // 2400 字，超过索引预览上限
	item := model.ClipItem{ID: NewUUID(), Type: model.TypeText, Text: full, Name: "text", SourceApp: "Editor", CopiedAt: time.Now()}
	st.Save(item)
	got, ok := st.Item(item.ID)
	if !ok {
		t.Fatal("item missing")
	}
	if n := len([]rune(got.Text)); n > maxIndexTextRunes {
		t.Fatalf("index text not compacted: %d runes", n)
	}
	if got.ContentRef == "" {
		t.Fatal("full text content file missing")
	}
	data, err := os.ReadFile(got.ContentRef)
	if err != nil || string(data) != full {
		t.Fatalf("content file should keep full text: err=%v len=%d", err, len(data))
	}
	// 截断后仍按全文去重。
	dup := model.ClipItem{ID: NewUUID(), Type: model.TypeText, Text: full, Name: "text", SourceApp: "Editor", CopiedAt: time.Now()}
	st.Save(dup)
	if list := st.Query("", model.SearchFilters{}, 10, 0); len(list) != 1 || list[0].ID != dup.ID {
		t.Fatalf("dedup should compare full text: %d items", len(list))
	}
	if found := st.Query(strings.Repeat("长文本", 300), model.SearchFilters{}, 10, 0); len(found) != 1 {
		t.Fatalf("search should match full text, got %d", len(found))
	}
}

func TestStoreCompactsRichPlainText(t *testing.T) {
	dir := t.TempDir()
	settings := config.NewSettingsStore(dir)
	st := NewIndexStore(dir, settings)
	htmlPath := filepath.Join(dir, "rich.html")
	if err := os.WriteFile(htmlPath, []byte("<pre><code>fmt.Println()</code></pre>"), 0o644); err != nil {
		t.Fatal(err)
	}
	full := strings.Repeat("代码行\n", 500)
	item := model.ClipItem{
		ID: NewUUID(), Type: model.TypeText, Text: full, Name: "text", ContentRef: htmlPath,
		Metadata: map[string]string{"rich": "html"}, CopiedAt: time.Now(),
	}
	st.Save(item)
	got, _ := st.Item(item.ID)
	if n := len([]rune(got.Text)); n > maxIndexTextRunes {
		t.Fatalf("rich plain text not compacted: %d runes", n)
	}
	ref := got.Metadata["plainRef"]
	if ref == "" {
		t.Fatal("plainRef missing")
	}
	data, err := os.ReadFile(ref)
	if err != nil || string(data) != full {
		t.Fatalf("plain file should keep full text: err=%v", err)
	}
}
