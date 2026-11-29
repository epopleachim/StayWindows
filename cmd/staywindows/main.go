// Command staywindows is the session process for StayWindows.
//
// access: session-user
//
// It reads one action per line from stdin and writes one result per line
// to stdout. Window restore is not implemented.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/epopleachim/StayWindows/internal/access"
	"github.com/epopleachim/StayWindows/internal/app"
)

func main() {
	os.Exit(run(os.Stdin, os.Stdout, os.Getenv("STAYWINDOWS_PRINCIPAL")))
}

func run(in io.Reader, out io.Writer, principalName string) int {
	principal := access.Principal(principalName)
	if principal == "" {
		principal = access.SessionUser
	}
	session := app.New()
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		decision, err := access.Decide(principal, scanner.Text())
		if err != nil {
			fmt.Fprintln(out, "rejected parse")
			continue
		}
		fmt.Fprintln(out, session.Apply(decision).Line())
	}
	return 0
}
