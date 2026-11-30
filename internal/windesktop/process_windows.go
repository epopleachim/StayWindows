//go:build windows

package windesktop

import (
	"os"

	"golang.org/x/sys/windows"
)

var (
	procAttachConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")
	procSetDPI        = user32.NewProc("SetProcessDpiAwarenessContext")
)

// PrepareProcess requests Per-Monitor V2 and, for session control, attaches a
// parent console when this process has no standard output yet.
// Tests must not call this.
func PrepareProcess(trayOn bool) {
	_, _, _ = procSetDPI.Call(dpiPerMonitorV2)
	attach, stdin, output := consolePlanFor(trayOn, stdoutKind())
	if !attach {
		return
	}
	r, _, _ := procAttachConsole.Call(^uintptr(0))
	if r == 0 {
		return
	}
	if output {
		connectConsole("CONOUT$", &os.Stdout)
		connectConsole("CONOUT$", &os.Stderr)
	}
	if stdin {
		connectConsole("CONIN$", &os.Stdin)
	}
}

func stdoutKind() uint32 {
	handle, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err != nil {
		return fileTypeUnknown
	}
	kind, err := windows.GetFileType(handle)
	if err != nil {
		return fileTypeUnknown
	}
	return kind
}

func connectConsole(name string, dst **os.File) {
	file, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return
	}
	*dst = file
}
