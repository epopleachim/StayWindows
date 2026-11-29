package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecretFixtureFails(t *testing.T) {
	root := t.TempDir()
	body := "aws = " + "AKI" + "A" + "IOSFODNN7EXAMPLE" + "\n"
	if err := os.WriteFile(filepath.Join(root, "leak.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	findings := CheckSecrets(root)
	if len(findings) != 1 || !strings.Contains(findings[0].Message, "aws-access-key") {
		t.Fatalf("findings = %v", findings)
	}
	if !strings.Contains(findings[0].Message, "Remove the secret") {
		t.Fatal(findings[0].Message)
	}
}

func TestCleanTreeHasNoSecrets(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte("no credentials here\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if findings := CheckSecrets(root); len(findings) != 0 {
		t.Fatal(findings)
	}
}
