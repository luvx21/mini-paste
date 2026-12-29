// 文案测试：权限引导路径随系统版本变化，设置页文案完整。
package i18n

import (
	"strings"
	"testing"

	"mini-paste/internal/platform"
)

func TestAccessibilityWording(t *testing.T) {
	_, path := accessibilitySettingFor(platform.MacOSVersion())
	for _, key := range []string{
		"toast.accessibility",
		"alert.accessibility.message",
	} {
		s := AccessibilityL(key)
		if !strings.Contains(s, path) {
			t.Errorf("%s = %q, should mention %q", key, s, path)
		}
		if strings.Contains(s, "%s") {
			t.Errorf("%s = %q, placeholder not filled", key, s)
		}
	}
	for _, key := range []string{
		"settings.accessibility",
		"settings.permission.granted",
		"settings.permission.denied",
		"settings.permission.enable",
	} {
		if L(key) == key {
			t.Errorf("missing i18n string for %q", key)
		}
	}
}

func TestAccessibilitySettingByVersion(t *testing.T) {
	cases := []struct {
		major, minor int
		label, path  string
	}{
		{26, 6, "辅助功能权限", "隐私与安全性 → 辅助功能"},
		{27, 0, "设备控制和数据访问权限", "隐私与安全性 → 设备控制和数据访问"},
		{27, 2, "设备控制和数据访问权限", "隐私与安全性 → 设备控制和数据访问"},
		{27, 3, "系统与 App 保护覆盖", "系统与 App 保护覆盖"},
		{28, 0, "系统与 App 保护覆盖", "系统与 App 保护覆盖"},
	}
	for _, c := range cases {
		label, path := accessibilitySettingFor(c.major, c.minor)
		if label != c.label || path != c.path {
			t.Errorf("macOS %d.%d = (%q, %q), want (%q, %q)",
				c.major, c.minor, label, path, c.label, c.path)
		}
	}
}
