package main

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/epopleachim/StayWindows/internal/access"
	"github.com/epopleachim/StayWindows/internal/app"
	"github.com/epopleachim/StayWindows/internal/place"
)

type fakeSource struct {
	windows  []place.Window
	current  place.DesktopID
	monitors []place.Monitor
	moves    []string
}

func (f *fakeSource) Windows() []place.Window   { return f.windows }
func (f *fakeSource) Current() place.DesktopID  { return f.current }
func (f *fakeSource) Monitors() []place.Monitor { return f.monitors }

func (f *fakeSource) Move(id string, _ place.Show, _ place.Bounds, _ string) error {
	f.moves = append(f.moves, id)
	return nil
}

func here() place.DesktopID { return place.DesktopID{Known: true, ID: "d1"} }

func monitorsA() []place.Monitor { return []place.Monitor{{Device: "A", W: 1920, H: 1080}} }
func monitorsB() []place.Monitor { return []place.Monitor{{Device: "B", W: 1280, H: 800}} }

func appWindow(id string, b place.Bounds) place.Window {
	return place.Window{ID: id, Desktop: here(), Bounds: b, Show: place.ShowNormal, Monitor: "A"}
}

// observe remembers the current arrangement and restores remembered windows when
// an arrangement returns, driving place through the adapter seam.
func TestPlacementRestoresOnReturn(t *testing.T) {
	src := &fakeSource{current: here(), monitors: monitorsA(),
		windows: []place.Window{appWindow("w1", place.Bounds{X: 10, Y: 20, W: 800, H: 600})}}
	p := &placement{session: place.New("session-user", false), src: src}
	p.observe() // remember A
	src.monitors = monitorsB()
	p.observe() // leave A for B
	src.monitors = monitorsA()
	src.windows[0].Bounds = place.Bounds{X: 1, Y: 1, W: 2, H: 2} // piled onto the return
	src.moves = nil
	p.observe() // A returns -> restore
	if len(src.moves) != 1 || src.moves[0] != "w1" {
		t.Fatalf("moves = %v", src.moves)
	}
}

// pause blocks the restore; resume applies it while the arrangement is current.
func TestPlacementPauseBlocksUntilResume(t *testing.T) {
	src := &fakeSource{current: here(), monitors: monitorsA(),
		windows: []place.Window{appWindow("w1", place.Bounds{X: 10, Y: 20, W: 800, H: 600})}}
	p := &placement{session: place.New("session-user", false), src: src}
	p.observe()
	src.monitors = monitorsB()
	p.observe()
	p.session.Pause()
	src.monitors = monitorsA()
	src.moves = nil
	p.observe() // A returns while paused -> no move
	if len(src.moves) != 0 {
		t.Fatalf("paused moves = %v", src.moves)
	}
	p.session.Resume()
	if len(src.moves) != 1 {
		t.Fatalf("resume moves = %v", src.moves)
	}
}

// run observes on its ticker, routes a command, and stops when done closes.
func TestPlacementRunStops(t *testing.T) {
	src := &fakeSource{current: here(), monitors: monitorsA()}
	p := &placement{session: place.New("session-user", false), src: src}
	cmds := make(chan command, 1)
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		p.run(5*time.Millisecond, cmds, done)
		close(stopped)
	}()
	cmds <- cmdPause
	close(done)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("run did not stop")
	}
}

type memoryLog struct {
	counts []int
}

func (m *memoryLog) Restored(n int) { m.counts = append(m.counts, n) }

// A return that moves windows records how many. Remembering and a paused return do not.
func TestPlacementLogsRestoreCount(t *testing.T) {
	raw := &fakeSource{current: here(), monitors: monitorsA(),
		windows: []place.Window{appWindow("w1", place.Bounds{X: 10, Y: 20, W: 800, H: 600})}}
	log := &memoryLog{}
	p := &placement{
		session: place.New("session-user", false),
		src:     &countingSource{desktopSource: raw},
		log:     log,
	}
	p.observe()
	raw.monitors = monitorsB()
	p.observe()
	raw.monitors = monitorsA()
	raw.windows[0].Bounds = place.Bounds{X: 1, Y: 1, W: 2, H: 2}
	p.observe()
	if len(log.counts) != 1 || log.counts[0] != 1 {
		t.Fatalf("logged = %v", log.counts)
	}
}

func TestTrayMenuPausesAndExits(t *testing.T) {
	flag := app.New()
	prev := trayUI
	trayUI = func(paused func() bool, act func(int)) error {
		act(trayPause)
		if !paused() || !flag.Paused() {
			t.Fatal("tray and status flag disagree after pause")
		}
		act(trayResume)
		if paused() || flag.Paused() {
			t.Fatal("tray and status flag disagree after resume")
		}
		return nil
	}
	t.Cleanup(func() { trayUI = prev })
	ctl := &controller{app: flag, cmds: make(chan command, 4)}
	var out strings.Builder
	if err := serveTray(ctl, strings.NewReader(""), &out, "session-user"); err != nil {
		t.Fatal(err)
	}
	if len(ctl.cmds) != 2 {
		t.Fatalf("commands = %d", len(ctl.cmds))
	}
	if !strings.Contains(out.String(), "ok pause paused=true") || !strings.Contains(out.String(), "ok resume paused=false") {
		t.Fatalf("out = %q", out.String())
	}
}

func TestPauseIsOneFlag(t *testing.T) {
	flag := app.New()
	src := &fakeSource{current: here(), monitors: monitorsA(),
		windows: []place.Window{appWindow("w1", place.Bounds{X: 10, Y: 20, W: 800, H: 600})}}
	session := place.New("session-user", false)
	session.Follow(flag.Paused)
	p := &placement{session: session, src: src}
	p.observe()
	src.monitors = monitorsB()
	p.observe()
	pause, err := access.Decide(access.SessionUser, "pause")
	if err != nil {
		t.Fatal(err)
	}
	if got := flag.Apply(pause); got.Line() != "ok pause paused=true" || !flag.Paused() {
		t.Fatalf("status %s paused %v", got.Line(), flag.Paused())
	}
	src.monitors = monitorsA()
	src.windows[0].Bounds = place.Bounds{X: 1, Y: 1, W: 2, H: 2}
	src.moves = nil
	p.observe()
	if len(src.moves) != 0 {
		t.Fatalf("moved while paused: %v", src.moves)
	}
	resume, err := access.Decide(access.SessionUser, "resume")
	if err != nil {
		t.Fatal(err)
	}
	if got := flag.Apply(resume); got.Line() != "ok resume paused=false" || flag.Paused() {
		t.Fatalf("status %s paused %v", got.Line(), flag.Paused())
	}
	p.session.Resume()
	if len(src.moves) != 1 || src.moves[0] != "w1" {
		t.Fatalf("resume moves = %v", src.moves)
	}
}

func TestRunReadsTheSamePauseFlag(t *testing.T) {
	ctl := &controller{app: app.New(), cmds: make(chan command, 1), done: make(chan struct{})}
	var out strings.Builder
	run(strings.NewReader("pause\nstatus\n"), &out, "session-user", ctl)
	if !ctl.app.Paused() {
		t.Fatal("stdin paused a different flag")
	}
	if !strings.Contains(out.String(), "ok pause paused=true") || !strings.Contains(out.String(), "ok status paused=true") {
		t.Fatalf("out %q", out.String())
	}
}

func TestCommandAfterStopDoesNotBlock(t *testing.T) {
	ctl := &controller{cmds: make(chan command), done: make(chan struct{})}
	close(ctl.done)
	finished := make(chan struct{})
	go func() {
		ctl.pause()
		ctl.resume()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("command blocked after stop")
	}
}

func TestCommandReachesPlacement(t *testing.T) {
	ctl := &controller{cmds: make(chan command, 1), done: make(chan struct{})}
	ctl.pause()
	if got := <-ctl.cmds; got != cmdPause {
		t.Fatalf("command %v", got)
	}
}

func TestRunReportsStdinError(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	t.Cleanup(func() { os.Stderr = old })
	code := run(failReader{io.ErrClosedPipe}, io.Discard, "", nil)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if code != 1 || !strings.Contains(string(body), io.ErrClosedPipe.Error()) {
		t.Fatalf("code %d stderr %q", code, body)
	}
}

func TestGateDropsLinesAfterStop(t *testing.T) {
	ctl := &controller{cmds: make(chan command), done: make(chan struct{})}
	close(ctl.done)
	var out strings.Builder
	gate := &sessionGate{
		session:   app.New(),
		out:       &out,
		principal: access.SessionUser,
		ctl:       ctl,
		stop:      make(chan struct{}),
	}
	close(gate.stop)
	finished := make(chan struct{})
	go func() {
		gate.read(strings.NewReader("pause\n"))
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("stdin read blocked after stop")
	}
	if strings.Contains(out.String(), "pause") {
		t.Fatalf("applied after stop: %q", out.String())
	}
}

type failReader struct{ err error }

func (f failReader) Read([]byte) (int, error) { return 0, f.err }

func TestTrayEnabledByDefault(t *testing.T) {
	if !trayEnabled("") || !trayEnabled("on") {
		t.Fatal("tray defaults on")
	}
	if trayEnabled("off") {
		t.Fatal("off disables the tray")
	}
}

func TestTrayOtherPrincipalChangesNothing(t *testing.T) {
	prev := trayUI
	trayUI = func(paused func() bool, act func(int)) error {
		act(trayPause)
		if paused() {
			t.Fatal("other principal paused")
		}
		return nil
	}
	t.Cleanup(func() { trayUI = prev })
	ctl := &controller{cmds: make(chan command, 4)}
	var out strings.Builder
	if err := serveTray(ctl, strings.NewReader(""), &out, "other"); err != nil {
		t.Fatal(err)
	}
	if len(ctl.cmds) != 0 {
		t.Fatalf("commands = %d", len(ctl.cmds))
	}
	if !strings.Contains(out.String(), "refused pause paused=false") {
		t.Fatalf("out = %q", out.String())
	}
}
