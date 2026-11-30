// Package windesktop adapts the live Windows desktop to the place.Desktop
// interface. The real boundary calls golang.org/x/sys/windows (ADR 0003) and
// lives in a windows-tagged file; this file holds the OS-independent seam and
// the mapping from seam data to place types, so the adapter is testable against
// a fake boundary without calling Windows and without moving real windows.
//
// This file maps seam data to place types. Win32 calls live in the
// windows-tagged file and do not run under the fake-boundary tests.
package windesktop

import "github.com/epopleachim/StayWindows/internal/place"

// sysWindow is one live top-level window as the OS boundary reports it. The
// boundary resolves the fail-safe fields; no golang.org/x/sys/windows type
// crosses this seam.
type sysWindow struct {
	ID            string       // stable per-window id: the window handle, as text
	Title         string       // window title
	Show          place.Show   // normal, maximized, or minimized
	Bounds        place.Bounds // normal/restore rectangle in virtual-screen pixels
	MonitorDevice string       // device name of the monitor of largest overlap
	DesktopKnown  bool         // false when the virtual desktop could not be told
	OnCurrent     bool         // on the current virtual desktop (only when DesktopKnown)
	Elevated      bool         // elevated, or elevation could not be resolved (fail-safe true)
}

// sysMonitor is one display as the OS boundary reports it.
type sysMonitor struct {
	Device string
	X, Y   int
	W, H   int
}

// boundary is the seam over Win32. The real implementation calls
// golang.org/x/sys/windows; tests supply a fake. It returns only plain data.
type boundary interface {
	Windows() []sysWindow
	Monitors() []sysMonitor
	Move(id string, show place.Show, bounds place.Bounds, monitorDevice string) error
}

// Adapter implements place.Desktop against a boundary.
type Adapter struct {
	b boundary
}

// New wraps a boundary. cmd supplies the real Windows boundary; tests a fake.
func New(b boundary) *Adapter { return &Adapter{b: b} }

// Windows reports the live top-level windows as place.Window values. A window
// the boundary reports on the current virtual desktop maps to a Desktop equal
// to Current(), so place moves it; a window definitely on another desktop maps
// to a known but different Desktop, so place leaves it; a window whose desktop
// could not be told maps to Desktop{Known: false}.
func (a *Adapter) Windows() []place.Window {
	src := a.b.Windows()
	current := a.Current()
	out := make([]place.Window, len(src))
	for i, w := range src {
		out[i] = place.Window{
			ID: w.ID, Title: w.Title, Show: w.Show, Bounds: w.Bounds,
			Monitor: w.MonitorDevice, Desktop: mappedDesktop(w, current),
			Elevated: w.Elevated,
		}
	}
	return out
}

// Current reports the current virtual desktop. It is Known, and a window on the
// current desktop has a Desktop equal to it.
func (a *Adapter) Current() place.DesktopID {
	return place.DesktopID{Known: true, ID: desktopCurrent}
}

// Move asks the boundary to place one window. It returns the boundary's error
// and never panics on a refusal.
func (a *Adapter) Move(id string, show place.Show, bounds place.Bounds, monitor string) error {
	return a.b.Move(id, show, bounds, monitor)
}

// Monitors reports the current arrangement for place.Session.Observe. It is not
// part of place.Desktop; the monitor watcher in cmd uses it to build the
// arrangement to observe.
func (a *Adapter) Monitors() []place.Monitor {
	src := a.b.Monitors()
	out := make([]place.Monitor, len(src))
	for i, m := range src {
		out[i] = place.Monitor{Device: m.Device, X: m.X, Y: m.Y, W: m.W, H: m.H}
	}
	return out
}

const (
	desktopCurrent = "current"
	desktopOther   = "other"
)

func mappedDesktop(w sysWindow, current place.DesktopID) place.DesktopID {
	if !w.DesktopKnown {
		return place.DesktopID{}
	}
	if w.OnCurrent {
		return current
	}
	return place.DesktopID{Known: true, ID: desktopOther}
}
