// Package place remembers window positions per monitor arrangement and
// decides which windows move when an arrangement returns. It does not call
// Windows. A substitute desktop records the moves.
package place

import (
	"fmt"
	"sort"
	"strings"

	"github.com/epopleachim/StayWindows/internal/access"
)

// Show is how a window was last seen on an arrangement.
type Show int

const (
	// ShowNormal is a restored window.
	ShowNormal Show = iota
	// ShowMaximized fills the monitor named on the window.
	ShowMaximized
	// ShowMinimized stays minimized. Bounds is the restore rectangle.
	ShowMinimized
)

// Monitor is one display in virtual-screen pixels.
type Monitor struct {
	Device string
	X, Y   int
	W, H   int
}

// Bounds is a window rectangle in virtual-screen pixels.
type Bounds struct{ X, Y, W, H int }

// DesktopID names a virtual desktop. Known is false when the desktop cannot be told.
type DesktopID struct {
	Known bool
	ID    string
}

// Window is one live top-level window.
type Window struct {
	ID       string
	Title    string
	Monitor  string
	Desktop  DesktopID
	Elevated bool
	Show     Show
	Bounds   Bounds
}

// Desktop is the substitute or future adapter the session reads and moves.
type Desktop interface {
	Windows() []Window
	Current() DesktopID
	Move(id string, show Show, bounds Bounds, monitor string) error
}

// Session is the in-memory placement record for one process.
type Session struct {
	principal  string
	elevated   bool
	paused     bool
	follow     func() bool
	hasCurrent bool
	current    string
	owed       bool
	desktop    Desktop
	memory     map[string]map[string]Window
}

// New starts an empty session. principal is allowed only when it is the session user.
func New(principal string, elevated bool) *Session {
	return &Session{
		principal: principal,
		elevated:  elevated,
		memory:    map[string]map[string]Window{},
	}
}

// Follow reads the process pause flag. While set, Pause does not store another
// flag, and a move consults Follow instead. Resume still applies an owed return
// once Follow says moves are allowed.
func (s *Session) Follow(paused func() bool) { s.follow = paused }

func (s *Session) blocked() bool {
	if s.follow != nil {
		return s.follow()
	}
	return s.paused
}

// Pause blocks moves. Remembering continues.
func (s *Session) Pause() {
	if s.follow != nil || !s.allowed() {
		return
	}
	s.paused = true
}

// Resume applies a return that happened while paused, when that arrangement is still current.
func (s *Session) Resume() {
	if !s.allowed() {
		return
	}
	if s.follow == nil {
		s.paused = false
	}
	if s.blocked() || !s.owed || s.desktop == nil {
		return
	}
	s.restore(s.desktop)
	s.owed = false
}

// Observe records positions for the arrangement that is already current, and
// moves remembered windows when an arrangement becomes current again.
// The positions found as an arrangement becomes current do not replace memory.
func (s *Session) Observe(monitors []Monitor, desktop Desktop) {
	if desktop == nil || !s.allowed() {
		return
	}
	s.desktop = desktop
	key := arrangementKey(monitors)
	if s.hasCurrent && key == s.current {
		s.remember(key, desktop)
		return
	}
	s.arrive(key, desktop)
}

// Memory returns the position remembered for a window on an arrangement.
func (s *Session) Memory(monitors []Monitor, id string) (Window, bool) {
	win, ok := s.memory[arrangementKey(monitors)][id]
	return win, ok
}

func (s *Session) allowed() bool {
	decision, err := access.Decide(access.Principal(s.principal), "status")
	return err == nil && decision.Allowed()
}

func (s *Session) arrive(key string, desktop Desktop) {
	_, seen := s.memory[key]
	s.current = key
	s.hasCurrent = true
	if !seen {
		s.remember(key, desktop)
		s.owed = false
		return
	}
	s.dropClosed(key, desktop)
	if s.blocked() {
		s.owed = true
		return
	}
	s.restore(desktop)
	s.owed = false
}

func (s *Session) remember(key string, desktop Desktop) {
	seen := map[string]Window{}
	for _, win := range desktop.Windows() {
		seen[win.ID] = win
	}
	s.memory[key] = seen
}

func (s *Session) dropClosed(key string, desktop Desktop) {
	open := map[string]struct{}{}
	for _, win := range desktop.Windows() {
		open[win.ID] = struct{}{}
	}
	for id := range s.memory[key] {
		if _, ok := open[id]; !ok {
			delete(s.memory[key], id)
		}
	}
}

func (s *Session) restore(desktop Desktop) {
	for _, remembered := range s.memory[s.current] {
		if !s.movable(remembered.ID, desktop) {
			continue
		}
		// One refusal leaves that window where it is and does not stop the rest.
		_ = desktop.Move(remembered.ID, remembered.Show, remembered.Bounds, remembered.Monitor)
	}
}

func (s *Session) movable(id string, desktop Desktop) bool {
	live, ok := findWindow(desktop, id)
	if !ok || !sameDesktop(live.Desktop, desktop.Current()) {
		return false
	}
	return !live.Elevated || s.elevated
}

func findWindow(desktop Desktop, id string) (Window, bool) {
	for _, win := range desktop.Windows() {
		if win.ID == id {
			return win, true
		}
	}
	return Window{}, false
}

func sameDesktop(a, b DesktopID) bool {
	return a.Known && b.Known && a.ID == b.ID
}

func arrangementKey(monitors []Monitor) string {
	parts := make([]string, len(monitors))
	for i, m := range monitors {
		parts[i] = fmt.Sprintf("%d:%s/%d/%d/%d/%d", len(m.Device), m.Device, m.X, m.Y, m.W, m.H)
	}
	sort.Strings(parts)
	return strings.Join(parts, ";")
}
