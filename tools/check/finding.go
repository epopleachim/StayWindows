package main

import "fmt"

// Finding is one check failure. Message tells the reader how to fix it.
type Finding struct {
	Path    string
	Line    int
	Message string
}

func (f Finding) String() string {
	if f.Line > 0 && f.Path != "" {
		return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, f.Message)
	}
	if f.Path != "" {
		return fmt.Sprintf("%s: %s", f.Path, f.Message)
	}
	return f.Message
}
