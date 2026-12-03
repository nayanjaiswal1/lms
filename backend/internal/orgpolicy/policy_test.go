package orgpolicy

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestIPAllowed(t *testing.T) {
	p := Policy{IPAllowlist: []string{"10.0.0.0/8", "203.0.113.7/32", "2001:db8::/32"}}
	for ip, want := range map[string]bool{
		"10.4.5.6": true, "11.0.0.1": false, "203.0.113.7": true, "203.0.113.8": false,
		"2001:db8::1": true, "2001:dead::1": false, "::ffff:10.1.1.1": true, "garbage": false,
	} {
		if got := p.IPAllowed(ip); got != want {
			t.Errorf("IPAllowed(%q) = %v, want %v", ip, got, want)
		}
	}
	if !(Policy{}).IPAllowed("garbage") {
		t.Error("an empty allowlist must allow everything")
	}
}

func TestNormalizeCIDRs(t *testing.T) {
	got, err := NormalizeCIDRs([]string{" 10.1.2.3/8 ", "192.0.2.9", "10.0.0.0/8", ""})
	if err != nil || !reflect.DeepEqual(got, []string{"10.0.0.0/8", "192.0.2.9/32"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"10.0.0.0/33", "nope", "1.2.3.4/x"} {
		if _, err := NormalizeCIDRs([]string{bad}); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: want ErrInvalid, got %v", bad, err)
		}
	}
	if out, _ := NormalizeCIDRs(nil); out == nil {
		t.Error("must return [] not nil")
	}
}

func TestValidate(t *testing.T) {
	if err := (&Policy{SessionMaxMin: ptr(60), SessionIdleMin: ptr(120)}).Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("idle > max accepted: %v", err)
	}
	if err := (&Policy{MFAGraceDays: 91}).Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("grace 91 accepted: %v", err)
	}
	if err := (&Policy{SessionIdleMin: ptr(1)}).Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("idle 1 accepted: %v", err)
	}
	if err := (&Policy{SessionMaxMin: ptr(480), SessionIdleMin: ptr(30), MFAGraceDays: 7}).Validate(); err != nil {
		t.Errorf("valid policy rejected: %v", err)
	}
}

func TestMFAGrace(t *testing.T) {
	since := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := Policy{RequireMFA: true, MFAGraceDays: 7, MFARequiredSince: &since}
	if p.MFAEnforced(since.Add(6 * 24 * time.Hour)) {
		t.Error("enforced inside the grace period")
	}
	if !p.MFAEnforced(since.Add(7 * 24 * time.Hour)) {
		t.Error("not enforced once the grace period ends")
	}
	p.MFAGraceDays = 0
	if !p.MFAEnforced(since) {
		t.Error("zero grace must enforce immediately")
	}
	p.RequireMFA = false
	if p.MFAEnforced(since.Add(time.Hour)) {
		t.Error("enforced although not required")
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p := Policy{SessionMaxMin: ptr(480), SessionIdleMin: ptr(30)}
	cases := []struct {
		name          string
		started, seen time.Time
		want          bool
	}{
		{"fresh", now.Add(-time.Hour), now.Add(-time.Minute), false},
		{"past max lifetime", now.Add(-481 * time.Minute), now.Add(-time.Minute), true},
		{"idle too long", now.Add(-time.Hour), now.Add(-31 * time.Minute), true},
		{"never seen is not idle", now.Add(-time.Hour), time.Time{}, false},
	}
	for _, c := range cases {
		if got := p.SessionExpired(c.started, c.seen, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
	if (Policy{}).SessionExpired(now.Add(-1000*time.Hour), now.Add(-1000*time.Hour), now) {
		t.Error("no limits must never expire a session")
	}
}
