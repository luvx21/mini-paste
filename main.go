// 应用入口：嵌入托盘图标并启动 Mini Clipboard Go。
package main

import (
	_ "embed"
	"log"

	"mini-clipboard-go/internal/app"
)

//go:embed resources/tray.png
var trayIcon []byte

func main() {
	if err := app.Run(trayIcon); err != nil {
		log.Fatal(err)
	}
}
