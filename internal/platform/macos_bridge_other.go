//go:build !darwin

// 非 macOS 平台的系统桥接占位，保证工程可交叉编译。
package platform

func FrontmostAppInfo() (name, bundleID string) { return "Unknown", "" }
func MacOSVersion() (int, int)                  { return 0, 0 }
func PostCommandV() bool                        { return false }
