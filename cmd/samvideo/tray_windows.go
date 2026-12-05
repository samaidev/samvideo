//go:build windows

package main

// tray_windows.go —— Windows 托盘（fyne.io/systray，纯 Win32 API 无 CGO）。
// 菜单：打开 Web UI / 退出。构建需 -H windowsgui（无控制台，只剩托盘）。

import (
	"os"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
)

var trayURL string

// runWithTray 启动托盘并阻塞（服务器已在 main 的 goroutine 里跑）。
// Session 0（SSH/服务会话）没有托盘可挂：systray.Run 会失败并把 onTrayExit
// 当退出回调（进程秒退）——退化为常驻 headless（zagent 同款守卫）。
func runWithTray(url string) {
	trayURL = url
	if !isDesktopEnvironment() {
		runHeadless(url)
		return
	}
	systray.Run(onTrayReady, onTrayExit)
}

// isDesktopEnvironment Session 0（服务/SSH）里托盘不可用。
func isDesktopEnvironment() bool {
	var sessID uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &sessID); err != nil {
		return false
	}
	return sessID != 0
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
