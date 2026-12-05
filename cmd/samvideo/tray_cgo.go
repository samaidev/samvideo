//go:build (darwin || linux) && cgo

package main

// tray_cgo.go —— macOS/Linux 托盘（fyne.io/systray 走 Cocoa/GTK，需 CGO）。
// 与 Windows 版菜单一致：打开 Web UI / 退出。

import (
	"os"

	"fyne.io/systray"
)

var trayURL string

// runWithTray 启动托盘并阻塞（服务器已在 main 的 goroutine 里跑）。
func runWithTray(url string) {
	trayURL = url
	systray.Run(onTrayReady, onTrayExit)
}

func onTrayReady() {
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
	os.Exit(0)
}
