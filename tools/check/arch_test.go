package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUndeclaredEntryFails(t *testing.T) {
	root := sampleRepo(t, "package main\nfunc main() {}\n")
	findings := CheckArch(root)
	if len(findings) == 0 || !strings.Contains(findings[0].Message, "access:") {
		t.Fatalf("findings = %v", findings)
	}
}

func TestDeclaredEntryPasses(t *testing.T) {
	src := "// access: session-user\npackage main\n\nimport \"example.com/app/internal/access\"\n\nfunc main() { access.Decide() }\n"
	root := sampleRepo(t, src)
	accessDir := filepath.Join(root, "internal", "access")
	if err := os.MkdirAll(accessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(accessDir, "access.go"), []byte("package access\nfunc Decide() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if findings := CheckArch(root); len(findings) != 0 {
		t.Fatal(findings)
	}
}

func sampleRepo(t *testing.T, mainSrc string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/app\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	arch := "# Architecture\n\n```principals\nsession-user\ndeveloper\n```\n\n```command-principals\nexample.com/app/cmd session-user\n```\n\n```imports\nexample.com/app/cmd/tool example.com/app/internal/access\n```\n"
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "architecture.md"), []byte(arch), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := filepath.Join(root, "cmd", "tool")
	if err := os.MkdirAll(cmd, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cmd, "main.go"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}
