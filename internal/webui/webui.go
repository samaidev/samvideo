// Package webui —— Web UI 内嵌。
//
// [tray-menu v0.1.1] 此前 main.go 用 r.StaticFile("/", "./web/index.html")
// 相对路径挂 UI：安装器/面板只拷二进制时（install.sh 的 tar.gz 分支就是只
// 拷可执行文件），web/ 目录丢失 → 首页 404，装了也用不了。改为 go:embed
// 打进二进制，单文件即可用（win/linux/mac 一并修好）。
package webui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web
var webFS embed.FS

// FS 返回 web/ 子树（index.html、logo.png）。
func FS() fs.FS {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	return sub
}

// HTTPFS http.FileSystem 形态（gin StaticFS 用）。
func HTTPFS() http.FileSystem {
	return http.FS(FS())
}

// Index 首页字节。不能走 http.FileServer 的 FileFromFS——"/index.html" 会被
// FileServer 规范化成 301 "./"（死循环），直接回字节最稳。
func Index() ([]byte, error) {
	return fs.ReadFile(webFS, "web/index.html")
}
