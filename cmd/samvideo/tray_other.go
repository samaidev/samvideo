//go:build !windows && !((darwin || linux) && cgo)

package main

// tray_other.go —— 无托盘形态（CGO_ENABLED=0 的 darwin/linux 交叉编译、
// 无显示环境等）：systray 落到空实现，进程常驻跑服务器（日志在 stdout）。

var trayURL string

// runWithTray 无托盘：阻塞常驻（服务器在 main 的 goroutine 里跑）。
func runWithTray(url string) {
	trayURL = url
	runHeadless(url)
}
