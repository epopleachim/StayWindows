//go:build !windows

package main

// startPlacement does nothing off Windows: there is no desktop to drive, so the
// process is session control only.
func startPlacement(string) (*controller, func()) { return nil, nil }
