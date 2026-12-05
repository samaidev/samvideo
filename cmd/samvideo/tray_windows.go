//go:build windows

package main

// tray_windows.go —— Windows 托盘（fyne.io/systray，纯 Win32 API 无 CGO）。
// 菜单：打开 Web UI / 退出。构建需 -H windowsgui（无控制台，只剩托盘）。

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
	systray.SetIcon(trayIconICO)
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

	// 首次启动自动打开一次（和 zagent 同款体验）
	_ = openBrowser(trayURL)
}

func onTrayExit() {
	os.Exit(0)
}
