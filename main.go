// 应用入口：嵌入托盘图标并启动 Mini Paste。
package main

import (
	_ "embed"
	"log"
	"os"
	"runtime/debug"

	"mini-paste/internal/app"
)

// 默认软内存上限，控制 Go 堆与 GC 节奏；可用 GOMEMLIMIT 环境变量覆盖。
const defaultMemoryLimit = 96 << 20

//go:embed resources/tray.png
var trayIcon []byte

//go:embed resources/icon.png
var appIcon []byte

func main() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(defaultMemoryLimit)
	}
	if err := app.Run(trayIcon, appIcon); err != nil {
		log.Fatal(err)
	}
}
