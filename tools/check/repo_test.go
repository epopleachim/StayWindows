package main

import "testing"

func TestRepositoryChecks(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	findings := append(CheckLimits(root), CheckArch(root)...)
	findings = append(findings, CheckDocs(root)...)
	findings = append(findings, CheckSecrets(root)...)
	for _, finding := range findings {
		t.Error(finding.String())
	}
}
