//go:build windows && 386

package windesktop

import "unsafe"

// 32-bit Win32 sizes. The fields match the 64-bit structs; pointers are 4 bytes,
// so NOTIFYICONDATAW is 956, WNDCLASSEXW is 48, MSG is 28, and ICONINFO is 20.
var (
	_ [956 - unsafe.Sizeof(notifyIconData{})]byte
	_ [unsafe.Sizeof(notifyIconData{}) - 956]byte
	_ [48 - unsafe.Sizeof(wndClassEx{})]byte
	_ [unsafe.Sizeof(wndClassEx{}) - 48]byte
	_ [28 - unsafe.Sizeof(trayMsg{})]byte
	_ [unsafe.Sizeof(trayMsg{}) - 28]byte
	_ [20 - unsafe.Sizeof(iconInfo{})]byte
	_ [unsafe.Sizeof(iconInfo{}) - 20]byte
)
