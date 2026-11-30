package windesktop

import (
	"errors"
	"testing"
)

func TestRestoredText(t *testing.T) {
	if restoredText(1) != "Restored 1 window." {
		t.Fatalf("one = %q", restoredText(1))
	}
	if restoredText(4) != "Restored 4 windows." {
		t.Fatalf("many = %q", restoredText(4))
	}
}

func TestSourceRetriesAfterFailure(t *testing.T) {
	var cache sourceCache
	calls := 0
	open := func() (uintptr, error) {
		calls++
		if calls == 1 {
			return 0, errors.New("transient")
		}
		return 7, nil
	}
	if _, err := cache.get(open); err == nil {
		t.Fatal("first open succeeded")
	}
	handle, err := cache.get(open)
	if err != nil || handle != 7 {
		t.Fatalf("retry handle=%d err=%v", handle, err)
	}
	handle, err = cache.get(open)
	if err != nil || handle != 7 || calls != 2 {
		t.Fatalf("cached handle=%d calls=%d err=%v", handle, calls, err)
	}
	var zero sourceCache
	if _, err := zero.get(func() (uintptr, error) { return 0, nil }); err == nil {
		t.Fatal("zero handle stored")
	}
}
