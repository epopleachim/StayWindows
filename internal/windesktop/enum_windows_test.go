//go:build windows

package windesktop

import (
	"sync"
	"testing"
)

func TestEnumStatesStaySeparate(t *testing.T) {
	const n = 300
	windowsA, windowsB := &windowEnum{}, &windowEnum{}
	monitorsA, monitorsB := &monitorEnum{}, &monitorEnum{}
	var wg sync.WaitGroup
	wg.Add(4)
	go gatherWindows(&wg, windowsA, "a", n)
	go gatherWindows(&wg, windowsB, "b", n)
	go gatherMonitors(&wg, monitorsA, "a", n)
	go gatherMonitors(&wg, monitorsB, "b", n)
	wg.Wait()
	if !sameIDs(windowIDs(windowsA.out), "a", n) || !sameIDs(windowIDs(windowsB.out), "b", n) {
		t.Fatalf("windows A %v B %v", windowIDs(windowsA.out), windowIDs(windowsB.out))
	}
	if !sameIDs(monitorIDs(monitorsA.out), "a", n) || !sameIDs(monitorIDs(monitorsB.out), "b", n) {
		t.Fatalf("monitors A %v B %v", monitorIDs(monitorsA.out), monitorIDs(monitorsB.out))
	}
}

func gatherWindows(wg *sync.WaitGroup, state *windowEnum, id string, n int) {
	defer wg.Done()
	token := enums.put(state)
	defer enums.drop(token)
	for i := 0; i < n; i++ {
		noteWindow(token, sysWindow{ID: id})
	}
}

func gatherMonitors(wg *sync.WaitGroup, state *monitorEnum, id string, n int) {
	defer wg.Done()
	token := enums.put(state)
	defer enums.drop(token)
	for i := 0; i < n; i++ {
		noteMonitor(token, sysMonitor{Device: id})
	}
}

func windowIDs(list []sysWindow) []string {
	out := make([]string, len(list))
	for i, w := range list {
		out[i] = w.ID
	}
	return out
}

func monitorIDs(list []sysMonitor) []string {
	out := make([]string, len(list))
	for i, m := range list {
		out[i] = m.Device
	}
	return out
}

func sameIDs(got []string, id string, n int) bool {
	if len(got) != n {
		return false
	}
	for _, item := range got {
		if item != id {
			return false
		}
	}
	return true
}
