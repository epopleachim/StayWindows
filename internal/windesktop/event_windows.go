//go:build windows

package windesktop

import (
	"golang.org/x/sys/windows"
)

const eventInformation = 4

// ReportRestored writes one Application event naming how many windows were put back.
// The source name is StayWindows. That source is not installed in the registry, so
// Event Viewer may add a line that the message template is missing; the insertion
// string still carries the count. A failed open is not cached, so a later restore
// tries again. A failure is returned and does not stop placement.
func ReportRestored(n int) error {
	if n <= 0 {
		return nil
	}
	handle, err := staySource()
	if err != nil {
		return err
	}
	text, err := windows.UTF16PtrFromString(restoredText(n))
	if err != nil {
		return err
	}
	return windows.ReportEvent(handle, eventInformation, 0, 1, 0, 1, 0, &text, nil)
}

var eventSources sourceCache

func staySource() (windows.Handle, error) {
	handle, err := eventSources.get(openStaySource)
	return windows.Handle(handle), err
}

func openStaySource() (uintptr, error) {
	name, err := windows.UTF16PtrFromString("StayWindows")
	if err != nil {
		return 0, err
	}
	handle, err := windows.RegisterEventSource(nil, name)
	if err != nil {
		return 0, err
	}
	return uintptr(handle), nil
}
