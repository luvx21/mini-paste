//go:build darwin

// macOS 系统桥接：读取前台应用信息，并用 CoreGraphics 发送 Cmd+V。
package platform

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	objcOnce         sync.Once
	objcGetClass     func(string) uintptr
	selGetUID        func(string) uintptr
	msgSend0         func(uintptr, uintptr) uintptr
	msgSendUTF8      func(uintptr, uintptr) *byte
	msgSendOSVersion func(uintptr, uintptr) osVersion

	cgOnce                     sync.Once
	cgEventSourceCreate        func(int32) uintptr
	cgEventCreateKeyboardEvent func(uintptr, uint16, bool) uintptr
	cgEventSetFlags            func(uintptr, uint64)
	cgEventPost                func(uint32, uintptr)
	cfRelease                  func(uintptr)
)

type osVersion struct{ Major, Minor, Patch int }

func initObjC() {
	objcOnce.Do(func() {
		if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_LAZY); err != nil {
			return
		}
		h, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&objcGetClass, h, "objc_getClass")
		purego.RegisterLibFunc(&selGetUID, h, "sel_getUid")
		purego.RegisterLibFunc(&msgSend0, h, "objc_msgSend")
		purego.RegisterLibFunc(&msgSendUTF8, h, "objc_msgSend")
		purego.RegisterLibFunc(&msgSendOSVersion, h, "objc_msgSend")
	})
}

func initCG() {
	cgOnce.Do(func() {
		h, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cgEventSourceCreate, h, "CGEventSourceCreate")
		purego.RegisterLibFunc(&cgEventCreateKeyboardEvent, h, "CGEventCreateKeyboardEvent")
		purego.RegisterLibFunc(&cgEventSetFlags, h, "CGEventSetFlags")
		purego.RegisterLibFunc(&cgEventPost, h, "CGEventPost")
		purego.RegisterLibFunc(&cfRelease, h, "CFRelease")
	})
}

func nsStringToGo(ptr uintptr) string {
	if ptr == 0 || msgSendUTF8 == nil {
		return ""
	}
	cstr := msgSendUTF8(ptr, selGetUID("UTF8String"))
	if cstr == nil {
		return ""
	}
	p := unsafe.Pointer(cstr)
	n := 0
	for *(*byte)(p) != 0 {
		n++
		p = unsafe.Add(p, 1)
	}
	return unsafe.String(cstr, n)
}

// FrontmostAppInfo 返回当前前台应用的名称与 bundleID，用于来源标记和隐私过滤。
func FrontmostAppInfo() (name, bundleID string) {
	initObjC()
	if objcGetClass == nil || msgSend0 == nil {
		return "Unknown", ""
	}
	wsClass := objcGetClass("NSWorkspace")
	if wsClass == 0 {
		return "Unknown", ""
	}
	ws := msgSend0(wsClass, selGetUID("sharedWorkspace"))
	if ws == 0 {
		return "Unknown", ""
	}
	app := msgSend0(ws, selGetUID("frontmostApplication"))
	if app == 0 {
		return "Unknown", ""
	}
	name = nsStringToGo(msgSend0(app, selGetUID("localizedName")))
	bundleID = nsStringToGo(msgSend0(app, selGetUID("bundleIdentifier")))
	if name == "" {
		name = "Unknown"
	}
	return name, bundleID
}

// MacOSVersion 返回当前 macOS 的主版本号与次版本号；读取失败时返回 0, 0。
func MacOSVersion() (int, int) {
	initObjC()
	if objcGetClass == nil || msgSend0 == nil || msgSendOSVersion == nil {
		return 0, 0
	}
	cls := objcGetClass("NSProcessInfo")
	if cls == 0 {
		return 0, 0
	}
	info := msgSend0(cls, selGetUID("processInfo"))
	if info == 0 {
		return 0, 0
	}
	v := msgSendOSVersion(info, selGetUID("operatingSystemVersion"))
	return v.Major, v.Minor
}

// PostCommandV 向系统 HID 事件tap 发送一次 Cmd+V。
func PostCommandV() bool {
	initCG()
	if cgEventSourceCreate == nil || cgEventCreateKeyboardEvent == nil || cgEventSetFlags == nil || cgEventPost == nil {
		return false
	}
	source := cgEventSourceCreate(1) // kCGEventSourceStateHIDSystemState
	if source == 0 {
		return false
	}
	defer cfRelease(source)
	const keyV uint16 = 0x09
	const maskCommand uint64 = 1 << 20 // kCGEventFlagMaskCommand / NX_COMMANDMASK
	for _, down := range []bool{true, false} {
		ev := cgEventCreateKeyboardEvent(source, keyV, down)
		if ev == 0 {
			return false
		}
		cgEventSetFlags(ev, maskCommand)
		cgEventPost(0, ev) // kCGHIDEventTap
		cfRelease(ev)
	}
	return true
}
