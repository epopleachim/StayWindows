package windesktop

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsLayoutCompiles(t *testing.T) {
	for _, arch := range []string{"386", "amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			compileWindows(t, arch)
		})
	}
}

func compileWindows(t *testing.T, arch string) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "windesktop.test.exe")
	cmd := exec.Command("go", "test", "-c", "-o", out, ".")
	cmd.Env = goEnv(arch)
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("windows/%s did not compile: %v\n%s", arch, err, raw)
	}
}

func goEnv(arch string) []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, e := range os.Environ() {
		key, _, _ := strings.Cut(e, "=")
		switch strings.ToUpper(key) {
		case "GOOS", "GOARCH", "CGO_ENABLED":
			continue
		}
		env = append(env, e)
	}
	return append(env, "GOOS=windows", "GOARCH="+arch, "CGO_ENABLED=0")
}
