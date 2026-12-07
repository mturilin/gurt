// What: Secret scanning and redaction for prompts, backed by gitleaks'
//       built-in rules (`--no-secrets` and `--redact`).
// Why: Scripts piping diffs or logs into gurt need a way to avoid sending
//      credentials to an LLM API without every caller re-implementing a
//      secret scanner.
// Design notes: Uses detect.NewDetectorDefaultConfig() + DetectString.
//      secretFinding intentionally omits the secret value so callers can
//      only report rule IDs and line numbers. For redaction, unique secret
//      strings are replaced longest-first with "[REDACTED]" so overlapping
//      matches cannot leave partial secrets behind.
// Gotchas: gitleaks compiles its default rule set on detector creation, so
//      we only construct the detector when --no-secrets or --redact is
//      actually requested.

package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zricethezav/gitleaks/v8/detect"
	"github.com/zricethezav/gitleaks/v8/report"
)

const redactedPlaceholder = "[REDACTED]"

// secretFinding records where a secret was found without holding the
// secret itself.
type secretFinding struct {
	RuleID string
	Line   int
}

// scanSecrets scans text with gitleaks' default rules and returns any
// findings (rule ID and 1-based line number).
func scanSecrets(text string) ([]secretFinding, error) {
	raw, err := detectSecrets(text)
	if err != nil {
		return nil, err
	}
	return toSecretFindings(raw), nil
}

// redactSecrets scans text with gitleaks' default rules, replaces each
// detected secret with "[REDACTED]", and returns the cleaned text along
// with the findings for optional verbose reporting.
func redactSecrets(text string) (string, []secretFinding, error) {
	raw, err := detectSecrets(text)
	if err != nil {
		return "", nil, err
	}
	if len(raw) == 0 {
		return text, nil, nil
	}

	seen := make(map[string]struct{}, len(raw))
	secrets := make([]string, 0, len(raw))
	for _, f := range raw {
		s := f.Secret
		if s == "" {
			s = f.Match
		}
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			secrets = append(secrets, s)
		}
	}
	// Replace longer secrets first so a shorter match inside a longer
	// secret cannot prevent the full secret from being redacted.
	sort.Slice(secrets, func(i, j int) bool {
		return len(secrets[i]) > len(secrets[j])
	})

	redacted := text
	for _, s := range secrets {
		redacted = strings.ReplaceAll(redacted, s, redactedPlaceholder)
	}
	return redacted, toSecretFindings(raw), nil
}

func detectSecrets(text string) ([]report.Finding, error) {
	d, err := detect.NewDetectorDefaultConfig()
	if err != nil {
		return nil, fmt.Errorf("init secret detector: %w", err)
	}
	return d.DetectString(text), nil
}

func toSecretFindings(raw []report.Finding) []secretFinding {
	if len(raw) == 0 {
		return nil
	}
	out := make([]secretFinding, len(raw))
	for i, f := range raw {
		// gitleaks DetectString reports 0-based line numbers.
		out[i] = secretFinding{
			RuleID: f.RuleID,
			Line:   f.StartLine + 1,
		}
	}
	return out
}

func formatSecretFindings(findings []secretFinding) string {
	parts := make([]string, len(findings))
	for i, f := range findings {
		if f.Line > 0 {
			parts[i] = fmt.Sprintf("%s (line %d)", f.RuleID, f.Line)
		} else {
			parts[i] = f.RuleID
		}
	}
	return strings.Join(parts, ", ")
}
