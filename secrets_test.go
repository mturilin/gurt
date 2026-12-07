// What: Tests for gitleaks-backed secret scanning and redaction.
// Why: `--no-secrets` must never leak the matched value in its output,
//      and `--redact` must replace every matched secret cleanly.

package main

import (
	"strings"
	"testing"
)

// Synthetic test tokens shaped to match gitleaks' built-in rules
// (avoiding doc-example keys that gitleaks allowlists).
const (
	testAWSKey    = "AKIAZ4M7Q2X3B5K6N7P4"
	testGitHubPAT = "ghp_1234567890abcdef1234567890abcdef1234"
)

func TestScanSecretsClean(t *testing.T) {
	findings, err := scanSecrets("Just a regular git diff:\n+fmt.Println(\"hello\")\n")
	if err != nil {
		t.Fatalf("scanSecrets: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", findings)
	}
}

func TestScanSecretsDetectsAndHidesValue(t *testing.T) {
	input := "line one\nAWS_ACCESS_KEY_ID=" + testAWSKey + "\nline three\n"
	findings, err := scanSecrets(input)
	if err != nil {
		t.Fatalf("scanSecrets: %v", err)
	}
	if len(findings) == 0 {
		t.Fatalf("expected at least one finding")
	}
	if findings[0].RuleID == "" {
		t.Errorf("expected non-empty RuleID")
	}
	if findings[0].Line != 2 {
		t.Errorf("expected line 2, got %d", findings[0].Line)
	}
	formatted := formatSecretFindings(findings)
	if !strings.Contains(formatted, findings[0].RuleID) {
		t.Errorf("formatted findings %q missing rule ID %q", formatted, findings[0].RuleID)
	}
	if strings.Contains(formatted, testAWSKey) {
		t.Errorf("formatted findings leaked secret value: %q", formatted)
	}
}

func TestRedactSecrets(t *testing.T) {
	input := "first: " + testAWSKey + "\nsecond: " + testGitHubPAT + "\nagain: " + testAWSKey + "\n"
	redacted, findings, err := redactSecrets(input)
	if err != nil {
		t.Fatalf("redactSecrets: %v", err)
	}
	if len(findings) < 2 {
		t.Fatalf("expected at least 2 findings, got %+v", findings)
	}
	if strings.Contains(redacted, testAWSKey) {
		t.Errorf("AWS key was not redacted: %q", redacted)
	}
	if strings.Contains(redacted, testGitHubPAT) {
		t.Errorf("GitHub PAT was not redacted: %q", redacted)
	}
	want := "first: [REDACTED]\nsecond: [REDACTED]\nagain: [REDACTED]\n"
	if redacted != want {
		t.Errorf("redacted = %q, want %q", redacted, want)
	}
}

func TestRedactSecretsClean(t *testing.T) {
	input := "nothing secret here\n"
	redacted, findings, err := redactSecrets(input)
	if err != nil {
		t.Fatalf("redactSecrets: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", findings)
	}
	if redacted != input {
		t.Errorf("got %q, want %q", redacted, input)
	}
}
