//go:build windows && (amd64 || arm64)

package windesktop

import "unsafe"

// 64-bit Win32 sizes. A mismatch means a field width or alignment changed,
// and the tray or icon call would pass a struct of the wrong size.
var (
	_ [976 - unsafe.Sizeof(notifyIconData{})]byte
	_ [unsafe.Sizeof(notifyIconData{}) - 976]byte
	_ [80 - unsafe.Sizeof(wndClassEx{})]byte
	_ [unsafe.Sizeof(wndClassEx{}) - 80]byte
	_ [48 - unsafe.Sizeof(trayMsg{})]byte
	_ [unsafe.Sizeof(trayMsg{}) - 48]byte
	_ [32 - unsafe.Sizeof(iconInfo{})]byte
	_ [unsafe.Sizeof(iconInfo{}) - 32]byte
)
