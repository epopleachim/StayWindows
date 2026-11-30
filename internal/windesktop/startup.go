package windesktop

import (
	"fmt"
	"strings"
)

const (
	keyQueryValue uintptr = 0x0001
	keySetValue   uintptr = 0x0002
	regSz                 = 1
)

// runKeyAccess is the registry access for a Run-key read or write.
func runKeyAccess(write bool) uintptr {
	if write {
		return keySetValue
	}
	return keyQueryValue
}

// runValueKind accepts a REG_SZ Run value. Other kinds are refused.
func runValueKind(kind uint32) error {
	if kind == regSz {
		return nil
	}
	return fmt.Errorf("staywindows: run value kind %d", kind)
}

// startupCommand is the quoted command stored for login start.
func startupCommand(exe string) (string, error) {
	if strings.TrimSpace(exe) == "" || strings.ContainsAny(exe, "\"\r\n") {
		return "", fmt.Errorf("staywindows: executable path")
	}
	return `"` + exe + `"`, nil
}
