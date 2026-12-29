// 粘贴内容测试：验证富文本条目按纯文本展示。
package paste

import (
	"os"
	"path/filepath"
	"testing"

	"mini-clipboard-go/internal/model"
)

func TestPlainTextOfRichHTML(t *testing.T) {
	dir := t.TempDir()
	ref := filepath.Join(dir, "code.html")
	if err := os.WriteFile(ref, []byte(`<div><span style="color:#f00">fmt.Println("hi")</span></div>`), 0o600); err != nil {
		t.Fatal(err)
	}
	item := model.ClipItem{
		Type:       model.TypeText,
		ContentRef: ref,
		Text:       `fmt.Println("hi")`,
		Metadata:   map[string]string{"rich": "html"},
	}
	if got := PlainTextOf(item); got != `fmt.Println("hi")` {
		t.Fatalf("rich html plain text = %q", got)
	}
}
