package windesktop

import (
	"errors"
	"testing"
)

func TestDecideSession(t *testing.T) {
	if decideSession(nil, false) != SessionFirst {
		t.Fatal("first claim refused")
	}
	if decideSession(errors.New("exists"), true) != SessionBusy {
		t.Fatal("second claim stayed")
	}
	if decideSession(errors.New("open"), false) != SessionDenied {
		t.Fatal("failed open stayed")
	}
}
