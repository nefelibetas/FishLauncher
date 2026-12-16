// Package shell 提供启动器需要的 Windows 搜索与右键菜单操作：
// 解析快捷方式/Start 菜单应用的真实路径、以管理员身份运行、打开方式和属性。
package shell

// AppTarget 是应用的启动入口和解析后的真实路径。
//
// Launch 是交给 ShellExecute 的入口：桌面应用通常是开始菜单里的 .lnk
// 文件（保留快捷方式参数），普通程序则是 exe 其本身；Target 是快捷方式
// 指向的最终文件路径，用于复制路径、打开所在目录和固定到主页。
type AppTarget struct {
	Launch string
	Target string
}

// ResolvePath 把快捷方式或 shell:AppsFolder 项解析成真实文件路径；
// 无法解析时返回原值。
func ResolvePath(path string) string {
	target := ResolveApp(path)
	if target.Target != "" {
		return target.Target
	}
	return path
}

// RunAsAdmin 以管理员身份启动应用或打开目标；UAC 取消时返回错误。
func RunAsAdmin(path string) error {
	return runAsAdmin(path)
}

// OpenWith 打开 Windows 的“打开方式”对话框。
func OpenWith(path string) error {
	return openWith(path)
}

// ShowProperties 打开资源管理器的属性窗口。
func ShowProperties(path string) error {
	return showProperties(path)
}

// IsElevated 报告当前进程是否以管理员权限运行；非 Windows 平台始终为 true。
func IsElevated() bool {
	return isElevated()
}

// RelaunchElevated 通过 UAC 以管理员身份启动当前程序的另一个实例，并带上
// 原有命令行参数。返回 true 表示提权后的新进程已经启动，调用方应当退出；
// 用户取消或启动失败时返回 false。
func RelaunchElevated() bool {
	return relaunchElevated()
}

// AutostartEnabled 报告登录时以管理员权限自动启动的计划任务是否已注册。
func AutostartEnabled() bool {
	return autostartEnabled()
}

// SetAutostart 启用或停用登录时以管理员权限自动启动（Windows 计划任务，
// 以最高权限运行）。
func SetAutostart(enabled bool) error {
	return setAutostart(enabled)
}
