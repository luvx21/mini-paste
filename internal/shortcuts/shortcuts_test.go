// 快捷键测试：验证存储格式与 MyGo 快捷键互转。
package shortcuts

import "testing"

func TestShortcutsRoundTrip(t *testing.T) {
	ks := ParseStoredShortcut("shift+cmd+p")
	if got := ShortcutToStored(ks); got != "shift+cmd+p" {
		t.Fatalf("round trip = %q", got)
	}
	if ks.Accelerator() == "" {
		t.Fatal("empty accelerator")
	}
	for _, s := range []string{"cmd+1", "shift+cmd+c", "shift+cmd+v", "shift+return", "shift+cmd+9"} {
		got := ShortcutToStored(ParseStoredShortcut(s))
		if got != s {
			t.Errorf("shortcut %q -> %q", s, got)
		}
		if again := ShortcutToStored(ParseStoredShortcut(got)); again != got {
			t.Errorf("shortcut %q not stable: %q", got, again)
		}
	}
}
