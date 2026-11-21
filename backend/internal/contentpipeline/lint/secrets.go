package lint

import (
	"regexp"
	"strings"
)

// Each pattern is a credential shape that has no business in a lab script.
// Matches that are obviously dummy (placeholder list below) are allowed.
var secretPatterns = []struct {
	rule string
	re   *regexp.Regexp
}{
	// -----BEGIN [RSA |EC |OPENSSH |...]PRIVATE KEY-----
	{"secret-private-key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	// AWS access key id: AKIA/ASIA + 16 upper-case alphanumerics.
	{"secret-aws-key", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	// GitHub tokens (ghp_/gho_/ghu_/ghs_/ghr_ + 36+, fine-grained github_pat_), GitLab glpat-.
	{"secret-token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}\b|\bgithub_pat_[A-Za-z0-9_]{22,}\b|\bglpat-[A-Za-z0-9_-]{20,}\b`)},
	// Slack tokens: xoxb-/xoxp-/xoxa-/xoxr-/xoxs-.
	{"secret-token", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	// JWT: base64url header starting eyJ, then two more base64url segments.
	{"secret-jwt", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
}

// password=/api_key=/secret=/token= assigned a literal (shell, yaml or env style).
// Group 2 is the assigned value; values starting with $ ` ( { < are not literals.
var reAssigned = regexp.MustCompile(`(?i)\b(password|passwd|api[_-]?key|secret|secret[_-]?key|access[_-]?token|auth[_-]?token)\s*[:=]\s*["']?([^\s"'#;&|)$` + "`" + `(<{\[*\\.][^\s"'#;&|)]*)`)

// Substrings that mark a value as a made-up placeholder.
var placeholders = []string{
	"changeme", "change-me", "change_me", "example", "placeholder", "dummy", "fake", "sample",
	"redacted", "...", "your-", "your_", "xxxx", "****", "todo", "test", "demo", "secret", "password",
	"hunter2", "<", "${", "lab-",
	// well-known dummy values the first-party labs plant on purpose
	"s3cret", "abc123", "token123", "correct-horse",
}

func isPlaceholder(v string) bool {
	l := strings.ToLower(v)
	if len(l) < 4 {
		return true // too short to be a real credential
	}
	for _, p := range placeholders {
		if strings.Contains(l, p) {
			return true
		}
	}
	return false
}

func checkSecrets(path, body string, assigned bool) []Finding {
	var out []Finding
	for _, p := range secretPatterns {
		for _, m := range p.re.FindAllString(body, -1) {
			if p.rule != "secret-private-key" && isPlaceholder(m) {
				continue
			}
			out = append(out, Finding{path, p.rule, "looks like a credential: " + redact(m)})
		}
	}
	if !assigned {
		return out
	}
	for _, m := range reAssigned.FindAllStringSubmatch(body, -1) {
		if !isPlaceholder(m[2]) {
			out = append(out, Finding{path, "secret-assigned", m[1] + " is assigned a literal value"})
		}
	}
	return out
}

// redact keeps findings from echoing a whole credential into logs.
func redact(s string) string {
	if len(s) <= 8 {
		return s[:min(len(s), 4)] + "..."
	}
	return s[:8] + "..."
}
