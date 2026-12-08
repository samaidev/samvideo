package main

// autostart.go — 开机自启动管理（跨平台调度，参考 samcdp 的 autostart 三段式）。
// Windows: HKCU\...\Run 注册表；macOS: LaunchAgents plist；Linux: autostart desktop 文件。
// 其余平台返回不支持错误（不致命）。

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	winRegKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	winRegValue   = "SamVideo"
	launchAgentID = "cc.samaidev.samvideo"
	linuxDesktopID = "samvideo"
)

// IsAutoStartEnabled 查询开机启动状态。查询失败（不支持的平台等）返回 false + err。
func IsAutoStartEnabled() (bool, error) {
	switch runtime.GOOS {
	case "windows":
		return winIsAutoStartEnabled()
	case "darwin":
		return macIsAutoStartEnabled()
	case "linux":
		return linuxIsAutoStartEnabled()
	default:
		return false, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// EnableAutoStart 开启开机启动。写入的命令统一走当前 exe 的绝对路径。
func EnableAutoStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	switch runtime.GOOS {
	case "windows":
		return winEnableAutoStart(exe)
	case "darwin":
		return macEnableAutoStart(exe)
	case "linux":
		return linuxEnableAutoStart(exe)
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// DisableAutoStart 关闭开机启动。
func DisableAutoStart() error {
	switch runtime.GOOS {
	case "windows":
		return winDisableAutoStart()
	case "darwin":
		return macDisableAutoStart()
	case "linux":
		return linuxDisableAutoStart()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

// ToggleAutoStart 切换开机启动，返回切换后的状态。
func ToggleAutoStart() (bool, error) {
	enabled, err := IsAutoStartEnabled()
	if err != nil {
		return false, err
	}
	if enabled {
		if err := DisableAutoStart(); err != nil {
			return false, err
		}
		return false, nil
	}
	if err := EnableAutoStart(); err != nil {
		return false, err
	}
	return true, nil
}

// ---- Linux: ~/.config/autostart/samvideo.desktop ----

func linuxAutostartPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "autostart", linuxDesktopID+".desktop")
}

func linuxIsAutoStartEnabled() (bool, error) {
	_, err := os.Stat(linuxAutostartPath())
	return err == nil, nil
}

func linuxEnableAutoStart(exe string) error {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return err
	}
	p := linuxAutostartPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=SamVideo
Comment=SamVideo · AI Video Generator
Exec=%s
Terminal=false
Categories=Utility;
`, exe)
	return os.WriteFile(p, []byte(content), 0o644)
}

func linuxDisableAutoStart() error {
	err := os.Remove(linuxAutostartPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// ---- macOS: ~/Library/LaunchAgents/cc.samaidev.samvideo.plist ----

func launchAgentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", launchAgentID+".plist")
}

func macIsAutoStartEnabled() (bool, error) {
	_, err := os.Stat(launchAgentPath())
	return err == nil, nil
}

func macEnableAutoStart(exe string) error {
	exe, err := filepath.Abs(exe)
	if err != nil {
		return err
	}
	p := launchAgentPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><false/>
</dict>
</plist>
`, launchAgentID, exe)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return err
	}
	// 立即生效（launchctl 会同时卸载旧的定义再加载新的）
	_ = exec.Command("launchctl", "unload", p).Run()
	return exec.Command("launchctl", "load", "-w", p).Run()
}

func macDisableAutoStart() error {
	p := launchAgentPath()
	_ = exec.Command("launchctl", "unload", "-w", p).Run()
	err := os.Remove(p)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
