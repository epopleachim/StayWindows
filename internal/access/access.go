// Package access decides whether the session user may perform one action.
// Decisions are the only values the app will apply.
package access

import (
	"fmt"
	"regexp"
)

// Principal is who is asking. The process default is the logged-on user.
type Principal string

// SessionUser is the person at the interactive Windows session.
const SessionUser Principal = "session-user"

// Action is one session-control name.
type Action string

const (
	ActionStatus Action = "status"
	ActionPause  Action = "pause"
	ActionResume Action = "resume"
)

// Catalog is the authoritative action list. Add a name here and in App.Apply together.
func Catalog() []Action {
	return []Action{ActionStatus, ActionPause, ActionResume}
}

// Decision is an allow or refuse result. Only Decide can mark one allowed.
type Decision struct {
	action  Action
	allowed bool
}

// Allowed reports whether Apply may change or report session state.
func (d Decision) Allowed() bool { return d.allowed }

// Action is the parsed action name. It is empty when parsing failed.
func (d Decision) Action() Action { return d.action }

var token = regexp.MustCompile(`^[a-z]{1,32}$`)

// Decide parses one raw line and allows it only for the session user and only
// when the name is in the catalog. A refused decision changes nothing.
func Decide(principal Principal, raw string) (Decision, error) {
	if !token.MatchString(raw) {
		return Decision{}, fmt.Errorf("parse")
	}
	action := Action(raw)
	if principal != SessionUser {
		return Decision{action: action, allowed: false}, nil
	}
	if !known(action) {
		return Decision{action: action, allowed: false}, nil
	}
	return Decision{action: action, allowed: true}, nil
}

func known(action Action) bool {
	for _, name := range Catalog() {
		if name == action {
			return true
		}
	}
	return false
}
