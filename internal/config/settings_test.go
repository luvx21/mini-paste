// 设置测试：验证默认快捷键与旧配置迁移。
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShortcutDefaultsAndMigration(t *testing.T) {
	dir := t.TempDir()
	store := NewSettingsStore(dir)

	got := store.Load()
	if got.ShowPanelShortcut != "shift+cmd+c" || got.StackShortcut != "shift+cmd+x" {
		t.Fatalf("unexpected defaults: panel=%q stack=%q", got.ShowPanelShortcut, got.StackShortcut)
	}

	// 旧版本保存的默认快捷键应迁移到新默认值，自定义值保留。
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"showPanelShortcut":"shift+cmd+p","stackShortcut":"shift+cmd+c"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.ShowPanelShortcut != "shift+cmd+c" || got.StackShortcut != "shift+cmd+x" {
		t.Fatalf("legacy defaults not migrated: panel=%q stack=%q", got.ShowPanelShortcut, got.StackShortcut)
	}

	if err := os.WriteFile(path, []byte(`{"showPanelShortcut":"alt+cmd+k","stackShortcut":"shift+cmd+y"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.ShowPanelShortcut != "alt+cmd+k" || got.StackShortcut != "shift+cmd+y" {
		t.Fatalf("custom shortcuts overwritten: panel=%q stack=%q", got.ShowPanelShortcut, got.StackShortcut)
	}

	// 两个快捷键冲突时禁用粘贴栈快捷键，避免重复注册。
	if err := os.WriteFile(path, []byte(`{"showPanelShortcut":"alt+cmd+k","stackShortcut":"alt+cmd+k"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.ShowPanelShortcut != "alt+cmd+k" || got.StackShortcut != "" {
		t.Fatalf("conflict not resolved: panel=%q stack=%q", got.ShowPanelShortcut, got.StackShortcut)
	}
}
