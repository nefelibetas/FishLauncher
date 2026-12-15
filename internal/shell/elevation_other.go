//go:build !windows

package shell

// isElevated 在非 Windows 平台没有管理员令牌的概念，始终视为已提权，
// 启动时不会尝试重启自身。
func isElevated() bool { return true }

func relaunchElevated() bool { return false }
