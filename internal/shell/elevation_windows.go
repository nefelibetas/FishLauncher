//go:build windows

package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	tokenQuery          = 0x0008
	tokenElevationClass = 20
)

var (
	advapi32                = syscall.NewLazyDLL("advapi32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procOpenProcessToken    = advapi32.NewProc("OpenProcessToken")
	procGetTokenInformation = advapi32.NewProc("GetTokenInformation")
	procCloseHandle         = kernel32.NewProc("CloseHandle")
)

// tokenElevation 对应 Windows 的 TOKEN_ELEVATION。
type tokenElevation struct {
	tokenIsElevated uint32
}

// isElevated 查询当前进程令牌的提权状态：只有令牌带 TokenElevation 且值
// 非零时才是管理员进程。
func isElevated() bool {
	process, _ := syscall.GetCurrentProcess()
	var token syscall.Handle
	ok, _, _ := procOpenProcessToken.Call(
		uintptr(process),
		tokenQuery,
		uintptr(unsafe.Pointer(&token)),
	)
	if ok == 0 {
		return false
	}
	defer procCloseHandle.Call(uintptr(token))
	var info tokenElevation
	var size uint32
	ok, _, _ = procGetTokenInformation.Call(
		uintptr(token),
		tokenElevationClass,
		uintptr(unsafe.Pointer(&info)),
		uintptr(unsafe.Sizeof(info)),
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 {
		return false
	}
	return info.tokenIsElevated != 0
}

// relaunchElevated 用 runas 动词重新启动当前 exe，把命令行参数原样带过去；
// 工作目录设为 exe 所在目录，避免提权后的进程落在 System32。ShellExecuteEx
// 在用户取消 UAC 时会失败（ERROR_CANCELLED），这里返回 false 让调用方继续
// 以普通权限运行。
func relaunchElevated() bool {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return false
	}
	verb, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return false
	}
	file, err := syscall.UTF16PtrFromString(exe)
	if err != nil {
		return false
	}
	dir, err := syscall.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return false
	}
	var params *uint16
	var paramsPtr uintptr
	if len(os.Args) > 1 {
		quoted := make([]string, len(os.Args)-1)
		for i, arg := range os.Args[1:] {
			quoted[i] = syscall.EscapeArg(arg)
		}
		params, err = syscall.UTF16PtrFromString(strings.Join(quoted, " "))
		if err != nil {
			return false
		}
		paramsPtr = uintptr(unsafe.Pointer(params))
	}
	info := shellExecuteInfo{
		cbSize:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		lpVerb:       uintptr(unsafe.Pointer(verb)),
		lpFile:       uintptr(unsafe.Pointer(file)),
		lpParameters: paramsPtr,
		lpDirectory:  uintptr(unsafe.Pointer(dir)),
		nShow:        swShowNormal,
	}
	r, _, _ := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
	runtime.KeepAlive(dir)
	runtime.KeepAlive(params)
	runtime.KeepAlive(info)
	return r != 0
}
