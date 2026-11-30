//go:build windows

package windesktop

import (
	"fmt"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/epopleachim/StayWindows/internal/place"
)

// NewWindows is the real desktop. cmd can call it later. Tests use New with a fake.
func NewWindows() *Adapter { return New(winBoundary{}) }

type winBoundary struct{}

const (
	gwlExStyle            = -20
	gwOwner               = 4
	wsExToolWindow uint32 = 0x00000080
	wsExAppWindow  uint32 = 0x00040000
	monitorNearest        = 2
	swpNoZOrder           = 0x0004
	swpNoActivate         = 0x0010
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	ole32  = windows.NewLazySystemDLL("ole32.dll")

	procGetWindowText       = user32.NewProc("GetWindowTextW")
	procGetWindowLong       = user32.NewProc("GetWindowLongW")
	procGetWindow           = user32.NewProc("GetWindow")
	procGetWindowPlacement  = user32.NewProc("GetWindowPlacement")
	procSetWindowPlacement  = user32.NewProc("SetWindowPlacement")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	procEnumWindows         = user32.NewProc("EnumWindows")
	procEnumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	procCoCreateInstance    = ole32.NewProc("CoCreateInstance")
)

type winPoint struct{ X, Y int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

type winPlacement struct {
	Length, Flags, ShowCmd uint32
	MinPosition            winPoint
	MaxPosition            winPoint
	Normal                 winRect
}

type monitorInfoEx struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
	Device  [32]uint16
}

// Win32 structure sizes. A mismatch fails the build.
const (
	_ uintptr = 44 - unsafe.Sizeof(winPlacement{})
	_ uintptr = 104 - unsafe.Sizeof(monitorInfoEx{})
)

// EnumWindows and EnumDisplayMonitors need a syscall callback. Go keeps every
// NewCallback for the life of the process and allows only a fixed number, so
// each poll reuses one callback. The list for a call is stored under the
// integer passed as lparam.
var (
	enumWindowsOnce  sync.Once
	enumWindowsCB    uintptr
	enumMonitorsOnce sync.Once
	enumMonitorsCB   uintptr
)

func (winBoundary) Windows() []sysWindow {
	probe := newDesktop()
	defer probe.close()
	enumWindowsOnce.Do(func() {
		enumWindowsCB = windows.NewCallback(enumWindowsProc)
	})
	state := &windowEnum{desk: probe, frames: monitorFrames()}
	id := enums.put(state)
	defer enums.drop(id)
	_, _, _ = procEnumWindows.Call(enumWindowsCB, id)
	return state.out
}

func enumWindowsProc(hwnd, id uintptr) uintptr {
	state := enums.get(id).(*windowEnum)
	if w, ok := readAppWindow(windows.HWND(hwnd), state.desk, state.frames); ok {
		noteWindow(id, w)
	}
	return 1
}

func (winBoundary) Monitors() []sysMonitor {
	enumMonitorsOnce.Do(func() {
		enumMonitorsCB = windows.NewCallback(enumMonitorsProc)
	})
	state := &monitorEnum{}
	id := enums.put(state)
	defer enums.drop(id)
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, enumMonitorsCB, id)
	return state.out
}

func enumMonitorsProc(hmon, _, _, id uintptr) uintptr {
	if m, ok := readMonitor(hmon); ok {
		noteMonitor(id, m)
	}
	return 1
}

func readAppWindow(hwnd windows.HWND, probe *vdm, frames []workMonitor) (sysWindow, bool) {
	if !altTabWindow(hwnd) {
		return sysWindow{}, false
	}
	title, ok := windowTitle(hwnd)
	if !ok {
		return sysWindow{}, false
	}
	show, bounds, ok := readPlacement(hwnd, frames)
	if !ok {
		return sysWindow{}, false
	}
	known, onCurrent := probe.onCurrent(hwnd)
	return sysWindow{
		ID: hwndID(hwnd), Title: title, Show: show, Bounds: bounds,
		MonitorDevice: monitorDevice(hwnd), DesktopKnown: known,
		OnCurrent: onCurrent, Elevated: windowElevated(hwnd),
	}, true
}

func altTabWindow(hwnd windows.HWND) bool {
	if !windows.IsWindowVisible(hwnd) || shellWindow(hwnd) {
		return false
	}
	if shellClass(hwnd) || toolWindow(hwnd) || cloaked(hwnd) {
		return false
	}
	return true
}

func shellWindow(hwnd windows.HWND) bool {
	return hwnd == windows.GetShellWindow() || hwnd == windows.GetDesktopWindow()
}

func shellClass(hwnd windows.HWND) bool {
	name := className(hwnd)
	return name == "Shell_TrayWnd" || name == "Progman" || name == "WorkerW"
}

func className(hwnd windows.HWND) string {
	buf := make([]uint16, 64)
	n, err := windows.GetClassName(hwnd, &buf[0], int32(len(buf)))
	if err != nil || n <= 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func toolWindow(hwnd windows.HWND) bool {
	style := uint32(getLong(hwnd, gwlExStyle))
	if style&wsExAppWindow != 0 {
		return false
	}
	if style&wsExToolWindow != 0 {
		return true
	}
	owner, _, _ := procGetWindow.Call(uintptr(hwnd), gwOwner)
	return owner != 0
}

func getLong(hwnd windows.HWND, index int32) uintptr {
	r, _, _ := procGetWindowLong.Call(uintptr(hwnd), uintptr(index))
	return r
}

func cloaked(hwnd windows.HWND) bool {
	var flag uint32
	err := windows.DwmGetWindowAttribute(hwnd, windows.DWMWA_CLOAKED, unsafe.Pointer(&flag), uint32(unsafe.Sizeof(flag)))
	return err == nil && flag != 0
}

func windowTitle(hwnd windows.HWND) (string, bool) {
	buf := make([]uint16, 512)
	n, _, _ := procGetWindowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return textFrom(buf, int(n))
}

func readPlacement(hwnd windows.HWND, frames []workMonitor) (place.Show, place.Bounds, bool) {
	wp := winPlacement{Length: uint32(unsafe.Sizeof(winPlacement{}))}
	r, _, _ := procGetWindowPlacement.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&wp)))
	if r == 0 {
		return 0, place.Bounds{}, false
	}
	return showFromCmd(wp.ShowCmd), screenFromWorkspace(rect{
		Left: int(wp.Normal.Left), Top: int(wp.Normal.Top),
		Right: int(wp.Normal.Right), Bottom: int(wp.Normal.Bottom),
	}, frames), true
}

func showFromCmd(cmd uint32) place.Show {
	switch cmd {
	case windows.SW_SHOWMAXIMIZED:
		return place.ShowMaximized
	case windows.SW_SHOWMINIMIZED, windows.SW_MINIMIZE, windows.SW_SHOWMINNOACTIVE, windows.SW_FORCEMINIMIZE:
		return place.ShowMinimized
	default:
		return place.ShowNormal
	}
}

func monitorDevice(hwnd windows.HWND) string {
	hmon, _, _ := procMonitorFromWindow.Call(uintptr(hwnd), monitorNearest)
	if hmon == 0 {
		return ""
	}
	m, ok := readMonitor(hmon)
	if !ok {
		return ""
	}
	return m.Device
}

func readMonitor(hmon uintptr) (sysMonitor, bool) {
	f, ok := readFrame(hmon)
	if !ok {
		return sysMonitor{}, false
	}
	return sysMonitor{Device: f.Device, X: f.X, Y: f.Y, W: f.W, H: f.H}, true
}

func hwndID(hwnd windows.HWND) string {
	return strconv.FormatUint(uint64(hwnd), 10)
}

func parseHWND(id string) (windows.HWND, error) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("window id")
	}
	return windows.HWND(n), nil
}

func windowElevated(hwnd windows.HWND) bool {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid == 0 {
		return true
	}
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return true
	}
	defer windows.CloseHandle(proc)
	var token windows.Token
	if err = windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token); err != nil {
		return true
	}
	defer token.Close()
	return tokenElevated(token)
}

func tokenElevated(token windows.Token) bool {
	var elevated uint32
	var out uint32
	size := uint32(unsafe.Sizeof(elevated))
	err := windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), size, &out)
	if err != nil || out != size {
		return true
	}
	return elevated != 0
}

// vdm is the documented IVirtualDesktopManager. Slots: 2 Release, 3 IsWindowOnCurrentVirtualDesktop.
type vdm struct {
	vtbl *[4]uintptr
}

const (
	vtblRelease   = 2
	vtblOnCurrent = 3
)

var comOnce sync.Once

func newDesktop() *vdm {
	comOnce.Do(func() {
		_ = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	})
	clsid := windows.GUID{Data1: 0xAA509086, Data2: 0x5CA9, Data3: 0x4C25, Data4: [8]byte{0x8F, 0x95, 0x58, 0x9D, 0x3C, 0x07, 0xB4, 0x8A}}
	iid := windows.GUID{Data1: 0xA5CD92FF, Data2: 0x29BE, Data3: 0x454C, Data4: [8]byte{0x8D, 0x04, 0xD8, 0x28, 0x79, 0xFB, 0x3F, 0x1B}}
	var obj *vdm
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsid)), 0, uintptr(windows.CLSCTX_INPROC_SERVER),
		uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)),
	)
	if int32(hr) < 0 || obj == nil {
		return nil
	}
	return obj
}

func (v *vdm) close() {
	if v == nil || v.vtbl == nil || v.vtbl[vtblRelease] == 0 {
		return
	}
	_, _, _ = syscall.SyscallN(v.vtbl[vtblRelease], uintptr(unsafe.Pointer(v)))
}

func (v *vdm) onCurrent(hwnd windows.HWND) (known, on bool) {
	if v == nil || v.vtbl == nil || v.vtbl[vtblOnCurrent] == 0 {
		return false, false
	}
	var flag int32
	hr, _, _ := syscall.SyscallN(v.vtbl[vtblOnCurrent], uintptr(unsafe.Pointer(v)), uintptr(hwnd), uintptr(unsafe.Pointer(&flag)))
	if int32(hr) < 0 {
		return false, false
	}
	return true, flag != 0
}
