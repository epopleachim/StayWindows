//go:build windows

package windesktop

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	hkeyCurrentUser uintptr = 0x80000001
	regNotFound             = 2
	runSubKey               = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName            = "StayWindows"
)

var (
	advapi32          = windows.NewLazySystemDLL("advapi32.dll")
	procRegOpenKeyEx  = advapi32.NewProc("RegOpenKeyExW")
	procRegCloseKey   = advapi32.NewProc("RegCloseKey")
	procRegQueryValue = advapi32.NewProc("RegQueryValueExW")
	procRegSetValue   = advapi32.NewProc("RegSetValueExW")
	procRegDelete     = advapi32.NewProc("RegDeleteValueW")
)

// startupOn reports whether this user starts StayWindows at login.
// A missing value is off. A value that is not REG_SZ is off.
// Tests must not call this.
func startupOn() bool {
	value, err := queryRunValue()
	return err == nil && value != ""
}

// setStartup registers or removes the current executable for login start.
// Tests must not call this.
func setStartup(on bool) error {
	if !on {
		return deleteRunValue()
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	command, err := startupCommand(exe)
	if err != nil {
		return err
	}
	return setRunValue(command)
}

func openRunKey(access uintptr) (uintptr, error) {
	name, err := windows.UTF16PtrFromString(runSubKey)
	if err != nil {
		return 0, err
	}
	var key uintptr
	r, _, _ := procRegOpenKeyEx.Call(
		hkeyCurrentUser, uintptr(unsafe.Pointer(name)), 0, access, uintptr(unsafe.Pointer(&key)),
	)
	if r != 0 {
		return 0, fmt.Errorf("staywindows: open run key %d", r)
	}
	return key, nil
}

func closeRunKey(key uintptr) {
	if key != 0 {
		procRegCloseKey.Call(key)
	}
}

func queryRunValue() (string, error) {
	key, err := openRunKey(runKeyAccess(false))
	if err != nil {
		return "", err
	}
	defer closeRunKey(key)
	name, err := windows.UTF16PtrFromString(runValueName)
	if err != nil {
		return "", err
	}
	var kind, size uint32
	r, _, _ := procRegQueryValue.Call(
		key, uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&kind)), 0, uintptr(unsafe.Pointer(&size)),
	)
	if r == regNotFound || size == 0 {
		return "", nil
	}
	if r != 0 {
		return "", fmt.Errorf("staywindows: query run value %d", r)
	}
	if err := runValueKind(kind); err != nil {
		return "", err
	}
	buf := make([]uint16, size/2)
	if len(buf) == 0 {
		return "", nil
	}
	r, _, _ = procRegQueryValue.Call(
		key, uintptr(unsafe.Pointer(name)), 0,
		uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)),
	)
	if r != 0 {
		return "", fmt.Errorf("staywindows: read run value %d", r)
	}
	if err := runValueKind(kind); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buf), nil
}

func setRunValue(command string) error {
	key, err := openRunKey(runKeyAccess(true))
	if err != nil {
		return err
	}
	defer closeRunKey(key)
	name, err := windows.UTF16PtrFromString(runValueName)
	if err != nil {
		return err
	}
	data, err := windows.UTF16FromString(command)
	if err != nil {
		return err
	}
	r, _, _ := procRegSetValue.Call(
		key, uintptr(unsafe.Pointer(name)), 0, regSz,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2),
	)
	if r != 0 {
		return fmt.Errorf("staywindows: set run value %d", r)
	}
	return nil
}

func deleteRunValue() error {
	key, err := openRunKey(runKeyAccess(true))
	if err != nil {
		return err
	}
	defer closeRunKey(key)
	name, err := windows.UTF16PtrFromString(runValueName)
	if err != nil {
		return err
	}
	r, _, _ := procRegDelete.Call(key, uintptr(unsafe.Pointer(name)))
	if r != 0 && r != regNotFound {
		return fmt.Errorf("staywindows: delete run value %d", r)
	}
	return nil
}
