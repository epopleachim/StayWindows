// Package app holds the session flag. It changes that flag only for an
// allowed decision from package access.
package app

import (
	"fmt"
	"sync/atomic"

	"github.com/epopleachim/StayWindows/internal/access"
)

// App is the in-memory session. It does not move windows.
// The pause flag is the one readers in other goroutines consult.
type App struct {
	paused atomic.Bool
}

// New returns a running, unpaused session.
func New() *App {
	return &App{}
}

// Paused reports the flag. Tests use it to show a refusal left the flag alone.
// Tray and placement may call it while Apply runs.
func (a *App) Paused() bool { return a.paused.Load() }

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
		return Result{Kind: "refused", Action: action, Paused: a.Paused()}
	}
	switch d.Action() {
	case access.ActionPause:
		a.paused.Store(true)
	case access.ActionResume:
		a.paused.Store(false)
	case access.ActionStatus:
		return Result{Kind: "ok", Action: action, Paused: a.Paused()}
	default:
		return Result{Kind: "refused", Action: action, Paused: a.Paused()}
	}
	return Result{Kind: "ok", Action: action, Paused: a.Paused()}
}
