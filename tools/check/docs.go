package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var contractSentinels = []string{
	"ok status paused=false",
	"ok pause paused=true",
	"refused restore paused=true",
	"rejected parse",
	"refused pause paused=false",
}

var linkRE = regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)
var hardPathRE = regexp.MustCompile(`[A-Za-z]:\\\\`)
var urlRE = regexp.MustCompile(`https?://`)

// CheckDocs enforces instruction budgets, the session contract, and links.
func CheckDocs(root string) []Finding {
	var findings []Finding
	findings = append(findings, instructionFindings(root)...)
	findings = append(findings, contractFindings(root)...)
	findings = append(findings, linkFindings(root)...)
	findings = append(findings, pathFindings(root)...)
	findings = append(findings, changelogFindings(root)...)
	ignore, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil || !strings.Contains(string(ignore), ".env") {
		findings = append(findings, Finding{Path: ".gitignore", Message: "add a .env line so local secret files stay untracked. Git ignore is not the secret scan; the scan still reads ignored files."})
	}
	return findings
}

func instructionFindings(root string) []Finding {
	var findings []Finding
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			if entry != nil && entry.IsDir() && skipDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Name() != "AGENTS.md" && entry.Name() != "CLAUDE.md" {
			return nil
		}
		findings = append(findings, instructionFile(root, path)...)
		return nil
	})
	if err != nil {
		findings = append(findings, Finding{Message: "instruction walk stopped early. " + err.Error()})
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		findings = append(findings, Finding{Path: "AGENTS.md", Message: "missing root AGENTS.md. Restore it; tool-specific files only point at it."})
	}
	return findings
}

func instructionFile(root, path string) []Finding {
	body, err := os.ReadFile(path)
	if err != nil {
		return []Finding{{Path: rel(root, path), Message: "could not read this instruction file. " + err.Error()}}
	}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	lines := strings.Count(text, "\n")
	if !strings.HasSuffix(text, "\n") {
		lines++
	}
	var findings []Finding
	findings = append(findings, instructionLength(rel(root, path), lines)...)
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "IMPORTANT") || allCaps(line) {
			findings = append(findings, Finding{
				Path:    rel(root, path),
				Line:    i + 1,
				Message: "instruction line shouts. Rewrite it as a plain statement so agents do not over-apply it.",
			})
		}
	}
	return findings
}

func instructionLength(path string, lines int) []Finding {
	limit := 150
	if path == "AGENTS.md" {
		limit = 200
	}
	if lines < limit {
		return nil
	}
	return []Finding{{
		Path:    path,
		Message: fmt.Sprintf("instruction file has %d lines and the limit is %d. Move repeated procedure text into docs/agents/ or a skill.", lines, limit-1),
	}}
}

func allCaps(line string) bool {
	letters := 0
	for _, r := range line {
		if r >= 'a' && r <= 'z' {
			return false
		}
		if r >= 'A' && r <= 'Z' {
			letters++
		}
	}
	return letters > 12
}

func contractFindings(root string) []Finding {
	var findings []Finding
	contractPath := filepath.Join(root, "docs", "contracts", "session-control.md")
	contract, err := os.ReadFile(contractPath)
	if err != nil {
		return []Finding{{Path: "docs/contracts/session-control.md", Message: "missing session-control contract. Document purpose, inputs, outputs, failures, and side effects."}}
	}
	for _, heading := range []string{"## Purpose", "## Inputs", "## Outputs", "## Failures", "## Side effects"} {
		if !strings.Contains(string(contract), heading) {
			findings = append(findings, Finding{Path: "docs/contracts/session-control.md", Message: "add the heading " + heading + ". The contract has to state behavior the tests check."})
		}
	}
	e2e, err := os.ReadFile(filepath.Join(root, "cmd", "staywindows", "e2e_test.go"))
	if err != nil {
		findings = append(findings, Finding{Path: "cmd/staywindows/e2e_test.go", Message: "missing end-to-end test. Restore TestE2ESessionControl so the contract has an executable example."})
		return findings
	}
	for _, sentinel := range contractSentinels {
		if !strings.Contains(string(contract), sentinel) || !strings.Contains(string(e2e), sentinel) {
			findings = append(findings, Finding{
				Path:    "docs/contracts/session-control.md",
				Message: "the contract and cmd/staywindows/e2e_test.go must both contain " + sentinel + ". Update the lagging file so the example still runs.",
			})
		}
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "current-behavior.md")); err != nil {
		findings = append(findings, Finding{Path: "docs/current-behavior.md", Message: "missing current behavior page. Describe what the skeleton does now, and leave window restore out until it exists."})
	}
	return findings
}

func linkFindings(root string) []Finding {
	var findings []Finding
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			if entry != nil && entry.IsDir() && skipDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(entry.Name(), ".md") {
			findings = append(findings, linksIn(root, path)...)
		}
		return nil
	})
	if err != nil {
		findings = append(findings, Finding{Message: "link walk stopped early. " + err.Error()})
	}
	return findings
}

func linksIn(root, path string) []Finding {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var findings []Finding
	dir := filepath.Dir(path)
	for _, match := range linkRE.FindAllStringSubmatch(string(body), -1) {
		target := linkTarget(match[1])
		if target == "" {
			continue
		}
		resolved := target
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(dir, target)
		}
		if _, err := os.Stat(resolved); err != nil {
			findings = append(findings, Finding{
				Path:    rel(root, path),
				Message: "link target " + target + " does not exist. Fix the path or add the file. A broken instruction link hides the rule.",
			})
		}
	}
	return findings
}

func linkTarget(raw string) string {
	target := strings.TrimSpace(raw)
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
		return ""
	}
	return strings.SplitN(target, "#", 2)[0]
}

func pathFindings(root string) []Finding {
	var findings []Finding
	for _, dir := range []string{"cmd", "internal"} {
		base := filepath.Join(root, dir)
		_ = filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				return nil
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			text := string(body)
			if hardPathRE.MatchString(text) || urlRE.MatchString(text) {
				findings = append(findings, Finding{
					Path:    rel(root, path),
					Message: "hard-coded path or URL in product code. Read hosts and paths from the environment, and keep this skeleton free of network clients.",
				})
			}
			return nil
		})
	}
	return findings
}

func changelogFindings(root string) []Finding {
	body, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil || !strings.Contains(string(body), "## Unreleased") {
		return []Finding{{Path: "CHANGELOG.md", Message: "add CHANGELOG.md with an ## Unreleased section and a bullet for this change."}}
	}
	cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", "main")
	cmd.Dir = root
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "gap: changelog is not compared with main because main has no commits yet")
	}
	return nil
}
