package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

type testEvent struct {
	Action  string
	Test    string
	Package string
	Output  string
}

func tallyLine(line []byte, ran map[string]bool) (int, int, string, error) {
	var event testEvent
	if err := json.Unmarshal(line, &event); err != nil {
		return 0, 0, "", err
	}
	output := ""
	if event.Action == "output" {
		output = event.Output
	}
	if event.Test == "" {
		if event.Action == "fail" {
			return 0, 1, output, nil
		}
		return 0, 0, output, nil
	}
	switch event.Action {
	case "run":
		ran[event.Package+"/"+event.Test] = true
	case "skip":
		return 1, 0, output, nil
	case "fail":
		return 0, 1, output, nil
	}
	return 0, 0, output, nil
}

func reportTests(in io.Reader, out io.Writer) int {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	ran := map[string]bool{}
	skipped := 0
	failed := 0
	lines := 0
	for scanner.Scan() {
		lines++
		skip, fail, output, err := tallyLine(scanner.Bytes(), ran)
		if err != nil {
			fmt.Fprintf(out, "test report line is not JSON. Pipe the full stdout of go test -json. Do not treat a broken report as a pass. %v\n", err)
			return 1
		}
		if output != "" {
			fmt.Fprint(out, output)
		}
		skipped += skip
		failed += fail
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(out, "test report ended early. Rerun go test -json and keep the whole stream. %v\n", err)
		return 1
	}
	if lines == 0 {
		fmt.Fprintln(out, "no test JSON arrived. Run go test -count=1 -json ./... and pipe it here. An empty suite is a failure.")
		return 1
	}
	fmt.Fprintf(out, "tests: found %d ran %d skipped %d failed %d\n", len(ran), len(ran), skipped, failed)
	if len(ran) == 0 {
		fmt.Fprintln(out, "no tests ran. Add the missing test or fix the package list. An empty suite is a failure.")
		return 1
	}
	if failed > 0 {
		fmt.Fprintln(out, "tests failed. Fix the behavior or the test. Do not skip or delete a test to get green.")
		return 1
	}
	return 0
}
