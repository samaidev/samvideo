package main

// tray_util.go —— 托盘公共工具（跨平台）。托盘本体见 tray_windows.go /
// tray_cgo.go / tray_other.go（参考 zagent 的三段式拆分：Windows 纯
// Win32 无 CGO；darwin/linux 需 CGO；其余/无 CGO 构建退化为无托盘常驻）。

import (
	"fmt"
	"os/exec"
	"runtime"
)

// openBrowser 用系统默认浏览器打开地址（托盘「打开 Web UI」用）。
func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		// rundll32 走 shell 关联，无控制台窗口。
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

// trayWebURL 托盘「打开 Web UI」的地址：监听 0.0.0.0 也用 127.0.0.1 打开。
func trayWebURL(host string, port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}
