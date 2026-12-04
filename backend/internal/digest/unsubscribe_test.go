package digest

import (
	"strings"
	"testing"
)

func TestTokenVerify(t *testing.T) {
	secret := strings.Repeat("ab", 16)
	tok := Token(secret, "user-1")

	if id, ok := Verify(secret, tok); !ok || id != "user-1" {
		t.Fatalf("valid token: got %q, %v", id, ok)
	}

	forged := Token(secret, "user-2")
	for name, bad := range map[string]string{
		"tampered":     tok[:len(tok)-2] + "AA",
		"other secret": Token(strings.Repeat("cd", 17), "user-1"),
		"garbage":      "!!!",
		"empty":        "",
	} {
		if _, ok := Verify(secret, bad); ok {
			t.Errorf("%s token verified", name)
		}
	}
	if id, _ := Verify(secret, forged); id == "user-1" {
		t.Error("token for user-2 resolved to user-1")
	}
}
