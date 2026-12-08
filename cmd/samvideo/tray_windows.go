//go:build windows

package main

// tray_windows.go —— Windows 托盘（fyne.io/systray，纯 Win32 API 无 CGO）。
// 菜单 [v0.2.0 i18n+autostart]：打开 Dashboard / 开机自动启动（可勾选）/
// 语言切换 / 退出。构建需 -H windowsgui（无控制台，只剩托盘）。

import (
	"os"

	"fyne.io/systray"
	"golang.org/x/sys/windows"
)

var (
	trayURL   string
	trayReady bool

	mAutoStart *systray.MenuItem
)

// runWithTray 启动托盘并阻塞（服务器已在 main 的 goroutine 里跑）。
// Session 0（SSH/服务会话）没有托盘可挂：systray.Run 会失败并把 onTrayExit
// 当退出回调（进程秒退）——退化为常驻 headless（zagent 同款守卫）。
func runWithTray(url string) {
	trayURL = url
	_ = LoadLangPref() // 启动时读取语言偏好（托盘文案语言）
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
	trayReady = true
	systray.SetIcon(trayIconICO)
	systray.SetTooltip(T("tray.tooltip") + " · " + trayURL)

	mOpen := systray.AddMenuItem(T("menu.open"), T("menu.open"))
	mAutoStart = systray.AddMenuItem(T("menu.autostart"), T("menu.autostart"))
	mAutoStart.Check()
	if enabled, err := IsAutoStartEnabled(); err == nil && enabled {
		mAutoStart.SetTitle(T("menu.autostartOn"))
		mAutoStart.Check()
		mAutoStart.SetChecked(true)
	} else {
		mAutoStart.Uncheck()
		mAutoStart.SetChecked(false)
	}
	systray.AddSeparator()
	mLang := systray.AddMenuItem(T("menu.lang"), T("menu.lang"))
	systray.AddSeparator()
	mExit := systray.AddMenuItem(T("menu.quit"), T("menu.quit"))

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				_ = openBrowser(trayURL)
			case <-mAutoStart.ClickedCh:
				enabled, err := ToggleAutoStart()
				if err != nil {
					logTray(T("log.autostartOff") + " (" + err.Error() + ")")
					continue
				}
				if enabled {
					mAutoStart.SetTitle(T("menu.autostartOn"))
					mAutoStart.SetChecked(true)
					logTray(T("log.autostartOn"))
				} else {
					mAutoStart.SetTitle(T("menu.autostart"))
					mAutoStart.SetChecked(false)
					logTray(T("log.autostartOff"))
				}
			case <-mLang.ClickedCh:
				// 中英互切并重建托盘文案
				ToggleLang()
				rebuildTray(mOpen, mLang, mExit)
			case <-mExit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	// 首次启动自动打开一次（和 zagent 同款体验）
	_ = openBrowser(trayURL)
}

// rebuildTray 语言切换后重设托盘文案（systray 不支持移除已建菜单项，
// 只更新标题/提示；语言项标题自固定为双语显示，切换后无需变）。
func rebuildTray(mOpen, mLang, mExit *systray.MenuItem) {
	systray.SetTooltip(T("tray.tooltip") + " · " + trayURL)
	mOpen.SetTitle(T("menu.open"))
	if mAutoStart != nil {
		enabled, err := IsAutoStartEnabled()
		if err == nil && enabled {
			mAutoStart.SetTitle(T("menu.autostartOn"))
		} else {
			mAutoStart.SetTitle(T("menu.autostart"))
		}
	}
	mLang.SetTitle(T("menu.lang"))
	mExit.SetTitle(T("menu.quit"))
}

// logTray 托盘侧日志（windowsgui 无控制台时写 stderr 也会被丢弃，但保留
// 给服务模式排查）。
func logTray(msg string) {
	_, _ = os.Stderr.WriteString("[SamVideo] " + msg + "\n")
}

// onTrayExit 区分两种退出：用户点了「退出」（tray 已 ready → 真退）；
// 托盘压根没挂上（SSH/无桌面会话，systray.Run 直接失败收场）→ 不能让
// 进程陪葬，退常驻 headless 继续当服务器。
func onTrayExit() {
	if trayReady {
		os.Exit(0)
	}
	runHeadless(trayURL)
}
