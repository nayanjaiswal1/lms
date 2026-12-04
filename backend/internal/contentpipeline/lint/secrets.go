package lint

import (
	"regexp"
	"strings"
)

var secretPatterns = []struct {
	rule string
	re   *regexp.Regexp
}{
	{"secret-private-key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},

	{"secret-aws-key", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},

	{"secret-token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}\b|\bgithub_pat_[A-Za-z0-9_]{22,}\b|\bglpat-[A-Za-z0-9_-]{20,}\b`)},

	{"secret-token", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},

	{"secret-jwt", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
}

var reAssigned = regexp.MustCompile(`(?i)\b(password|passwd|api[_-]?key|secret|secret[_-]?key|access[_-]?token|auth[_-]?token)\s*[:=]\s*["']?([^\s"'#;&|)$` + "`" + `(<{\[*\\.][^\s"'#;&|)]*)`)

var placeholders = []string{
	"changeme", "change-me", "change_me", "example", "placeholder", "dummy", "fake", "sample",
	"redacted", "...", "your-", "your_", "xxxx", "****", "todo", "test", "demo", "secret", "password",
	"hunter2", "<", "${", "lab-",

	"s3cret", "abc123", "token123", "correct-horse",
}

func isPlaceholder(v string) bool {
	l := strings.ToLower(v)
	if len(l) < 4 {
		return true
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

func redact(s string) string {
	if len(s) <= 8 {
		return s[:min(len(s), 4)] + "..."
	}
	return s[:8] + "..."
}
