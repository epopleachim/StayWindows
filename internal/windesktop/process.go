package windesktop

const (
	fileTypeUnknown uint32 = 0
	fileTypePipe    uint32 = 2
	// dpiPerMonitorV2 is DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2, the pointer-sized value -4.
	dpiPerMonitorV2 uintptr = ^uintptr(3)
)

// consolePlanFor reports whether a windowed process should attach its parent console.
// The tray stays windowed. Session control attaches when standard output is not already a stream.
func consolePlanFor(trayOn bool, stdoutKind uint32) (attach, stdin, output bool) {
	if stdoutKind != fileTypeUnknown {
		return false, false, false
	}
	if trayOn {
		return false, false, false
	}
	return true, true, true
}
