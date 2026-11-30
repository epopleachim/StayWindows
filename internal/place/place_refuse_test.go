package place

import (
	"errors"
	"testing"
)

func TestClosedAndNewWindowsAreNotMoved(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	desktop.moves = nil
	desktop.windows = []Window{
		window("w9", "Edit", ShowNormal, Bounds{X: 4, Y: 5, W: 6, H: 7}, "A", false),
		window("w4", "Other", ShowNormal, Bounds{X: 8, Y: 9, W: 10, H: 11}, "A", false),
	}
	session.Observe(arrangementA(), desktop)
	if _, ok := desktop.find("w9"); ok {
		t.Fatal("moved the new window that reused a title")
	}
	if _, ok := desktop.find("w4"); ok {
		t.Fatal("moved a window that was never remembered")
	}
	if _, ok := session.Memory(arrangementA(), "w1"); ok {
		t.Fatal("closed window stayed in memory")
	}
}

func TestOtherDesktopAndUnknownDesktopStay(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	desktop.moves = nil
	desktop.windows[0].Desktop = DesktopID{Known: true, ID: "d2"}
	session.Observe(arrangementA(), desktop)
	if len(desktop.moves) != 0 {
		t.Fatal("moved a window on another desktop")
	}
	if desktop.Current() != (DesktopID{Known: true, ID: "d1"}) {
		t.Fatalf("desktop = %+v", desktop.Current())
	}
	session.Observe(arrangementB(), desktop)
	desktop.moves = nil
	desktop.windows[0].Desktop = DesktopID{}
	session.Observe(arrangementA(), desktop)
	if len(desktop.moves) != 0 {
		t.Fatal("moved a window whose desktop is unknown")
	}
}

func TestElevatedWindowFollowsProcess(t *testing.T) {
	windows := []Window{
		window("w1", "Admin", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", true),
		window("w5", "Edit", ShowNormal, Bounds{X: 30, Y: 40, W: 200, H: 200}, "A", false),
	}
	low := &fakeDesktop{current: here(), windows: append([]Window(nil), windows...)}
	session := New("session-user", false)
	session.Observe(arrangementA(), low)
	session.Observe(arrangementB(), low)
	low.moves = nil
	low.windows[0].Bounds = Bounds{X: 1, Y: 1, W: 2, H: 2}
	low.windows[1].Bounds = Bounds{X: 1, Y: 1, W: 2, H: 2}
	session.Observe(arrangementA(), low)
	if _, ok := low.find("w1"); ok {
		t.Fatal("unelevated process moved an elevated window")
	}
	if _, ok := low.find("w5"); !ok {
		t.Fatal("normal window was not moved")
	}
	highDesktop := &fakeDesktop{current: here(), windows: append([]Window(nil), windows...)}
	high := New("session-user", true)
	high.Observe(arrangementA(), highDesktop)
	high.Observe(arrangementB(), highDesktop)
	highDesktop.moves = nil
	high.Observe(arrangementA(), highDesktop)
	if _, ok := highDesktop.find("w1"); !ok {
		t.Fatal("elevated process left the elevated window")
	}
}

func TestOneRefusalDoesNotStopTheRest(t *testing.T) {
	desktop := &fakeDesktop{
		current: here(),
		fail:    map[string]error{"w1": errors.New("cannot move")},
		windows: []Window{
			window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
			window("w5", "Read", ShowNormal, Bounds{X: 30, Y: 40, W: 200, H: 200}, "A", false),
		},
	}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	desktop.moves = nil
	desktop.windows[0].Bounds = Bounds{X: 1, Y: 1, W: 2, H: 2}
	desktop.windows[1].Bounds = Bounds{X: 3, Y: 3, W: 4, H: 4}
	session.Observe(arrangementA(), desktop)
	if _, ok := desktop.find("w1"); ok {
		t.Fatal("recorded a move that the desktop refused")
	}
	if _, ok := desktop.find("w5"); !ok {
		t.Fatal("refusal stopped the other window")
	}
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 10, Y: 20, W: 800, H: 600})
}

func TestUnknownArrangementDoesNotMove(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "C", false),
	}}
	session := New("session-user", false)
	session.Observe([]Monitor{{Device: "C", X: 0, Y: 0, W: 800, H: 600}}, desktop)
	if len(desktop.moves) != 0 {
		t.Fatalf("moves = %d", len(desktop.moves))
	}
}

func TestOtherPrincipalChangesNothing(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("other", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	session.Resume()
	if len(desktop.moves) != 0 {
		t.Fatalf("moves = %d", len(desktop.moves))
	}
	if _, ok := session.Memory(arrangementA(), "w1"); ok {
		t.Fatal("other principal stored memory")
	}
}
