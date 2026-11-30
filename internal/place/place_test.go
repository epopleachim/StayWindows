package place

import "testing"

type recordedMove struct {
	id      string
	show    Show
	bounds  Bounds
	monitor string
}

type fakeDesktop struct {
	windows []Window
	current DesktopID
	moves   []recordedMove
	fail    map[string]error
}

func (f *fakeDesktop) Windows() []Window { return f.windows }

func (f *fakeDesktop) Current() DesktopID { return f.current }

func (f *fakeDesktop) Move(id string, show Show, bounds Bounds, monitor string) error {
	if err := f.fail[id]; err != nil {
		return err
	}
	f.moves = append(f.moves, recordedMove{id: id, show: show, bounds: bounds, monitor: monitor})
	return nil
}

func (f *fakeDesktop) find(id string) (recordedMove, bool) {
	for _, move := range f.moves {
		if move.id == id {
			return move, true
		}
	}
	return recordedMove{}, false
}

func arrangementA() []Monitor {
	return []Monitor{{Device: "A", X: 0, Y: 0, W: 1920, H: 1080}}
}

func arrangementB() []Monitor {
	return []Monitor{{Device: "B", X: 0, Y: 0, W: 1280, H: 800}}
}

func here() DesktopID { return DesktopID{Known: true, ID: "d1"} }

func window(id, title string, show Show, bounds Bounds, monitor string, elevated bool) Window {
	return Window{
		ID: id, Title: title, Desktop: here(), Elevated: elevated,
		Show: show, Bounds: bounds, Monitor: monitor,
	}
}

func requireMemory(t *testing.T, session *Session, monitors []Monitor, id string, bounds Bounds) {
	t.Helper()
	got, ok := session.Memory(monitors, id)
	if !ok || got.Bounds != bounds {
		t.Fatalf("memory %s = %+v ok=%t", id, got.Bounds, ok)
	}
}

func TestRememberDoesNotMove(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 10, Y: 20, W: 800, H: 600})
	if len(desktop.moves) != 0 {
		t.Fatalf("moves = %d", len(desktop.moves))
	}
}

func TestLeavingKeepsPriorArrangement(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	desktop.windows[0].Bounds = Bounds{X: 0, Y: 0, W: 1280, H: 800}
	session.Observe(arrangementB(), desktop)
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 10, Y: 20, W: 800, H: 600})
	requireMemory(t, session, arrangementB(), "w1", Bounds{X: 0, Y: 0, W: 1280, H: 800})
}

func TestReturnRestoresRememberedWindows(t *testing.T) {
	original := []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
		window("w2", "Read", ShowMaximized, Bounds{}, "A", false),
		window("w3", "Mail", ShowMinimized, Bounds{X: 30, Y: 40, W: 200, H: 200}, "A", false),
	}
	desktop := &fakeDesktop{current: here(), windows: append([]Window(nil), original...)}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	desktop.moves = nil
	desktop.windows = []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 1, Y: 1, W: 100, H: 100}, "A", false),
		window("w2", "Read", ShowNormal, Bounds{X: 1, Y: 1, W: 100, H: 100}, "A", false),
		window("w3", "Mail", ShowNormal, Bounds{X: 1, Y: 1, W: 100, H: 100}, "A", false),
	}
	session.Observe(arrangementA(), desktop)
	normal, ok := desktop.find("w1")
	if !ok || normal.show != ShowNormal || normal.bounds != (Bounds{X: 10, Y: 20, W: 800, H: 600}) {
		t.Fatalf("w1 move = %+v ok=%t", normal, ok)
	}
	max, ok := desktop.find("w2")
	if !ok || max.show != ShowMaximized || max.monitor != "A" {
		t.Fatalf("w2 move = %+v ok=%t", max, ok)
	}
	min, ok := desktop.find("w3")
	if !ok || min.show != ShowMinimized || min.bounds != (Bounds{X: 30, Y: 40, W: 200, H: 200}) {
		t.Fatalf("w3 move = %+v ok=%t", min, ok)
	}
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 10, Y: 20, W: 800, H: 600})
}

func TestPausedReturnRestoresOnResume(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Observe(arrangementB(), desktop)
	session.Pause()
	desktop.moves = nil
	desktop.windows[0].Bounds = Bounds{X: 1, Y: 1, W: 100, H: 100}
	session.Observe(arrangementA(), desktop)
	if len(desktop.moves) != 0 {
		t.Fatalf("paused moves = %d", len(desktop.moves))
	}
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 10, Y: 20, W: 800, H: 600})
	session.Resume()
	got, ok := desktop.find("w1")
	if !ok || got.bounds != (Bounds{X: 10, Y: 20, W: 800, H: 600}) {
		t.Fatalf("resume move = %+v ok=%t", got, ok)
	}
}

func TestLaterObservationUpdatesMemoryWhilePaused(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	session.Pause()
	desktop.windows[0].Bounds = Bounds{X: 50, Y: 60, W: 900, H: 700}
	session.Observe(arrangementA(), desktop)
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 50, Y: 60, W: 900, H: 700})
	if len(desktop.moves) != 0 {
		t.Fatalf("moves = %d", len(desktop.moves))
	}
}

func TestLaterObservationUpdatesMemoryWhileCurrent(t *testing.T) {
	desktop := &fakeDesktop{current: here(), windows: []Window{
		window("w1", "Edit", ShowNormal, Bounds{X: 10, Y: 20, W: 800, H: 600}, "A", false),
	}}
	session := New("session-user", false)
	session.Observe(arrangementA(), desktop)
	desktop.windows[0].Bounds = Bounds{X: 50, Y: 60, W: 900, H: 700}
	session.Observe(arrangementA(), desktop)
	requireMemory(t, session, arrangementA(), "w1", Bounds{X: 50, Y: 60, W: 900, H: 700})
	if len(desktop.moves) != 0 {
		t.Fatalf("moves = %d", len(desktop.moves))
	}
}
