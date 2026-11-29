package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{name: "aws-access-key", re: regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{name: "private-key", re: regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{name: "assigned-secret", re: regexp.MustCompile(`(?i)(?:api[_-]?key|secret|password)\s*[:=]\s*['\"]?[A-Za-z0-9/+_=-]{12,}`)},
}

// CheckSecrets scans the worktree, including ignored files, so a local
// secret file fails the check instead of waiting for a commit.
func CheckSecrets(root string) []Finding {
	var findings []Finding
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "unreadable path. Restore read permission or remove the path so the secret scan can finish. " + err.Error()})
			return nil
		}
		if entry.IsDir() {
			if skipDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if skipFile(entry.Name()) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "could not stat this file, so it was not scanned. " + err.Error()})
			return nil
		}
		if info.Size() > 1<<20 {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "could not read this file, so it was not scanned. " + err.Error()})
			return nil
		}
		if strings.Contains(string(body), "\x00") {
			return nil
		}
		text := string(body)
		for _, pattern := range secretPatterns {
			loc := pattern.re.FindStringIndex(text)
			if loc == nil {
				continue
			}
			line := 1 + strings.Count(text[:loc[0]], "\n")
			findings = append(findings, Finding{
				Path:    rel(root, path),
				Line:    line,
				Message: pattern.name + " matched. Remove the secret, rotate it if it was real, and keep credentials out of the tree. The scan includes ignored files.",
			})
		}
		return nil
	})
	if err != nil {
		findings = append(findings, Finding{Message: "secret scan stopped early. Fix the filesystem error and rerun. " + err.Error()})
	}
	return findings
}

func skipDir(name string) bool {
	switch name {
	case ".git", "bin", "dist":
		return true
	default:
		return false
	}
}

func skipFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".dll", ".zip", ".png", ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(r)
}
