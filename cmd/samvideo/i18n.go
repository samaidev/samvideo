package main

// i18n.go — 托盘/桌面侧中英文案。语言持久化到用户配置目录，托盘菜单与
// 通知文案在切换后即时生效（rebuild 托盘标题与菜单）。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Lang string

const (
	LangZh Lang = "zh"
	LangEn Lang = "en"
)

var (
	langOnce sync.Once
	langCur  Lang
	langMu   sync.Mutex
)

// trayDict 托盘与桌面相关文案（key -> zh/en）。
var trayDict = map[string][2]string{
	"tray.tooltip":     {"SamVideo · AI 视频生成", "SamVideo · AI Video Generator"},
	"menu.open":        {"打开 Dashboard", "Open Dashboard"},
	"menu.autostart":   {"开机自动启动", "Start on boot"},
	"menu.autostartOn": {"开机自动启动 ✓", "Start on boot ✓"},
	"menu.lang":        {"语言 / Language", "Language / 语言"},
	"menu.quit":        {"退出", "Quit"},
	"log.autostartOn":  {"已开启开机启动", "Autostart enabled"},
	"log.autostartOff": {"已关闭开机启动", "Autostart disabled"},
}

// T 返回当前语言的文案。
func T(key string) string {
	langMu.Lock()
	cur := langCur
	langMu.Unlock()
	if e, ok := trayDict[key]; ok {
		if cur == LangEn {
			return e[1]
		}
		return e[0]
	}
	return key
}

// CurrentLang 返回当前语言。
func CurrentLang() Lang {
	langMu.Lock()
	defer langMu.Unlock()
	return langCur
}

// SetLang 切换语言并持久化；返回切换是否导致了重建托盘。
func SetLang(l Lang) {
	langMu.Lock()
	if langCur == l {
		langMu.Unlock()
		return
	}
	langCur = l
	langMu.Unlock()
	saveLangPref(l)
}

// ToggleLang 中英互切，返回新语言。
func ToggleLang() Lang {
	langMu.Lock()
	newLang := LangZh
	if langCur == LangZh {
		newLang = LangEn
	}
	langMu.Unlock()
	SetLang(newLang)
	return newLang
}

// langPrefPath 语言偏好文件路径（放用户配置目录 samvideo/ 下）。
func langPrefPath() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		base, _ = os.UserConfigDir()
	}
	return filepath.Join(base, "samvideo", "lang.json")
}

// LoadLangPref 启动时读取语言偏好（默认中文）。
func LoadLangPref() Lang {
	langOnce.Do(func() {
		langMu.Lock()
		langCur = LangZh
		langMu.Unlock()
		data, err := os.ReadFile(langPrefPath())
		if err != nil {
			return
		}
		var pref struct {
			Lang Lang `json:"lang"`
		}
		if json.Unmarshal(data, &pref) == nil && (pref.Lang == LangZh || pref.Lang == LangEn) {
			langMu.Lock()
			langCur = pref.Lang
			langMu.Unlock()
		}
	})
	return CurrentLang()
}

func saveLangPref(l Lang) {
	dir := filepath.Dir(langPrefPath())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, _ := json.Marshal(struct {
		Lang Lang `json:"lang"`
	}{l})
	_ = os.WriteFile(langPrefPath(), data, 0o644)
}
