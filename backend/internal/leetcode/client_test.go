package leetcode

import (
	"strings"
	"testing"
)

// TestValidSession: only a bare JWT-alphabet value passes, so a pasted value can never add another
// cookie or header to the request sent to leetcode.com.
func TestValidSession(t *testing.T) {
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJ1c2VyIjoxfQ.sig-_abc"
	for s, want := range map[string]bool{
		jwt:                       true,
		jwt + "; csrftoken=x":     false,
		jwt + "\r\nX-Evil: 1":     false,
		jwt + ",other":            false,
		"short":                   false,
		strings.Repeat("a", 4097): false,
	} {
		if got := validSession(s); got != want {
			t.Errorf("validSession(%.40q) = %v, want %v", s, got, want)
		}
	}
}
