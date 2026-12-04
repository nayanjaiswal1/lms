package main

import "regexp"

const redacted = "[REDACTED]"

var secretRules = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)(Authorization:\s*(?:Bearer|Basic|Token))\s+[^\s\[]\S*`), "$1 " + redacted},
	{regexp.MustCompile(`(?i)(--?(?:password|passwd|pass|token|secret|api[-_]?key|access[-_]?key)(?:=|\s+))[^\s\[]\S*`), "${1}" + redacted},
	{regexp.MustCompile(`(\s-p)[^\s\[]\S*`), "${1}" + redacted},
	{regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:PASSWORD|PASSWD|SECRET|TOKEN|API_?KEY|ACCESS_?KEY|PRIVATE_?KEY|CREDENTIAL)[A-Z0-9_]*)=(?:"[^"]*"|'[^']*'|[^\s"'\[]\S*)`), "${1}=" + redacted},
	{regexp.MustCompile(`(\w+://[^/\s:@]+):[^/\s@\[][^/\s@]*@`), "${1}:" + redacted + "@"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), redacted},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36,}\b`), redacted},
	{regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{22,}`), redacted},
	{regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}\b`), redacted},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`), redacted},
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`), redacted},
	{regexp.MustCompile(`\b[sr]k_(?:live|test)_[A-Za-z0-9]{16,}\b`), redacted},
}

func redact(s string) string {
	for _, r := range secretRules {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}
