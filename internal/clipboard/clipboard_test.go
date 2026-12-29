// 剪贴板解析测试：验证颜色与链接识别。
package clipboard

import "testing"

func TestDetectTextKinds(t *testing.T) {
	if got := detectHexColor("#8C7CF0"); got != "#8C7CF0" {
		t.Errorf("hex = %q", got)
	}
	if got := detectHexColor("12345678"); got != "#345678" {
		t.Errorf("argb hex = %q", got)
	}
	if _, ok := parseWebURL("https://example.com/a"); !ok {
		t.Error("url not detected")
	}
	if _, ok := parseWebURL("hello world"); ok {
		t.Error("plain text detected as url")
	}
}
