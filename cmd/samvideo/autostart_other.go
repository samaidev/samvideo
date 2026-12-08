//go:build !windows

package main

// autostart_other.go —— macOS/Linux 开机启动实现（Windows 见 autostart_windows.go）。
// macOS: ~/Library/LaunchAgents/cc.samaidev.samvideo.plist
// Linux: ~/.config/autostart/samvideo.desktop

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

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

// ---- Linux: ~/.config/autostart/samvideo.desktop ----

func linuxAutostartPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "autostart", linuxDesktopID+".desktop")
}

func IsAutoStartEnabled() (bool, error) {
	if isDarwin() {
		_, err := os.Stat(launchAgentPath())
		return err == nil, nil
	}
	_, err := os.Stat(linuxAutostartPath())
	return err == nil, nil
}

func EnableAutoStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if isDarwin() {
		return macEnableAutoStart(exe)
	}
	return linuxEnableAutoStart(exe)
}

func DisableAutoStart() error {
	if isDarwin() {
		return macDisableAutoStart()
	}
	return linuxDisableAutoStart()
}

func isDarwin() bool { return runtime.GOOS == "darwin" }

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
