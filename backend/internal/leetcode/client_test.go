package leetcode

import (
	"strings"
	"testing"
)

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
