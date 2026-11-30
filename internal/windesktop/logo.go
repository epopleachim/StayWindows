package windesktop

import _ "embed"

//go:embed tray.png
var trayLogo []byte

// Tray menu actions. cmd/staywindows uses the same numbers.
const (
	TrayPause   = 1
	TrayResume  = 2
	TrayExit    = 3
	TrayStartup = 4
)
