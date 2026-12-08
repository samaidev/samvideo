//go:build windows

package main

// autostart_windows.go — Windows 注册表开机启动（HKCU Run 键）。

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func IsAutoStartEnabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, winRegKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false, err
	}
	defer key.Close()

	val, _, err := key.GetStringValue(winRegValue)
	if err != nil {
		return false, nil // 未设置
	}
	exePath, _ := os.Executable()
	stored := strings.Trim(strings.TrimSpace(val), `"`)
	return strings.EqualFold(stored, exePath), nil
}

func EnableAutoStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, winRegKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	val := exe
	if strings.Contains(exe, " ") {
		val = fmt.Sprintf(`"%s"`, exe)
	}
	return key.SetStringValue(winRegValue, val)
}

func DisableAutoStart() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, winRegKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.DeleteValue(winRegValue)
}
