package app

import (
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
)

// openSystemAction 打开 Windows 的系统页面或工具。系统动作只在 Windows
// 的动作项里出现；这里再判断一次平台，避免其他平台误调用。
func openSystemAction(target string) {
	if runtime.GOOS != "windows" {
		return
	}
	if err := mygo.Shell.OpenPath(target); err != nil {
		log.Print("open system action: ", err)
	}
}

// systemTool 返回 System32 下系统工具的完整路径，避免依赖 PATH。
func systemTool(name string) string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		return name
	}
	return filepath.Join(root, "System32", name)
}

// openSystemSettings 打开 Windows 设置页，例如 ms-settings:appsfeatures。
func openSystemSettings(uri string) {
	openSystemAction(uri)
}

// openSystemTool 打开 System32 下的系统工具，例如 control.exe。
func openSystemTool(name string) {
	openSystemAction(systemTool(name))
}
