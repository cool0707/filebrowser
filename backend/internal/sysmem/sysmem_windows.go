package sysmem

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var globalMemoryStatusEx = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

// memoryStatusEx is MEMORYSTATUSEX of the Windows API.
type memoryStatusEx struct {
	length               uint32
	memoryLoad           uint32
	totalPhys            uint64
	availPhys            uint64
	totalPageFile        uint64
	availPageFile        uint64
	totalVirtual         uint64
	availVirtual         uint64
	availExtendedVirtual uint64
}

// Available returns the physical memory that can be allocated without swapping. ok is
// false when Windows does not report it.
func Available() (bytes int64, ok bool) {
	status := memoryStatusEx{}
	status.length = uint32(unsafe.Sizeof(status))
	if done, _, _ := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status))); done == 0 {
		return 0, false
	}
	return int64(status.availPhys), true
}
