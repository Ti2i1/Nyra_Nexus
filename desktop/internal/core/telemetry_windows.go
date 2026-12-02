package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var kernelTelemetry = syscall.NewLazyDLL("kernel32.dll")
var getSystemTimes = kernelTelemetry.NewProc("GetSystemTimes")
var globalMemoryStatus = kernelTelemetry.NewProc("GlobalMemoryStatusEx")

type memoryStatus struct {
	Length, Load                                                                          uint32
	TotalPhys, AvailPhys, TotalPage, AvailPage, TotalVirtual, AvailVirtual, AvailExtended uint64
}

func readHostCounters() (total, idle, used, capacity uint64) {
	var i, k, u uint64
	r, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	if r != 0 {
		total = k + u
		idle = i
	}
	m := memoryStatus{}
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ = globalMemoryStatus.Call(uintptr(unsafe.Pointer(&m)))
	if r != 0 && m.TotalPhys >= m.AvailPhys {
		capacity = m.TotalPhys
		used = m.TotalPhys - m.AvailPhys
	}
	return
}
func nvidiaSMIPath() string {
	for _, root := range []string{os.Getenv("SystemRoot"), os.Getenv("ProgramW6432")} {
		if !filepath.IsAbs(root) {
			continue
		}
		for _, rel := range []string{`System32\nvidia-smi.exe`, `NVIDIA Corporation\NVSMI\nvidia-smi.exe`} {
			p := filepath.Join(root, rel)
			if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
				return p
			}
		}
	}
	return ""
}
func hideTelemetryConsole(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
