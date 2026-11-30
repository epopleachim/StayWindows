package windesktop

import "testing"

func TestConsoleStaysOffForTheTray(t *testing.T) {
	attach, stdin, output := consolePlanFor(true, fileTypeUnknown)
	if attach || stdin || output {
		t.Fatal("tray attached a console")
	}
	attach, stdin, output = consolePlanFor(false, fileTypeUnknown)
	if !attach || !stdin || !output {
		t.Fatal("session control did not attach the parent console")
	}
	attach, stdin, output = consolePlanFor(false, fileTypePipe)
	if attach || stdin || output {
		t.Fatal("redirected session attached a console")
	}
}

func TestDPIContextIsPerMonitorV2(t *testing.T) {
	context := dpiPerMonitorV2
	if uint32(context) != 0xfffffffc {
		t.Fatalf("context %#x", context)
	}
}
