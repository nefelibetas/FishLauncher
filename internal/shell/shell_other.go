//go:build !windows

package shell

import "errors"

var errUnsupported = errors.New("shell: operation is only supported on Windows")

// ResolveApp 在非 Windows 平台不做解析，直接把原路径作为启动和真实路径。
func ResolveApp(path string) AppTarget {
	return AppTarget{Launch: path, Target: path}
}

func runAsAdmin(string) error { return errUnsupported }
func openWith(string) error   { return errUnsupported }
func showProperties(string) error {
	return errUnsupported
}
