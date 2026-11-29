// Package app holds the session flag. It changes that flag only for an
// allowed decision from package access.
package app

import (
	"fmt"

	"github.com/epopleachim/StayWindows/internal/access"
)

// App is the in-memory session. It does not move windows.
type App struct {
	paused bool
}

// New returns a running, unpaused session.
func New() *App {
	return &App{}
}

// Paused reports the flag. Tests use it to show a refusal left the flag alone.
func (a *App) Paused() bool { return a.paused }

// Result is one response line.
type Result struct {
	Kind   string
	Action string
	Paused bool
}

// Line is the stable text protocol.
func (r Result) Line() string {
	return fmt.Sprintf("%s %s paused=%t", r.Kind, r.Action, r.Paused)
}

// Apply carries out an allowed decision. A refused decision returns the
// current flag and does not write it.
func (a *App) Apply(d access.Decision) Result {
	action := string(d.Action())
	if !d.Allowed() {
		return Result{Kind: "refused", Action: action, Paused: a.paused}
	}
	switch d.Action() {
	case access.ActionPause:
		a.paused = true
	case access.ActionResume:
		a.paused = false
	case access.ActionStatus:
		return Result{Kind: "ok", Action: action, Paused: a.paused}
	default:
		return Result{Kind: "refused", Action: action, Paused: a.paused}
	}
	return Result{Kind: "ok", Action: action, Paused: a.paused}
}
