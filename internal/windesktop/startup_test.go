package windesktop

import "testing"

func TestStartupCommandQuotesPath(t *testing.T) {
	got, err := startupCommand(`C:\Program Files\StayWindows\staywindows.exe`)
	if err != nil {
		t.Fatal(err)
	}
	want := `"C:\Program Files\StayWindows\staywindows.exe"`
	if got != want {
		t.Fatalf("command = %q", got)
	}
	if _, err := startupCommand(""); err == nil {
		t.Fatal("empty path accepted")
	}
	if _, err := startupCommand("a\"b"); err == nil {
		t.Fatal("quote in path accepted")
	}
}

func TestRunKeyReadDoesNotAskToSet(t *testing.T) {
	read := runKeyAccess(false)
	if read != keyQueryValue || read&keySetValue != 0 {
		t.Fatalf("read access %#x", read)
	}
	write := runKeyAccess(true)
	if write != keySetValue || write&keyQueryValue != 0 {
		t.Fatalf("write access %#x", write)
	}
}

func TestRunValueRejectsOtherKinds(t *testing.T) {
	if err := runValueKind(regSz); err != nil {
		t.Fatal(err)
	}
	if err := runValueKind(2); err == nil {
		t.Fatal("REG_EXPAND_SZ accepted")
	}
	if err := runValueKind(4); err == nil {
		t.Fatal("REG_DWORD accepted")
	}
}
