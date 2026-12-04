package main

import (
	"encoding/json"
	"testing"
)

func TestDeriveContainerCredential(t *testing.T) {
	const secret = "test-lab-jwt-secret"

	a := deriveContainerCredential(secret, "session-a")
	b := deriveContainerCredential(secret, "session-a")
	if a != b {
		t.Fatalf("derivation is not deterministic: %q != %q", a, b)
	}
	if a == "" {
		t.Fatal("derived credential must not be empty")
	}

	other := deriveContainerCredential(secret, "session-b")
	if a == other {
		t.Fatal("different session IDs must derive different credentials")
	}

	otherSecret := deriveContainerCredential("a-different-secret", "session-a")
	if a == otherSecret {
		t.Fatal("different secrets must derive different credentials")
	}
}

func TestDeriveContainerCredential_KnownVector(t *testing.T) {
	const want = "fbfdd69dca7a9357827c62d6163431f1167f57b976044d6e18534e4a495de092"
	got := deriveContainerCredential("test-lab-jwt-secret", "session-a")
	if got != want {
		t.Fatalf("deriveContainerCredential known vector mismatch: got %q, want %q", got, want)
	}
}

func TestWithTTYDAuthToken(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal(withTTYDAuthToken([]byte(`{"AuthToken":"","columns":80,"rows":24}`), "abc"), &m); err != nil {
		t.Fatal(err)
	}
	if m["AuthToken"] != "abc" || m["columns"] != float64(80) {
		t.Fatalf("init frame not rewritten: %v", m)
	}
	for _, passthrough := range []string{"0ls\r", "{not json", ""} {
		if got := string(withTTYDAuthToken([]byte(passthrough), "abc")); got != passthrough {
			t.Fatalf("frame %q altered to %q", passthrough, got)
		}
	}
}
