package main

import (
	"runtime"
	"time"

	"github.com/epopleachim/StayWindows/internal/app"
	"github.com/epopleachim/StayWindows/internal/place"
)

// desktopSource is the live desktop the placement loop reads and moves. The
// Windows adapter satisfies it; a fake satisfies it in tests.
type desktopSource interface {
	place.Desktop
	Monitors() []place.Monitor
}

type command int

const (
	cmdPause command = iota
	cmdResume
)

// controller wakes the placement loop after App.Apply has written the pause
// flag. It does not keep a copy of that flag. done is closed when the loop
// stops. A send after that returns instead of waiting on a channel nobody reads.
type controller struct {
	cmds chan command
	done chan struct{}
	app  *app.App
}

func (c *controller) pause() { c.send(cmdPause) }

func (c *controller) resume() { c.send(cmdResume) }

func (c *controller) send(cmd command) {
	select {
	case <-c.done:
	case c.cmds <- cmd:
	}
}

// countingSource counts successful moves so a restore can be logged.
type countingSource struct {
	desktopSource
	n int
}

func (c *countingSource) Move(id string, show place.Show, bounds place.Bounds, monitor string) error {
	err := c.desktopSource.Move(id, show, bounds, monitor)
	if err == nil {
		c.n++
	}
	return err
}

func (c *countingSource) take() int {
	n := c.n
	c.n = 0
	return n
}

// restoreLog records how many windows a restore put back.
type restoreLog interface {
	Restored(n int)
}

// placement owns one place.Session and the desktop it drives.
type placement struct {
	session *place.Session
	src     desktopSource
	log     restoreLog
}

// observe records the current arrangement and restores remembered windows when
// an arrangement returns. A restore of one or more windows is logged.
func (p *placement) observe() {
	p.session.Observe(p.src.Monitors(), p.src)
	p.report()
}

func (p *placement) report() {
	counted, ok := p.src.(*countingSource)
	if !ok || p.log == nil {
		return
	}
	if n := counted.take(); n > 0 {
		p.log.Restored(n)
	}
}

// run is the only caller of the desktop, so the session stays single-threaded
// and the adapter's virtual-desktop COM runs on one locked OS thread. It
// observes on every tick and applies pause and resume as they arrive, until
// done closes.
func (p *placement) run(every time.Duration, cmds <-chan command, done <-chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case c := <-cmds:
			if c == cmdPause {
				p.session.Pause()
			} else {
				p.session.Resume()
			}
			p.report()
		case <-ticker.C:
			p.observe()
		}
	}
}
