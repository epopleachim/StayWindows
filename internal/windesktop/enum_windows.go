//go:build windows

package windesktop

import "sync"

// windowEnum and monitorEnum are the lists for one enumeration. Concurrent
// calls each hold their own value in enums, keyed by the lparam integer.
type windowEnum struct {
	desk   *vdm
	frames []workMonitor
	out    []sysWindow
}

type monitorEnum struct {
	out []sysMonitor
}

type enumTable struct {
	mu   sync.Mutex
	next uintptr
	live map[uintptr]any
}

var enums enumTable

func (t *enumTable) put(v any) uintptr {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.live == nil {
		t.live = make(map[uintptr]any)
	}
	t.next++
	t.live[t.next] = v
	return t.next
}

func (t *enumTable) get(id uintptr) any {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.live[id]
}

func (t *enumTable) drop(id uintptr) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.live, id)
}

func noteWindow(id uintptr, w sysWindow) {
	state := enums.get(id).(*windowEnum)
	state.out = append(state.out, w)
}

func noteMonitor(id uintptr, m sysMonitor) {
	state := enums.get(id).(*monitorEnum)
	state.out = append(state.out, m)
}
