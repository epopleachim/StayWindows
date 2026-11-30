package windesktop

import "testing"

func TestTextFromUsesTheCount(t *testing.T) {
	buf := []uint16{'A', 'B', 'X'}
	got, ok := textFrom(buf, 2)
	if !ok || got != "AB" {
		t.Fatalf("count = %q ok=%v", got, ok)
	}
	got, ok = textFrom([]uint16{'A', 0, 'X'}, 3)
	if !ok || got != "A" {
		t.Fatalf("terminator = %q ok=%v", got, ok)
	}
	if _, ok := textFrom(buf, 0); ok {
		t.Fatal("zero count accepted")
	}
	if _, ok := textFrom(buf, len(buf)+1); ok {
		t.Fatal("count past the buffer accepted")
	}
}
