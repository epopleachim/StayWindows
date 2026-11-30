// Command staywindows is the session process for StayWindows.
//
// access: session-user
//
// It reads one action per line from stdin and writes one result per line
// to stdout. On Windows the tray is the default and restores windows until
// Exit. STAYWINDOWS_TRAY=off leaves session control only. STAYWINDOWS_PLACEMENT=on
// restores windows in that mode.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/epopleachim/StayWindows/internal/access"
	"github.com/epopleachim/StayWindows/internal/app"
	"github.com/epopleachim/StayWindows/internal/windesktop"
)

func main() {
	tray := trayEnabled(os.Getenv("STAYWINDOWS_TRAY"))
	windesktop.PrepareProcess(tray)
	principalName := os.Getenv("STAYWINDOWS_PRINCIPAL")
	if tray && runTray(principalName) {
		os.Exit(0)
	}
	ctl, stop := startPlacement(principalName)
	code := run(os.Stdin, os.Stdout, principalName, ctl)
	if stop != nil {
		stop()
	}
	os.Exit(code)
}

func run(in io.Reader, out io.Writer, principalName string, ctl *controller) int {
	principal := access.Principal(principalName)
	if principal == "" {
		principal = access.SessionUser
	}
	session := sessionFor(ctl)
	err := readLines(in, func(line string) bool {
		applyLine(out, principal, session, ctl, line)
		return true
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// readLines applies each complete line. A false yield stops the scan.
// The caller reports a non-nil error from the reader.
func readLines(in io.Reader, yield func(string) bool) error {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		if !yield(scanner.Text()) {
			return scanner.Err()
		}
	}
	return scanner.Err()
}

// sessionFor returns the pause flag the controller already shares, or a new one.
func sessionFor(ctl *controller) *app.App {
	if ctl != nil && ctl.app != nil {
		return ctl.app
	}
	return app.New()
}

// applyLine is the only stdin and tray path into the session flag and the placement loop.
func applyLine(out io.Writer, principal access.Principal, session *app.App, ctl *controller, line string) {
	decision, err := access.Decide(principal, line)
	if err != nil {
		fmt.Fprintln(out, "rejected parse")
		return
	}
	fmt.Fprintln(out, session.Apply(decision).Line())
	if ctl == nil || !decision.Allowed() {
		return
	}
	switch decision.Action() {
	case access.ActionPause:
		ctl.pause()
	case access.ActionResume:
		ctl.resume()
	}
}
