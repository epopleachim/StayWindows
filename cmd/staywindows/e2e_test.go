package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestE2ESessionControl(t *testing.T) {
	bin := buildBinary(t)
	stdout := runBinary(t, bin, nil, strings.Join([]string{
		"status",
		"pause",
		"restore",
		"pause && calc",
		"status",
		"resume",
		"status",
	}, "\n"))
	want := strings.Join([]string{
		"ok status paused=false",
		"ok pause paused=true",
		"refused restore paused=true",
		"rejected parse",
		"ok status paused=true",
		"ok resume paused=false",
		"ok status paused=false",
		"",
	}, "\n")
	if stdout != want {
		t.Fatalf("stdout:\n%s\nwant:\n%s", stdout, want)
	}
}

func TestE2EOtherPrincipalChangesNothing(t *testing.T) {
	bin := buildBinary(t)
	stdout := runBinary(t, bin, []string{"STAYWINDOWS_PRINCIPAL=other"}, "pause\nstatus")
	want := "refused pause paused=false\nrefused status paused=false\n"
	if stdout != want {
		t.Fatalf("stdout:\n%s\nwant:\n%s", stdout, want)
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "staywindows.exe")
	cmd := exec.Command("go", "build", "-ldflags=-H=windowsgui", "-o", bin, ".")
	cmd.Env = cleanEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func runBinary(t *testing.T, bin string, extra []string, script string) string {
	t.Helper()
	cmd := exec.Command(bin)
	cmd.Env = append(cleanEnv(), "STAYWINDOWS_TRAY=off")
	cmd.Env = append(cmd.Env, extra...)
	cmd.Stdin = strings.NewReader(script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v\nstderr:\n%s", err, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr: %s", stderr.String())
	}
	return stdout.String()
}

func cleanEnv() []string {
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "STAYWINDOWS_PRINCIPAL=") ||
			strings.HasPrefix(entry, "STAYWINDOWS_TRAY=") ||
			strings.HasPrefix(entry, "STAYWINDOWS_PLACEMENT=") {
			continue
		}
		env = append(env, entry)
	}
	return env
}
