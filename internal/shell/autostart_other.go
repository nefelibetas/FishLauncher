//go:build !windows

package shell

// autostartEnabled 在非 Windows 平台始终返回 false；管理员登录启动任务只
// 在 Windows 上实现。
func autostartEnabled() bool { return false }

func setAutostart(bool) error { return errUnsupported }
