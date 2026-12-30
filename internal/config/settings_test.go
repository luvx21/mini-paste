// 设置测试：验证默认设置与快捷键迁移。
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultActionAndPanelPosition(t *testing.T) {
	dir := t.TempDir()
	store := NewSettingsStore(dir)

	got := store.Load()
	if got.DefaultAction != "paste" || got.PanelPositionVertical != 100 || got.PanelVerticalHeightPercent != 100 {
		t.Fatalf("unexpected defaults: action=%q vertical=%v height=%v",
			got.DefaultAction, got.PanelPositionVertical, got.PanelVerticalHeightPercent)
	}

	// 越界的垂直位置应回退到默认值。
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"panelPositionVertical":200}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.PanelPositionVertical != 100 {
		t.Fatalf("out-of-range vertical offset should fall back to 100, got %v", got.PanelPositionVertical)
	}
}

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

func TestPanelSizeRanges(t *testing.T) {
	dir := t.TempDir()
	store := NewSettingsStore(dir)
	got := store.Load()
	if got.PanelHorizontalWidthPercent != 100 || got.PanelHorizontalHeightPercent != 40 ||
		got.PanelVerticalWidthPercent != 40 || got.PanelVerticalHeightPercent != 100 ||
		got.PanelGridWidthPercent != 70 || got.PanelGridHeightPercent != 70 ||
		got.PanelCornerRadius != 16 || got.PanelPositionVertical != 100 {
		t.Fatalf("unexpected panel defaults: %+v", got)
	}

	// 范围内的连续值应原样保留，新增字段缺省回退默认值。
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte(`{"panelHorizontalWidthPercent":85,"panelGridHeightPercent":57,"panelCornerRadius":24,"panelPositionVertical":-50}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.PanelHorizontalWidthPercent != 85 || got.PanelGridHeightPercent != 57 ||
		got.PanelHorizontalHeightPercent != 40 || got.PanelVerticalWidthPercent != 40 ||
		got.PanelCornerRadius != 24 || got.PanelPositionVertical != -50 {
		t.Fatalf("valid panel values not kept: %+v", got)
	}

	// 越界值回退到默认值。
	if err := os.WriteFile(path, []byte(`{"panelHorizontalWidthPercent":20,"panelGridHeightPercent":15,"panelCornerRadius":60,"panelPositionVertical":200}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = store.Load()
	if got.PanelHorizontalWidthPercent != 20 || got.PanelGridHeightPercent != 70 ||
		got.PanelCornerRadius != 16 || got.PanelPositionVertical != 100 {
		t.Fatalf("out-of-range panel values not reset: %+v", got)
	}
}
