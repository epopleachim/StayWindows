package windesktop

import (
	"fmt"

	"github.com/epopleachim/StayWindows/internal/place"
)

// rect is an exclusive-edge pixel rectangle, the shape Win32 uses for placement.
type rect struct {
	Left, Top, Right, Bottom int
}

// workMonitor is one display in virtual-screen pixels. Work is the area not
// covered by that monitor's taskbar. The inset is Work origin minus the
// monitor origin, and it belongs to this monitor alone.
type workMonitor struct {
	Device                     string
	X, Y, W, H                 int
	WorkX, WorkY, WorkW, WorkH int
}

func (m workMonitor) inset() (int, int) { return m.WorkX - m.X, m.WorkY - m.Y }

func (m workMonitor) full() rect {
	return rect{Left: m.X, Top: m.Y, Right: m.X + m.W, Bottom: m.Y + m.H}
}

// screenFromWorkspace converts a GetWindowPlacement rcNormalPosition into
// virtual-screen pixels. The shift is the taskbar inset of the monitor that
// contains the rectangle.
func screenFromWorkspace(rc rect, monitors []workMonitor) place.Bounds {
	ox, oy := insetOf(rc, monitors)
	return place.Bounds{
		X: rc.Left + ox, Y: rc.Top + oy,
		W: rc.Right - rc.Left, H: rc.Bottom - rc.Top,
	}
}

// workspaceFromScreen converts virtual-screen pixels into rcNormalPosition.
func workspaceFromScreen(b place.Bounds, monitors []workMonitor) rect {
	rc := rect{Left: b.X, Top: b.Y, Right: b.X + b.W, Bottom: b.Y + b.H}
	ox, oy := insetOf(rc, monitors)
	return rect{Left: rc.Left - ox, Top: rc.Top - oy, Right: rc.Right - ox, Bottom: rc.Bottom - oy}
}

func insetOf(rc rect, monitors []workMonitor) (int, int) {
	m, ok := monitorFor(rc, monitors)
	if !ok {
		return 0, 0
	}
	return m.inset()
}

func monitorFor(rc rect, monitors []workMonitor) (workMonitor, bool) {
	best, area := largestOverlap(rc, monitors)
	if area > 0 {
		return best, true
	}
	return nearestMonitor(rc, monitors)
}

func largestOverlap(rc rect, monitors []workMonitor) (workMonitor, int) {
	var best workMonitor
	area := 0
	for _, m := range monitors {
		if a := overlapArea(rc, m.full()); a > area {
			area = a
			best = m
		}
	}
	return best, area
}

func nearestMonitor(rc rect, monitors []workMonitor) (workMonitor, bool) {
	if len(monitors) == 0 {
		return workMonitor{}, false
	}
	best := monitors[0]
	bestD := rectDistance(rc, best.full())
	for _, m := range monitors[1:] {
		if d := rectDistance(rc, m.full()); d < bestD {
			bestD = d
			best = m
		}
	}
	return best, true
}

func overlapArea(a, b rect) int {
	w := min(a.Right, b.Right) - max(a.Left, b.Left)
	h := min(a.Bottom, b.Bottom) - max(a.Top, b.Top)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

func rectDistance(a, b rect) int {
	dx := axisGap(a.Left, a.Right, b.Left, b.Right)
	dy := axisGap(a.Top, a.Bottom, b.Top, b.Bottom)
	return dx*dx + dy*dy
}

func axisGap(a0, a1, b0, b1 int) int {
	if a1 < b0 {
		return b0 - a1
	}
	if b1 < a0 {
		return a0 - b1
	}
	return 0
}

// movePlan is one restore expressed in both coordinate systems. workspace goes
// to SetWindowPlacement. screen goes to SetWindowPos, and only for a normal
// window. parkAt is the full monitor rectangle, used to park a maximized window.
type movePlan struct {
	workspace rect
	screen    place.Bounds
	position  bool
	park      bool
	parkAt    place.Bounds
}

func planMove(show place.Show, bounds place.Bounds, device string, monitors []workMonitor) (movePlan, error) {
	normal := bounds
	var plan movePlan
	if show == place.ShowMaximized {
		mon, ok := findWork(device, monitors)
		if !ok {
			return movePlan{}, fmt.Errorf("monitor %s", device)
		}
		full := place.Bounds{X: mon.X, Y: mon.Y, W: mon.W, H: mon.H}
		if !overlapsFrame(mon, bounds) {
			normal = full
		}
		plan.park = true
		plan.parkAt = full
	}
	plan.workspace = workspaceFromScreen(normal, monitors)
	plan.screen = bounds
	plan.position = show == place.ShowNormal
	return plan, nil
}

func findWork(device string, monitors []workMonitor) (workMonitor, bool) {
	for _, m := range monitors {
		if m.Device == device {
			return m, true
		}
	}
	return workMonitor{}, false
}

func overlapsFrame(m workMonitor, b place.Bounds) bool {
	if b.W <= 0 || b.H <= 0 {
		return false
	}
	return b.X < m.X+m.W && b.X+b.W > m.X && b.Y < m.Y+m.H && b.Y+b.H > m.Y
}
