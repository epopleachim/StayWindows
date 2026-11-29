package app

import (
	"testing"

	"github.com/epopleachim/StayWindows/internal/access"
)

func decide(t *testing.T, principal access.Principal, raw string) access.Decision {
	t.Helper()
	decision, err := access.Decide(principal, raw)
	if err != nil {
		t.Fatalf("Decide(%s, %s): %v", principal, raw, err)
	}
	return decision
}

func TestPauseResumeAndStatus(t *testing.T) {
	session := New()
	if got := session.Apply(decide(t, access.SessionUser, "status")); got.Line() != "ok status paused=false" {
		t.Fatal(got.Line())
	}
	if got := session.Apply(decide(t, access.SessionUser, "pause")); got.Line() != "ok pause paused=true" || !session.Paused() {
		t.Fatal(got.Line())
	}
	if got := session.Apply(decide(t, access.SessionUser, "resume")); got.Line() != "ok resume paused=false" || session.Paused() {
		t.Fatal(got.Line())
	}
}

func TestRefusedActionDoesNotPause(t *testing.T) {
	session := New()
	session.Apply(decide(t, access.SessionUser, "pause"))
	got := session.Apply(decide(t, access.SessionUser, "restore"))
	if got.Line() != "refused restore paused=true" {
		t.Fatal(got.Line())
	}
	if !session.Paused() {
		t.Fatal("restore cleared pause")
	}
}

func TestOtherPrincipalDoesNotPause(t *testing.T) {
	session := New()
	got := session.Apply(decide(t, "other", "pause"))
	if got.Line() != "refused pause paused=false" {
		t.Fatal(got.Line())
	}
	if session.Paused() {
		t.Fatal("other principal paused the session")
	}
}

func TestEveryCatalogActionSucceeds(t *testing.T) {
	for _, action := range access.Catalog() {
		session := New()
		got := session.Apply(decide(t, access.SessionUser, string(action)))
		if got.Kind != "ok" {
			t.Fatalf("%s: %s", action, got.Line())
		}
	}
}
