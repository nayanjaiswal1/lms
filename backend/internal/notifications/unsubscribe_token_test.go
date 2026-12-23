package notifications

import (
	"strings"
	"testing"
)

func TestTokenVerify(t *testing.T) {
	secret := strings.Repeat("ab", 16)
	tok := TokenFor(secret, KeyRevisionDigest, "user-1")

	if id, ok := VerifyFor(secret, KeyRevisionDigest, tok); !ok || id != "user-1" {
		t.Fatalf("valid token: got %q, %v", id, ok)
	}

	forged := TokenFor(secret, KeyRevisionDigest, "user-2")
	for name, bad := range map[string]string{
		"tampered":     tok[:len(tok)-2] + "AA",
		"other secret": TokenFor(strings.Repeat("cd", 17), KeyRevisionDigest, "user-1"),
		"garbage":      "!!!",
		"empty":        "",
	} {
		if _, ok := VerifyFor(secret, KeyRevisionDigest, bad); ok {
			t.Errorf("%s token verified", name)
		}
	}
	if id, _ := VerifyFor(secret, KeyRevisionDigest, forged); id == "user-1" {
		t.Error("token for user-2 resolved to user-1")
	}
	if _, ok := VerifyFor(secret, PrefKey(ChannelEmail, CategoryOps), tok); ok {
		t.Error("a revision_digest token unsubscribed a different category")
	}
}

func TestUnsubscribableKeys(t *testing.T) {
	for _, k := range []string{KeyRevisionDigest, KeyPathReminder, KeyWeeklyRecap, "email.assignments", "email.other"} {
		if !unsubscribable(k) {
			t.Errorf("%q should be unsubscribable", k)
		}
	}
	for _, k := range []string{"push.paths", "email.bogus", "quiet_start", "timezone", ""} {
		if unsubscribable(k) {
			t.Errorf("%q should not be unsubscribable", k)
		}
	}
}
