//go:build (darwin || linux) && cgo

package main

// tray_cgo.go —— macOS/Linux 托盘（fyne.io/systray 走 Cocoa/GTK，需 CGO）。
// 与 Windows 版菜单一致：打开 Web UI / 退出。

import (
	"os"
	"runtime"

	"fyne.io/systray"
)

var trayURL string
var trayReady bool

// runWithTray 启动托盘并阻塞（服务器已在 main 的 goroutine 里跑）。
// linux 无 DISPLAY/WAYLAND（SSH 无 X 转发）挂不了 GTK 托盘：退常驻 headless。
func runWithTray(url string) {
	trayURL = url
	if runtime.GOOS == "linux" &&
		os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		runHeadless(url)
		return
	}
	systray.Run(onTrayReady, onTrayExit)
}

func onTrayReady() {
	trayReady = true
	systray.SetIcon(trayIconPNG) // mac/linux 用 PNG
	systray.SetTooltip("SamVideo · " + trayURL)

	mOpen := systray.AddMenuItem("打开 Web UI", "打开 SamVideo 网页界面")
	systray.AddSeparator()
	mExit := systray.AddMenuItem("退出", "退出 SamVideo")

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				_ = openBrowser(trayURL)
			case <-mExit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	_ = openBrowser(trayURL)
}

func onTrayExit() {
	if trayReady {
		os.Exit(0)
	}
	runHeadless(trayURL)
}
