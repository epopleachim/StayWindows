//go:build windows

package windesktop

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// One reused callback. Each call keeps its own frame list under the lparam id.
var (
	enumFramesOnce sync.Once
	enumFramesCB   uintptr
)

type frameEnum struct {
	out []workMonitor
}

func monitorFrames() []workMonitor {
	enumFramesOnce.Do(func() {
		enumFramesCB = windows.NewCallback(enumFramesProc)
	})
	state := &frameEnum{}
	id := enums.put(state)
	defer enums.drop(id)
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, enumFramesCB, id)
	return state.out
}

func enumFramesProc(hmon, _, _, id uintptr) uintptr {
	if m, ok := readFrame(hmon); ok {
		noteFrame(id, m)
	}
	return 1
}

func noteFrame(id uintptr, m workMonitor) {
	state := enums.get(id).(*frameEnum)
	state.out = append(state.out, m)
}

func readFrame(hmon uintptr) (workMonitor, bool) {
	info := monitorInfoEx{Size: uint32(unsafe.Sizeof(monitorInfoEx{}))}
	r, _, _ := procGetMonitorInfo.Call(hmon, uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return workMonitor{}, false
	}
	return frameOf(info), true
}

func frameOf(info monitorInfoEx) workMonitor {
	return workMonitor{
		Device: windows.UTF16ToString(info.Device[:]),
		X:      int(info.Monitor.Left),
		Y:      int(info.Monitor.Top),
		W:      int(info.Monitor.Right - info.Monitor.Left),
		H:      int(info.Monitor.Bottom - info.Monitor.Top),
		WorkX:  int(info.Work.Left),
		WorkY:  int(info.Work.Top),
		WorkW:  int(info.Work.Right - info.Work.Left),
		WorkH:  int(info.Work.Bottom - info.Work.Top),
	}
}
