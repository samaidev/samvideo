//go:build (darwin || linux) && cgo

package main

// tray_cgo.go —— macOS/Linux 托盘（fyne.io/systray 走 Cocoa/GTK，需 CGO）。
// 菜单 [v0.2.0 i18n+autostart]：打开 Dashboard / 开机自动启动 / 语言切换 / 退出。

import (
	"os"
	"runtime"

	"fyne.io/systray"
)

var (
	trayURL   string
	trayReady bool

	mAutoStart *systray.MenuItem
)

// runWithTray 启动托盘并阻塞（服务器已在 main 的 goroutine 里跑）。
// linux 无 DISPLAY/WAYLAND（SSH 无 X 转发）挂不了 GTK 托盘：退常驻 headless。
func runWithTray(url string) {
	trayURL = url
	_ = LoadLangPref()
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
	systray.SetTooltip(T("tray.tooltip") + " · " + trayURL)

	mOpen := systray.AddMenuItem(T("menu.open"), T("menu.open"))
	mAutoStart = systray.AddMenuItem(T("menu.autostart"), T("menu.autostart"))
	if enabled, err := IsAutoStartEnabled(); err == nil && enabled {
		mAutoStart.SetTitle(T("menu.autostartOn"))
		mAutoStart.SetChecked(true)
	} else {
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
				ToggleLang()
				rebuildTray(mOpen, mLang, mExit)
			case <-mExit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	_ = openBrowser(trayURL)
}

// rebuildTray 语言切换后重设托盘文案。
func rebuildTray(mOpen, mLang, mExit *systray.MenuItem) {
	systray.SetTooltip(T("tray.tooltip") + " · " + trayURL)
	mOpen.SetTitle(T("menu.open"))
	if mAutoStart != nil {
		if enabled, err := IsAutoStartEnabled(); err == nil && enabled {
			mAutoStart.SetTitle(T("menu.autostartOn"))
		} else {
			mAutoStart.SetTitle(T("menu.autostart"))
		}
	}
	mLang.SetTitle(T("menu.lang"))
	mExit.SetTitle(T("menu.quit"))
}

func logTray(msg string) {
	os.Stderr.WriteString("[SamVideo] " + msg + "\n")
}

func onTrayExit() {
	if trayReady {
		os.Exit(0)
	}
	runHeadless(trayURL)
}
