//go:build windows

package shell

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type propertyKey struct {
	Format guid
	ID     uint32
}

var (
	shell32 = syscall.NewLazyDLL("shell32.dll")
	ole32   = syscall.NewLazyDLL("ole32.dll")

	procShellExecuteW               = shell32.NewProc("ShellExecuteW")
	procShellExecuteExW             = shell32.NewProc("ShellExecuteExW")
	procSHOpenWithDialog            = shell32.NewProc("SHOpenWithDialog")
	procSHGetKnownFolderItem        = shell32.NewProc("SHGetKnownFolderItem")
	procSHCreateItemFromParsingName = shell32.NewProc("SHCreateItemFromParsingName")
	procCoInitializeEx              = ole32.NewProc("CoInitializeEx")
	procCoUninitialize              = ole32.NewProc("CoUninitialize")
	procCoCreateInstance            = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree               = ole32.NewProc("CoTaskMemFree")
)

var (
	folderIDAppsFolder = guid{0x1e87508d, 0x89c2, 0x42f0, [8]byte{0x8a, 0x7e, 0x64, 0x5a, 0x0f, 0x50, 0xca, 0x58}}
	bhidEnumItems      = guid{0x94f60519, 0x2850, 0x4924, [8]byte{0xaa, 0x5a, 0xd1, 0x5e, 0x84, 0x86, 0x80, 0x39}}
	iidIShellItem      = guid{0x43826d1e, 0xe718, 0x42ee, [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
	iidIShellItem2     = guid{0x7e9fb0d3, 0x919f, 0x4307, [8]byte{0xab, 0x2e, 0x9b, 0x18, 0x60, 0x31, 0x0c, 0x93}}
	iidIEnumShellItems = guid{0x70629033, 0xe363, 0x4a28, [8]byte{0xa5, 0x67, 0x0d, 0xb7, 0x80, 0x06, 0xe6, 0xd7}}
	clsidShellLink     = guid{0x00021401, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIShellLinkW     = guid{0x000214f9, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	iidIPersistFile    = guid{0x0000010b, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}

	pkeyLinkTargetParsingPath = propertyKey{
		Format: guid{0xb9b4b3fc, 0x2b51, 0x4a42, [8]byte{0xb5, 0xd8, 0x32, 0x41, 0x46, 0xaf, 0xcf, 0x25}},
		ID:     2,
	}
)

const (
	shellAppsPrefix            = `shell:AppsFolder\`
	coinitApartmentThreaded    = 2
	clsctxInprocServer         = 1
	swShowNormal               = 1
	sigdnFilesysPath           = 0x80058000
	sigdnParentRelativeParsing = 0x80018001
	si2GetString               = 17
	maxShortcutPath            = 260
	oaifAllowRegistration      = 0x00000001
	oaifExec                   = 0x00000004
	hrErrorCancelled           = 0x800704C7
)

// appCache 缓存 shell:AppsFolder 项的解析结果，避免每次打开右键菜单都重新
// 枚举 Start 菜单或解析快捷方式。键为小写路径。
var appCache sync.Map

// ResolveApp 解析快捷方式或 Start 菜单应用，返回启动入口和真实目标路径。
// 普通文件路径不需要解析，两者都返回原路径。
func ResolveApp(path string) AppTarget {
	path = strings.TrimSpace(path)
	if path == "" {
		return AppTarget{}
	}
	if strings.HasPrefix(strings.ToLower(path), strings.ToLower(shellAppsPrefix)) {
		key := strings.ToLower(path)
		if cached, ok := appCache.Load(key); ok {
			return cached.(AppTarget)
		}
		target := resolveAppsFolder(path)
		if target.Launch != "" || target.Target != "" {
			appCache.Store(key, target)
		}
		return target
	}
	if strings.EqualFold(filepath.Ext(path), ".lnk") {
		target := resolveShortcut(path)
		if target == "" {
			target = path
		}
		return AppTarget{Launch: path, Target: target}
	}
	return AppTarget{Launch: path, Target: path}
}

func runAsAdmin(path string) error {
	target := ResolveApp(path)
	launch := target.Launch
	if launch == "" {
		launch = target.Target
	}
	if launch == "" {
		launch = path
	}
	return executeVerb("runas", launch)
}

func openWith(path string) error {
	if path == "" {
		return errors.New("shell: empty path")
	}
	filePtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	info := openAsInfo{
		pcszFile:    uintptr(unsafe.Pointer(filePtr)),
		oaifInFlags: oaifAllowRegistration | oaifExec,
	}
	hr, _, _ := procSHOpenWithDialog.Call(0, uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(filePtr)
	runtime.KeepAlive(info)
	if failed(hr) {
		if uint32(hr) == hrErrorCancelled {
			return nil
		}
		return fmt.Errorf("shell: open with %q failed (0x%x)", path, uint32(hr))
	}
	return nil
}

// openAsInfo 对应 Windows 的 OPENASINFO；SHOpenWithDialog 用它弹出
// 现代“打开方式”选择框。
type openAsInfo struct {
	pcszFile    uintptr
	pcszClass   uintptr
	oaifInFlags uint32
}

func showProperties(path string) error {
	if path == "" {
		return errors.New("shell: empty path")
	}
	verbPtr, err := syscall.UTF16PtrFromString("properties")
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	info := shellExecuteInfo{
		cbSize: uint32(unsafe.Sizeof(shellExecuteInfo{})),
		fMask:  0x0000000C, // SEE_MASK_INVOKEIDLIST：调用对象的属性动词
		lpVerb: uintptr(unsafe.Pointer(verbPtr)),
		lpFile: uintptr(unsafe.Pointer(filePtr)),
		nShow:  swShowNormal,
	}
	r, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(verbPtr)
	runtime.KeepAlive(filePtr)
	runtime.KeepAlive(info)
	if r == 0 {
		return fmt.Errorf("shell: properties %q failed: %w", path, callErr)
	}
	return nil
}

// shellExecuteInfo 对应 Windows 的 SHELLEXECUTEINFOW；字段顺序和指针
// 对齐必须与系统头文件一致。
type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       uintptr
	lpFile       uintptr
	lpParameters uintptr
	lpDirectory  uintptr
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      uintptr
	hkeyClass    uintptr
	dwHotKey     uint32
	hIcon        uintptr
	hProcess     uintptr
}

func executeVerb(verb, path string) error {
	if path == "" {
		return errors.New("shell: empty path")
	}
	verbPtr, err := syscall.UTF16PtrFromString(verb)
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(filePtr)),
		0,
		0,
		swShowNormal,
	)
	runtime.KeepAlive(verbPtr)
	runtime.KeepAlive(filePtr)
	if r <= 32 {
		return fmt.Errorf("shell: %s %q failed (%d)", verb, path, r)
	}
	return nil
}

func resolveAppsFolder(path string) AppTarget {
	var result AppTarget
	withCOM(func() {
		id := path[len(shellAppsPrefix):]
		item := createShellItem(path)
		if item == 0 {
			item = findAppsFolderItem(id)
		}
		if item == 0 {
			return
		}
		defer releaseCOM(item)
		result = appTargetForItem(item)
	})
	return result
}

// createShellItem 直接按 shell:AppsFolder\ID 解析项，失败时由上层的枚举兜底。
func createShellItem(path string) uintptr {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	var item uintptr
	r, _, _ := procSHCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		uintptr(unsafe.Pointer(&iidIShellItem)),
		uintptr(unsafe.Pointer(&item)),
	)
	runtime.KeepAlive(pathPtr)
	if failed(r) || item == 0 {
		return 0
	}
	return item
}

// findAppsFolderItem 在开始菜单的 Applications 文件夹中按 AppUserModelID
// 找到对应项。
func findAppsFolderItem(id string) uintptr {
	var folder uintptr
	r, _, _ := procSHGetKnownFolderItem.Call(
		uintptr(unsafe.Pointer(&folderIDAppsFolder)),
		0,
		0,
		uintptr(unsafe.Pointer(&iidIShellItem)),
		uintptr(unsafe.Pointer(&folder)),
	)
	if failed(r) || folder == 0 {
		return 0
	}
	defer releaseCOM(folder)

	var enum uintptr
	hr := comCall(folder, 3, 0,
		uintptr(unsafe.Pointer(&bhidEnumItems)),
		uintptr(unsafe.Pointer(&iidIEnumShellItems)),
		uintptr(unsafe.Pointer(&enum)),
	)
	if failed(hr) || enum == 0 {
		return 0
	}
	defer releaseCOM(enum)

	for {
		var item uintptr
		var fetched uint32
		hr := comCall(enum, 3, 1, uintptr(unsafe.Pointer(&item)), uintptr(unsafe.Pointer(&fetched)))
		if failed(hr) || fetched == 0 || item == 0 {
			return 0
		}
		var namePtr uintptr
		hr = comCall(item, 5, sigdnParentRelativeParsing, uintptr(unsafe.Pointer(&namePtr)))
		name := takeWstr(namePtr)
		if !failed(hr) && strings.EqualFold(name, id) {
			return item
		}
		releaseCOM(item)
	}
}

// appTargetForItem 从 Start 菜单项读取目标路径；桌面快捷方式保留 .lnk
// 作为启动入口，同时解析出最终 exe 作为真实路径。
func appTargetForItem(item uintptr) AppTarget {
	var target AppTarget
	if item2 := queryInterface(item, &iidIShellItem2); item2 != 0 {
		var pathPtr uintptr
		hr := comCall(item2, si2GetString,
			uintptr(unsafe.Pointer(&pkeyLinkTargetParsingPath)),
			uintptr(unsafe.Pointer(&pathPtr)),
		)
		if !failed(hr) {
			target.Target = takeWstr(pathPtr)
		}
		releaseCOM(item2)
	}

	var fsPtr uintptr
	hr := comCall(item, 5, sigdnFilesysPath, uintptr(unsafe.Pointer(&fsPtr)))
	if !failed(hr) {
		fsPath := takeWstr(fsPtr)
		if fsPath != "" {
			target.Launch = fsPath
			if strings.EqualFold(filepath.Ext(fsPath), ".lnk") {
				if resolved := resolveShortcut(fsPath); resolved != "" {
					target.Target = resolved
				} else if target.Target == "" {
					target.Target = fsPath
				}
			} else if target.Target == "" {
				target.Target = fsPath
			}
		}
	}
	if target.Launch == "" {
		target.Launch = target.Target
	}
	if target.Target == "" {
		target.Target = target.Launch
	}
	return target
}

func resolveShortcut(path string) string {
	var target string
	withCOM(func() {
		link, err := coCreate(&clsidShellLink, &iidIShellLinkW)
		if err != nil {
			return
		}
		defer releaseCOM(link)

		persist := queryInterface(link, &iidIPersistFile)
		if persist == 0 {
			return
		}
		defer releaseCOM(persist)

		pathPtr, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			return
		}
		hr := comCall(persist, 5, uintptr(unsafe.Pointer(pathPtr)), 0)
		runtime.KeepAlive(pathPtr)
		if failed(hr) {
			return
		}
		var buf [maxShortcutPath]uint16
		hr = comCall(link, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
		if failed(hr) {
			return
		}
		target = syscall.UTF16ToString(buf[:])
	})
	return target
}

func withCOM(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	if !failed(r) {
		defer procCoUninitialize.Call()
	}
	fn()
}

// native 把 COM 返回的原生地址转成指针；go vet 不允许直接
// unsafe.Pointer(uintptr)，经一次局部变量中转既保留类型信息也满足检查。
func native(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

//go:uintptrescapes
func comCall(obj uintptr, index int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(native(obj))
	fn := *(*uintptr)(unsafe.Add(native(vtbl), uintptr(index)*unsafe.Sizeof(uintptr(0))))
	all := make([]uintptr, len(args)+1)
	all[0] = obj
	copy(all[1:], args)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

func queryInterface(obj uintptr, iid *guid) uintptr {
	if obj == 0 {
		return 0
	}
	var out uintptr
	hr := comCall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if failed(hr) {
		return 0
	}
	return out
}

func releaseCOM(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}

func coCreate(clsid, iid *guid) (uintptr, error) {
	var out uintptr
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(clsid)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&out)),
	)
	if failed(hr) || out == 0 {
		return 0, fmt.Errorf("shell: CoCreateInstance failed (0x%x)", uint32(hr))
	}
	return out, nil
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

// takeWstr 读取 CoTaskMemAlloc 分配的 UTF-16 字符串并释放它。
func takeWstr(p uintptr) string {
	if p == 0 {
		return ""
	}
	n := 0
	for *(*uint16)(unsafe.Add(native(p), uintptr(n)*2)) != 0 {
		n++
	}
	s := syscall.UTF16ToString(unsafe.Slice((*uint16)(native(p)), n))
	procCoTaskMemFree.Call(p)
	return s
}
