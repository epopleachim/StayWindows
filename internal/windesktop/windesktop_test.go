package windesktop

import (
	"errors"
	"testing"

	"github.com/epopleachim/StayWindows/internal/place"
)

type recordedMove struct {
	id      string
	show    place.Show
	bounds  place.Bounds
	monitor string
}

type fakeBoundary struct {
	windows  []sysWindow
	monitors []sysMonitor
	moves    []recordedMove
	fail     map[string]error
}

func (f *fakeBoundary) Windows() []sysWindow   { return f.windows }
func (f *fakeBoundary) Monitors() []sysMonitor { return f.monitors }

func (f *fakeBoundary) Move(id string, show place.Show, bounds place.Bounds, monitor string) error {
	if err := f.fail[id]; err != nil {
		return err
	}
	f.moves = append(f.moves, recordedMove{id, show, bounds, monitor})
	return nil
}

func findWindow(windows []place.Window, id string) (place.Window, bool) {
	for _, w := range windows {
		if w.ID == id {
			return w, true
		}
	}
	return place.Window{}, false
}

// Windows maps every field of a live window to place.Window.
func TestWindowsMapsFields(t *testing.T) {
	b := &fakeBoundary{windows: []sysWindow{{
		ID: "0x10", Title: "Edit", Show: place.ShowMaximized,
		Bounds:        place.Bounds{X: 10, Y: 20, W: 800, H: 600},
		MonitorDevice: "A", DesktopKnown: true, OnCurrent: true,
	}}}
	got := New(b).Windows()
	if len(got) != 1 {
		t.Fatalf("windows = %d", len(got))
	}
	w := got[0]
	if w.ID != "0x10" || w.Title != "Edit" || w.Show != place.ShowMaximized ||
		w.Bounds != (place.Bounds{X: 10, Y: 20, W: 800, H: 600}) || w.Monitor != "A" {
		t.Fatalf("mapped window = %+v", w)
	}
}

// A window on the current desktop maps to a Desktop equal to Current() so place
// moves it; one on another desktop is Known but different so place leaves it;
// one whose desktop is unknown is not Known. This is what place.restore gates on.
func TestDesktopMappingIsFailSafe(t *testing.T) {
	b := &fakeBoundary{windows: []sysWindow{
		{ID: "on", DesktopKnown: true, OnCurrent: true},
		{ID: "off", DesktopKnown: true, OnCurrent: false},
		{ID: "unknown", DesktopKnown: false},
	}}
	a := New(b)
	current := a.Current()
	if !current.Known {
		t.Fatal("current desktop should be Known")
	}
	windows := a.Windows()
	on, ok := findWindow(windows, "on")
	if !ok || on.Desktop != current {
		t.Fatalf("on-current desktop = %+v, want %+v", on.Desktop, current)
	}
	off, ok := findWindow(windows, "off")
	if !ok || !off.Desktop.Known || off.Desktop == current {
		t.Fatalf("off-current desktop = %+v, want Known and != current", off.Desktop)
	}
	unknown, ok := findWindow(windows, "unknown")
	if !ok || unknown.Desktop.Known {
		t.Fatalf("unknown desktop = %+v, want Known=false", unknown.Desktop)
	}
}

// Elevation passes through: the boundary already folds "could not resolve" into
// Elevated=true, so place sees an elevated window an unelevated process skips.
func TestElevationPassesThrough(t *testing.T) {
	b := &fakeBoundary{windows: []sysWindow{
		{ID: "hi", Elevated: true},
		{ID: "lo", Elevated: false},
	}}
	windows := New(b).Windows()
	hi, _ := findWindow(windows, "hi")
	lo, _ := findWindow(windows, "lo")
	if !hi.Elevated || lo.Elevated {
		t.Fatalf("elevation hi=%t lo=%t", hi.Elevated, lo.Elevated)
	}
}

// Monitors maps the arrangement place.Session.Observe needs.
func TestMonitorsMapsArrangement(t *testing.T) {
	b := &fakeBoundary{monitors: []sysMonitor{
		{Device: "A", X: 0, Y: 0, W: 1920, H: 1080},
		{Device: "B", X: 1920, Y: 0, W: 1280, H: 800},
	}}
	got := New(b).Monitors()
	if len(got) != 2 {
		t.Fatalf("monitors = %d", len(got))
	}
	if got[0] != (place.Monitor{Device: "A", X: 0, Y: 0, W: 1920, H: 1080}) ||
		got[1] != (place.Monitor{Device: "B", X: 1920, Y: 0, W: 1280, H: 800}) {
		t.Fatalf("mapped monitors = %+v", got)
	}
}

// Move hands the request to the boundary unchanged.
func TestMoveCallsBoundary(t *testing.T) {
	b := &fakeBoundary{}
	want := recordedMove{"0x10", place.ShowNormal, place.Bounds{X: 1, Y: 2, W: 3, H: 4}, "A"}
	if err := New(b).Move(want.id, want.show, want.bounds, want.monitor); err != nil {
		t.Fatalf("move err = %v", err)
	}
	if len(b.moves) != 1 || b.moves[0] != want {
		t.Fatalf("recorded moves = %+v", b.moves)
	}
}

// A refused move returns the boundary's error and does not panic.
func TestMoveReturnsBoundaryError(t *testing.T) {
	b := &fakeBoundary{fail: map[string]error{"0x10": errors.New("refused")}}
	if err := New(b).Move("0x10", place.ShowNormal, place.Bounds{}, "A"); err == nil {
		t.Fatal("expected the boundary error")
	}
}
