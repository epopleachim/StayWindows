// Command check enforces StayWindows repository rules.
//
// access: developer
package main

import (
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func findingsFor(root, cmd string) ([]Finding, bool) {
	switch cmd {
	case "all":
		out := CheckLimits(root)
		out = append(out, CheckArch(root)...)
		out = append(out, CheckDocs(root)...)
		return append(out, CheckSecrets(root)...), true
	case "limits":
		return CheckLimits(root), true
	case "arch":
		return CheckArch(root), true
	case "docs":
		return CheckDocs(root), true
	case "secrets":
		return CheckSecrets(root), true
	default:
		return nil, false
	}
}

func run(args []string) int {
	cmd := "all"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd == "testreport" {
		return reportTests(os.Stdin, os.Stdout)
	}
	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot find go.mod by walking up from the working directory. Run this from the StayWindows repository. %v\n", err)
		return 1
	}
	findings, ok := findingsFor(root, cmd)
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q. Use all, limits, arch, docs, secrets, or testreport.\n", cmd)
		return 1
	}
	if len(findings) == 0 {
		fmt.Println("repo checks ok")
		return 0
	}
	for _, finding := range findings {
		fmt.Println(finding)
	}
	fmt.Printf("%d finding(s). Fix those files; do not suppress a finding to get green.\n", len(findings))
	return 1
}
