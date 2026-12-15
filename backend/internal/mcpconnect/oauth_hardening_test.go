package mcpconnect

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/config"
)

func TestValidResource(t *testing.T) {
	rt := &Router{cfg: &config.Config{MCPPublicURL: "https://lms.example"}}
	if !rt.validResource("") || !rt.validResource("https://lms.example/mcp") {
		t.Fatal("empty and canonical resource must be accepted")
	}
	if rt.validResource("https://evil.example/mcp") || rt.validResource("https://lms.example") {
		t.Fatal("a token for another resource must be refused")
	}
}

func TestVerifyPKCE(t *testing.T) {
	verifier := strings.Repeat("a", 43)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if !verifyPKCE(verifier, challenge) {
		t.Fatal("matching verifier must pass")
	}
	if verifyPKCE(strings.Repeat("b", 43), challenge) {
		t.Fatal("wrong verifier must fail")
	}
	if verifyPKCE("short", challenge) || validCodeChallenge("short") || validCodeChallenge(challenge+"=") {
		t.Fatal("malformed verifier/challenge must fail")
	}
}
