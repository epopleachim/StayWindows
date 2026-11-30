package windesktop

import (
	"testing"

	"github.com/epopleachim/StayWindows/internal/place"
)

func TestSecondaryTaskbarUsesThatMonitorInset(t *testing.T) {
	monitors := []workMonitor{
		{Device: `\\.\DISPLAY1`, X: 0, Y: 0, W: 1920, H: 1080, WorkX: 0, WorkY: 0, WorkW: 1920, WorkH: 1040},
		{Device: `\\.\DISPLAY2`, X: 1920, Y: 0, W: 1920, H: 1080, WorkX: 1920, WorkY: 40, WorkW: 1920, WorkH: 1040},
	}
	workspace := rect{Left: 2000, Top: 100, Right: 2800, Bottom: 700}
	got := screenFromWorkspace(workspace, monitors)
	want := place.Bounds{X: 2000, Y: 140, W: 800, H: 600}
	if got != want {
		t.Fatalf("screen %v, want %v", got, want)
	}
	if back := workspaceFromScreen(want, monitors); back != workspace {
		t.Fatalf("workspace %v, want %v", back, workspace)
	}
}

func TestPrimaryTaskbarDoesNotShiftOtherMonitors(t *testing.T) {
	monitors := []workMonitor{
		{Device: `\\.\DISPLAY1`, X: 0, Y: 0, W: 1920, H: 1080, WorkX: 60, WorkY: 0, WorkW: 1860, WorkH: 1080},
		{Device: `\\.\DISPLAY2`, X: 1920, Y: 0, W: 1920, H: 1080, WorkX: 1920, WorkY: 0, WorkW: 1920, WorkH: 1080},
	}
	secondary := rect{Left: 2100, Top: 80, Right: 2900, Bottom: 680}
	if got, want := screenFromWorkspace(secondary, monitors), (place.Bounds{X: 2100, Y: 80, W: 800, H: 600}); got != want {
		t.Fatalf("secondary screen %v, want %v", got, want)
	}
	primary := rect{Left: 100, Top: 80, Right: 900, Bottom: 680}
	if got, want := screenFromWorkspace(primary, monitors), (place.Bounds{X: 160, Y: 80, W: 800, H: 600}); got != want {
		t.Fatalf("primary screen %v, want %v", got, want)
	}
}

func TestNormalMoveKeepsScreenPosition(t *testing.T) {
	monitors := []workMonitor{
		{Device: `\\.\DISPLAY1`, X: 0, Y: 0, W: 1920, H: 1080, WorkX: 0, WorkY: 0, WorkW: 1920, WorkH: 1040},
		{Device: `\\.\DISPLAY2`, X: 1920, Y: 0, W: 1920, H: 1080, WorkX: 1920, WorkY: 48, WorkW: 1920, WorkH: 1032},
	}
	bounds := place.Bounds{X: 2000, Y: 140, W: 800, H: 600}
	got, err := planMove(place.ShowNormal, bounds, `\\.\DISPLAY2`, monitors)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if !got.position || got.park || got.screen != bounds {
		t.Fatalf("position plan %+v", got)
	}
	want := rect{Left: 2000, Top: 92, Right: 2800, Bottom: 692}
	if got.workspace != want {
		t.Fatalf("workspace %v, want %v", got.workspace, want)
	}
}

func TestMinimizedMoveSetsWorkspaceOnly(t *testing.T) {
	monitors := []workMonitor{
		{Device: `\\.\DISPLAY1`, X: 0, Y: 0, W: 1280, H: 720, WorkX: 0, WorkY: 30, WorkW: 1280, WorkH: 690},
	}
	bounds := place.Bounds{X: 40, Y: 70, W: 500, H: 400}
	got, err := planMove(place.ShowMinimized, bounds, `\\.\DISPLAY1`, monitors)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	if got.position || got.park {
		t.Fatalf("minimized still moves on screen: %+v", got)
	}
	want := rect{Left: 40, Top: 40, Right: 540, Bottom: 440}
	if got.workspace != want {
		t.Fatalf("workspace %v, want %v", got.workspace, want)
	}
}

func TestMaximizedMoveParksOnFullMonitor(t *testing.T) {
	monitors := []workMonitor{
		{Device: `\\.\DISPLAY1`, X: 0, Y: 0, W: 1920, H: 1080, WorkX: 0, WorkY: 0, WorkW: 1920, WorkH: 1040},
		{Device: `\\.\DISPLAY2`, X: 1920, Y: 0, W: 1920, H: 1080, WorkX: 1960, WorkY: 0, WorkW: 1880, WorkH: 1080},
	}
	bounds := place.Bounds{X: 2000, Y: 100, W: 800, H: 600}
	got, err := planMove(place.ShowMaximized, bounds, `\\.\DISPLAY2`, monitors)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	full := place.Bounds{X: 1920, Y: 0, W: 1920, H: 1080}
	if got.position || !got.park || got.parkAt != full {
		t.Fatalf("park %+v", got)
	}
	want := rect{Left: 1960, Top: 100, Right: 2760, Bottom: 700}
	if got.workspace != want {
		t.Fatalf("workspace %v, want %v", got.workspace, want)
	}
	off, err := planMove(place.ShowMaximized, place.Bounds{X: 10, Y: 10, W: 100, H: 100}, `\\.\DISPLAY2`, monitors)
	if err != nil {
		t.Fatalf("off monitor: %v", err)
	}
	if off.workspace != (rect{Left: 1880, Top: 0, Right: 3800, Bottom: 1080}) {
		t.Fatalf("fallback workspace %v", off.workspace)
	}
	if _, err = planMove(place.ShowMaximized, bounds, `\\.\DISPLAY9`, monitors); err == nil {
		t.Fatal("missing monitor was accepted")
	}
}
