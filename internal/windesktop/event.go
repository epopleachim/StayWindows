package windesktop

import (
	"fmt"
	"sync"
)

// restoredText is the insertion string written to the Windows event log.
func restoredText(n int) string {
	if n == 1 {
		return "Restored 1 window."
	}
	return fmt.Sprintf("Restored %d windows.", n)
}

// sourceCache keeps an event-source handle after a successful open.
// A failed open is not stored, so the next call tries again.
type sourceCache struct {
	mu     sync.Mutex
	handle uintptr
}

func (c *sourceCache) get(open func() (uintptr, error)) (uintptr, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handle != 0 {
		return c.handle, nil
	}
	handle, err := open()
	if err != nil {
		return 0, err
	}
	if handle == 0 {
		return 0, fmt.Errorf("staywindows: event source")
	}
	c.handle = handle
	return handle, nil
}
