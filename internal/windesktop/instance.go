package windesktop

// SessionClaim is the result of taking the per-session tray name.
type SessionClaim int

const (
	// SessionDenied means the name could not be taken.
	SessionDenied SessionClaim = iota
	// SessionFirst means this process holds the name.
	SessionFirst
	// SessionBusy means another process in this session already holds it.
	SessionBusy
)

// decideSession maps an open attempt to a claim.
// already is set when that name is already held.
func decideSession(err error, already bool) SessionClaim {
	if already {
		return SessionBusy
	}
	if err != nil {
		return SessionDenied
	}
	return SessionFirst
}
