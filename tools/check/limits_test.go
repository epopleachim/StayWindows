package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComplexFunctionFails(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("package p\nfunc Big(n int) int {\n")
	for i := 0; i < maxComplexity; i++ {
		fmt.Fprintf(&b, "if n > %d { return 1 }\n", i)
	}
	b.WriteString("return 0\n}\n")
	writeGo(t, root, "big.go", b.String())
	findings := CheckLimits(root)
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "complexity") {
		t.Fatalf("findings = %v", findings)
	}
}

func TestLongFileFails(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("package p\n")
	for i := 0; i < maxFileLines; i++ {
		fmt.Fprintf(&b, "var v%d int\n", i)
	}
	writeGo(t, root, "long.go", b.String())
	findings := CheckLimits(root)
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "lines") {
		t.Fatalf("findings = %v", findings)
	}
}

func TestDuplicatedBlockFails(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	b.WriteString("package p\nfunc A() {\n")
	for i := 0; i < dupWindow; i++ {
		b.WriteString("println(\"same duplicated body line\")\n")
	}
	b.WriteString("}\nfunc B() {\n")
	for i := 0; i < dupWindow; i++ {
		b.WriteString("println(\"same duplicated body line\")\n")
	}
	b.WriteString("}\n")
	writeGo(t, root, "dup.go", b.String())
	findings := CheckLimits(root)
	if len(findings) == 0 {
		t.Fatal("expected a duplication finding")
	}
}

func writeGo(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
