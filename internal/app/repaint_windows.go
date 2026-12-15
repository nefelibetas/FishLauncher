//go:build windows

package app

import (
	"syscall"
)

var procRedrawWindow = syscall.NewLazyDLL("user32.dll").NewProc("RedrawWindow")

const (
	rdwInvalidate  = 0x0001
	rdwAllChildren = 0x0080
	rdwUpdateNow   = 0x0100
)

// repaintWindow 让窗口及其子表面立即处理一次 WM_PAINT，用于隐藏前把
// 根状态同步画到窗口上，避免下次显示先闪出旧帧。
func repaintWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	procRedrawWindow.Call(hwnd, 0, 0, rdwInvalidate|rdwAllChildren|rdwUpdateNow)
}
