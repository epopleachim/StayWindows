//go:build !windows

package main

func platformTray(func() bool, func(int)) error { return nil }

func runTray(string) bool { return false }
