package main

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/epopleachim/StayWindows/internal/access"
	"github.com/epopleachim/StayWindows/internal/app"
	"github.com/epopleachim/StayWindows/internal/windesktop"
)

const (
	trayPause  = 1
	trayResume = 2
	trayExit   = 3
)

// trayEnabled reports whether this process should keep a tray icon.
// The tray is the default. STAYWINDOWS_TRAY=off selects session control only.
func trayEnabled(value string) bool {
	return value != "off"
}

// acceptTray reports whether this process may show the tray.
// A busy session leaves with code 0. Any other refusal leaves with code 1.
func acceptTray(claim windesktop.SessionClaim) (stay bool, code int) {
	if claim == windesktop.SessionFirst {
		return true, 0
	}
	if claim == windesktop.SessionBusy {
		return false, 0
	}
	return false, 1
}

// trayUI runs until the user exits. Tests replace it; Windows uses the real icon.
var trayUI = platformTray

// sessionGate serializes stdin and the tray menu onto one app session.
type sessionGate struct {
	mu        sync.Mutex
	session   *app.App
	out       io.Writer
	principal access.Principal
	ctl       *controller
	stop      chan struct{}
}

func (g *sessionGate) apply(line string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	applyLine(g.out, g.principal, g.session, g.ctl, line)
}

func (g *sessionGate) read(in io.Reader) {
	err := readLines(in, func(line string) bool {
		if g.stopped() {
			return false
		}
		g.apply(line)
		return true
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func (g *sessionGate) stopped() bool {
	select {
	case <-g.stop:
		return true
	default:
		return false
	}
}

// serveTray reads stdin until the tray exits, and keeps the process up until then.
// Menu pause and resume use the same decision as stdin, so status stays in step.
// A line that arrives after the tray returns is not applied.
func serveTray(ctl *controller, in io.Reader, out io.Writer, principalName string) error {
	principal := access.Principal(principalName)
	if principal == "" {
		principal = access.SessionUser
	}
	stop := make(chan struct{})
	gate := &sessionGate{session: sessionFor(ctl), out: out, principal: principal, ctl: ctl, stop: stop}
	go gate.read(in)
	err := trayUI(func() bool { return gate.session.Paused() }, func(id int) {
		switch id {
		case trayPause:
			gate.apply("pause")
		case trayResume:
			gate.apply("resume")
		}
	})
	close(stop)
	return err
}
