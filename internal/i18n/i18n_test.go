// 文案测试：辅助功能权限引导路径与设置页文案。
package i18n

import (
	"strings"
	"testing"
)

func TestAccessibilityWording(t *testing.T) {
	for _, key := range []string{
		"toast.accessibility",
		"alert.accessibility.message",
	} {
		s := L(key)
		if !strings.Contains(s, "辅助功能") {
			t.Errorf("%s = %q, should mention 辅助功能", key, s)
		}
		if strings.Contains(s, "数据控制和数据访问") {
			t.Errorf("%s = %q, still mentions the old setting name", key, s)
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
