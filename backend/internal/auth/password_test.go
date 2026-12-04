package auth

import "testing"

// A locked account must be refused, and the message must not distinguish a
// suspension from a self-deactivation.
func TestAccountLockedMessage(t *testing.T) {
	if msg := accountLockedMessage(StatusActive); msg != "" {
		t.Fatalf("active account must not be locked, got %q", msg)
	}

	suspended := accountLockedMessage(StatusSuspended)
	deactivated := accountLockedMessage(StatusDeactivated)
	if suspended == "" || deactivated == "" {
		t.Fatal("non-active statuses must produce a message")
	}
	if suspended != deactivated {
		t.Fatalf("messages must not distinguish the two states: %q vs %q", suspended, deactivated)
	}
}
