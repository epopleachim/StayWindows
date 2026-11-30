//go:build windows

package windesktop

import (
	"errors"

	"golang.org/x/sys/windows"
)

// sessionMutexName is local to this Windows session, so another login session
// can run its own tray.
const sessionMutexName = `Local\StayWindows`

// ClaimSession takes the tray name for this Windows session.
// The first process leaves its handle open until it exits. Tests must not call this.
func ClaimSession() (SessionClaim, error) {
	name, err := windows.UTF16PtrFromString(sessionMutexName)
	if err != nil {
		return decideSession(err, false), err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	already := errors.Is(err, windows.ERROR_ALREADY_EXISTS)
	if already && handle != 0 {
		_ = windows.CloseHandle(handle)
	}
	decision := decideSession(err, already)
	if decision == SessionFirst {
		// Leave handle open. Closing it would drop the name.
		return decision, nil
	}
	if decision == SessionBusy {
		return decision, nil
	}
	return decision, err
}
