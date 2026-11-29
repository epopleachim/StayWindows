package access

import "testing"

func TestSessionUserCanUseCatalog(t *testing.T) {
	for _, action := range Catalog() {
		decision, err := Decide(SessionUser, string(action))
		if err != nil {
			t.Fatalf("Decide(%s) error = %v", action, err)
		}
		if !decision.Allowed() || decision.Action() != action {
			t.Fatalf("Decide(%s) = allowed %v action %s", action, decision.Allowed(), decision.Action())
		}
	}
}

func TestUnknownActionIsRefused(t *testing.T) {
	decision, err := Decide(SessionUser, "restore")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed() {
		t.Fatal("restore was allowed")
	}
	if decision.Action() != "restore" {
		t.Fatalf("action = %s", decision.Action())
	}
}

func TestOtherPrincipalIsRefused(t *testing.T) {
	decision, err := Decide("other", "pause")
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed() {
		t.Fatal("other principal was allowed to pause")
	}
}

func TestUnsafeLineIsRejected(t *testing.T) {
	for _, raw := range []string{"", " pause", "pause && calc", "PAUSE", "pause\nstatus"} {
		decision, err := Decide(SessionUser, raw)
		if err == nil {
			t.Fatalf("Decide(%q) allowed=%v, want parse error", raw, decision.Allowed())
		}
		if decision.Allowed() || decision.Action() != "" {
			t.Fatalf("Decide(%q) = %+v, want a zero decision", raw, decision)
		}
	}
}
