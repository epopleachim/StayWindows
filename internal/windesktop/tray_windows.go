//go:build windows

package windesktop

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	nimAdd                 = 0
	nimDelete              = 2
	nimSetVersion          = 4
	nifMessage             = 0x1
	nifIcon                = 0x2
	nifTip                 = 0x4
	nifShowTip             = 0x80
	trayCallbackMsg        = 0x8001
	wmShowTrayMenu  uint32 = 0x8002
	notifyVersion4         = 4
	wmDestroy       uint32 = 0x0002
	wmNull          uint32 = 0x0000
	wmContextMenu   uint32 = 0x007B
	wmLButtonUp     uint32 = 0x0202
	wmRButtonUp     uint32 = 0x0205
	ninSelect       uint32 = 0x0400
	ninKeySelect    uint32 = 0x0401
	mfString               = 0
	mfGrayed               = 1
	mfChecked              = 0x8
	mfSeparator            = 0x800
	tpmReturnCmd           = 0x100
	tpmNoNotify            = 0x80
	tpmBottomAlign         = 0x20
)

var (
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procShellNotify      = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessage      = user32.NewProc("PostMessageW")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procAppendMenu       = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
)

// notifyIconData matches NOTIFYICONDATAW, including the version-4 tail.
// Pointer fields follow the process, and winlayout_*.go locks the ABI size.
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	TimeoutVersion  uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	Guid            windows.GUID
	BalloonIcon     uintptr
}

// wndClassEx matches WNDCLASSEXW. Pointer fields follow the process.
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

// trayMsg matches MSG. Pointer fields follow the process.
type trayMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	X       int32
	Y       int32
}

// One icon for this process. The message callback reads these.
var (
	trayMenuPaused func() bool
	trayMenuAct    func(int)
	trayProc       uintptr
	trayMenuOpen   bool
)

// RunTray shows the StayWindows icon until the menu exits. It does not move windows.
// Callers start placement separately. Tests must not call this.
func RunTray(paused func() bool, act func(int)) error {
	if paused == nil || act == nil {
		return fmt.Errorf("staywindows tray: missing handler")
	}
	trayMenuPaused = paused
	trayMenuAct = act
	defer clearTrayHandlers()
	icon, err := trayIcon()
	if err != nil {
		return err
	}
	defer procDestroyIcon.Call(uintptr(icon))
	hwnd, err := openTrayWindow()
	if err != nil {
		return err
	}
	defer procDestroyWindow.Call(hwnd)
	if err = addTrayIcon(hwnd, uintptr(icon)); err != nil {
		return err
	}
	defer removeTrayIcon(hwnd)
	return pumpTray()
}

func clearTrayHandlers() {
	trayMenuPaused = nil
	trayMenuAct = nil
}

func openTrayWindow() (uintptr, error) {
	class, err := windows.UTF16PtrFromString("StayWindowsTray")
	if err != nil {
		return 0, err
	}
	title, err := windows.UTF16PtrFromString("StayWindows")
	if err != nil {
		return 0, err
	}
	inst := moduleInstance()
	wc := wndClassEx{
		Size: uint32(unsafe.Sizeof(wndClassEx{})), Style: 0, WndProc: trayCallback(),
		ClsExtra: 0, WndExtra: 0, Instance: inst, Icon: 0, Cursor: 0, Background: 0,
		MenuName: nil, ClassName: class, IconSm: 0,
	}
	atom, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 && callErr != windows.ERROR_CLASS_ALREADY_EXISTS {
		return 0, winCall(0, 0, callErr)
	}
	hwnd, _, callErr := procCreateWindowEx.Call(
		0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, inst, 0,
	)
	if hwnd == 0 {
		return 0, winCall(0, 0, callErr)
	}
	return hwnd, nil
}

func moduleInstance() uintptr {
	h, _, _ := procGetModuleHandle.Call(0)
	return h
}

func trayCallback() uintptr {
	if trayProc == 0 {
		trayProc = windows.NewCallback(trayWndProc)
	}
	return trayProc
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch uint32(msg) {
	case trayCallbackMsg:
		// Show the menu after this shell callback returns. Opening it here
		// lets the same click dismiss the menu before it is visible.
		if menuClick(lParam) {
			procPostMessage.Call(hwnd, uintptr(wmShowTrayMenu), 0, 0)
		}
		return 0
	case wmShowTrayMenu:
		showTrayMenu(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

func menuClick(lParam uintptr) bool {
	ev := uint32(lParam) & 0xFFFF
	return ev == wmContextMenu || ev == wmRButtonUp || ev == wmLButtonUp || ev == ninSelect || ev == ninKeySelect
}

func showTrayMenu(hwnd uintptr) {
	if trayMenuOpen {
		return
	}
	trayMenuOpen = true
	defer func() { trayMenuOpen = false }()
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	paused := trayIsPaused()
	appendTrayItem(menu, TrayPause, "Pause", paused, false)
	appendTrayItem(menu, TrayResume, "Resume", !paused, false)
	procAppendMenu.Call(menu, mfSeparator, 0, 0)
	appendTrayItem(menu, TrayStartup, "Start on login", false, startupOn())
	procAppendMenu.Call(menu, mfSeparator, 0, 0)
	appendTrayItem(menu, TrayExit, "Exit", false, false)
	procSetForeground.Call(hwnd)
	x, y := cursorPos()
	cmd, _, _ := procTrackPopupMenu.Call(
		menu, tpmReturnCmd|tpmNoNotify|tpmBottomAlign,
		uintptr(x), uintptr(y), 0, hwnd, 0,
	)
	procPostMessage.Call(hwnd, uintptr(wmNull), 0, 0)
	dispatchTrayCmd(int(cmd))
}

func trayIsPaused() bool {
	if trayMenuPaused == nil {
		return false
	}
	return trayMenuPaused()
}

func appendTrayItem(menu uintptr, id int, label string, gray, checked bool) {
	flags := uintptr(mfString)
	if gray {
		flags |= mfGrayed
	}
	if checked {
		flags |= mfChecked
	}
	text, err := windows.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	procAppendMenu.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(text)))
}

func cursorPos() (int32, int32) {
	var pt winPoint
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func dispatchTrayCmd(cmd int) {
	if cmd == 0 {
		return
	}
	if cmd == TrayExit {
		procPostQuitMessage.Call(0)
		return
	}
	if cmd == TrayStartup {
		_ = setStartup(!startupOn())
		return
	}
	if trayMenuAct == nil {
		return
	}
	go trayMenuAct(cmd)
}

func addTrayIcon(hwnd, icon uintptr) error {
	data := trayNotify(hwnd, icon)
	if !shellNotify(nimAdd, &data) {
		return fmt.Errorf("staywindows: Shell_NotifyIcon add failed")
	}
	data.TimeoutVersion = notifyVersion4
	if !shellNotify(nimSetVersion, &data) {
		removeTrayIcon(hwnd)
		return fmt.Errorf("staywindows: Shell_NotifyIcon version failed")
	}
	return nil
}

func removeTrayIcon(hwnd uintptr) {
	data := trayNotify(hwnd, 0)
	shellNotify(nimDelete, &data)
}

func trayNotify(hwnd, icon uintptr) notifyIconData {
	data := notifyIconData{
		Size: uint32(unsafe.Sizeof(notifyIconData{})), Hwnd: hwnd, ID: 1,
		Flags: nifMessage | nifIcon | nifTip | nifShowTip, CallbackMessage: trayCallbackMsg,
		Icon: icon, State: 0, StateMask: 0, TimeoutVersion: 0, InfoFlags: 0,
		Guid: windows.GUID{}, BalloonIcon: 0,
	}
	tip, err := windows.UTF16FromString("StayWindows")
	if err == nil {
		copy(data.Tip[:], tip)
	}
	data.Info[0] = 0
	data.InfoTitle[0] = 0
	return data
}

func shellNotify(msg uintptr, data *notifyIconData) bool {
	r, _, _ := procShellNotify.Call(msg, uintptr(unsafe.Pointer(data)))
	return r != 0
}

func pumpTray() error {
	var msg trayMsg
	for {
		r, _, callErr := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) == 0 {
			return nil
		}
		if int32(r) < 0 {
			return winCall(0, 0, callErr)
		}
		useTrayMsg(msg)
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// useTrayMsg names every MSG field so the Win32 layout stays referenced.
func useTrayMsg(m trayMsg) {
	_ = m.Hwnd
	_ = m.Message
	_ = m.WParam
	_ = m.LParam
	_ = m.Time
	_ = m.X
	_ = m.Y
}
