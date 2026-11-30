//go:build windows

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/epopleachim/StayWindows/internal/access"
	"github.com/epopleachim/StayWindows/internal/app"
	"github.com/epopleachim/StayWindows/internal/place"
	"github.com/epopleachim/StayWindows/internal/windesktop"
)

// startPlacement starts the window-restore loop when STAYWINDOWS_PLACEMENT=on.
// It is off by default, so the session process moves no windows unless asked.
// Elevated windows are left alone in this increment: the process is treated as
// unelevated for placement until self-elevation is wired.
func startPlacement(principalName string) (*controller, func()) {
	return startPlacementOn(principalName, os.Getenv("STAYWINDOWS_PLACEMENT") == "on")
}

// runTray stays up until the tray exits. Placement runs for that lifetime.
// A second process in this session leaves without a tray.
func runTray(principalName string) bool {
	claim, err := windesktop.ClaimSession()
	stay, code := acceptTray(claim)
	if !stay {
		if code != 0 {
			fmt.Fprintf(os.Stderr, "staywindows: single instance: %v\n", err)
			os.Exit(code)
		}
		fmt.Fprintln(os.Stderr, "staywindows: already running")
		return true
	}
	ctl, stop := startPlacementOn(principalName, true)
	if ctl == nil {
		return false
	}
	err = serveTray(ctl, os.Stdin, os.Stdout, principalName)
	if stop != nil {
		stop()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}

func startPlacementOn(principalName string, on bool) (*controller, func()) {
	if !on {
		return nil, nil
	}
	principal := access.Principal(principalName)
	if principal == "" {
		principal = access.SessionUser
	}
	flag := app.New()
	p := &placement{
		session: place.New(string(principal), false),
		src:     &countingSource{desktopSource: windesktop.NewWindows()},
		log:     eventLog{},
	}
	p.session.Follow(flag.Paused)
	cmds := make(chan command, 8)
	done := make(chan struct{})
	go p.run(time.Second, cmds, done)
	return &controller{cmds: cmds, done: done, app: flag}, func() { close(done) }
}

func platformTray(paused func() bool, act func(int)) error {
	return windesktop.RunTray(paused, act)
}

type eventLog struct{}

func (eventLog) Restored(n int) { _ = windesktop.ReportRestored(n) }
