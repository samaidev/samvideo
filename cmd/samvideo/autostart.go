package main

// autostart.go — 开机自启动管理（跨平台调度，参考 samcdp 的 autostart 三段式）。
// Windows: HKCU\...\Run 注册表；macOS: LaunchAgents plist；Linux: autostart desktop 文件。
// 其余平台返回不支持错误（不致命）。



const (
	winRegKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	winRegValue   = "SamVideo"
	launchAgentID = "cc.samaidev.samvideo"
	linuxDesktopID = "samvideo"
)

// ---- 平台实现 ----
// IsAutoStartEnabled/EnableAutoStart/DisableAutoStart 在各平台文件中实现：
//   autostart_windows.go（Windows，注册表）
//   autostart_other.go（mac/linux，LaunchAgent / desktop 文件）
// 未覆盖的平台（无 build tag 命中）走下面的兜底实现。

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
