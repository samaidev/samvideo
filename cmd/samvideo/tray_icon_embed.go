//go:build windows || ((darwin || linux) && cgo)

package main

// tray_icon_embed.go —— 托盘图标内嵌（真实产品 logo：胶片 S + 播放键，
// 与 PC Guy 产品中心 samvideo.png 同源，由 scripts/samvideo_icon_gen.py
// 生成的尺寸族）。mac/linux 走 PNG，Windows 走多层 ICO。

import _ "embed"

//go:embed assets/tray/samvideo.ico
var trayIconICO []byte

//go:embed assets/tray/samvideo-128.png
var trayIconPNG []byte
