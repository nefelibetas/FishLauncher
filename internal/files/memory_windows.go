//go:build windows

package files

import (
	"syscall"
	"unsafe"
)

type processMemory struct {
	WorkingSet   uint64
	PrivateBytes uint64
}

type memoryCountersEx struct {
	Size                    uint32
	PageFaultCount          uint32
	PeakWorkingSetSize      uintptr
	WorkingSetSize          uintptr
	QuotaPeakPagedPoolUsage uintptr
	QuotaPagedPoolUsage     uintptr
	QuotaPeakNonPagedPool   uintptr
	QuotaNonPagedPool       uintptr
	PagefileUsage           uintptr
	PeakPagefileUsage       uintptr
	PrivateUsage            uintptr
}

var getProcessMemoryInfo = syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")

func readProcessMemory() (processMemory, error) {
	var counters memoryCountersEx
	counters.Size = uint32(unsafe.Sizeof(counters))
	handle, _ := syscall.GetCurrentProcess()
	ok, _, err := getProcessMemoryInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&counters)),
		uintptr(counters.Size),
	)
	if ok == 0 {
		return processMemory{}, err
	}
	return processMemory{
		WorkingSet:   uint64(counters.WorkingSetSize),
		PrivateBytes: uint64(counters.PrivateUsage),
	}, nil
}
