package main

import (
	"testing"

	"github.com/epopleachim/StayWindows/internal/windesktop"
)

func TestAcceptTray(t *testing.T) {
	stay, code := acceptTray(windesktop.SessionFirst)
	if !stay || code != 0 {
		t.Fatalf("first stay=%v code=%d", stay, code)
	}
	stay, code = acceptTray(windesktop.SessionBusy)
	if stay || code != 0 {
		t.Fatalf("busy stay=%v code=%d", stay, code)
	}
	stay, code = acceptTray(windesktop.SessionDenied)
	if stay || code != 1 {
		t.Fatalf("denied stay=%v code=%d", stay, code)
	}
}
