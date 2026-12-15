package notifications

import (
	"errors"
	"testing"
	"time"
)

func TestQuietUntil(t *testing.T) {
	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	at := func(h, m int) time.Time { return time.Date(2026, 12, 15, h, m, 0, 0, kolkata).UTC() }
	cases := []struct {
		name       string
		now        time.Time
		start, end int
		want       time.Time
		quiet      bool
	}{
		{"overnight late evening defers to next morning", at(23, 30), 22, 7, time.Date(2026, 12, 16, 7, 0, 0, 0, kolkata), true},
		{"overnight early morning defers to same morning", at(3, 0), 22, 7, time.Date(2026, 12, 15, 7, 0, 0, 0, kolkata), true},
		{"overnight daytime is not quiet", at(12, 0), 22, 7, time.Time{}, false},
		{"end hour itself is not quiet", at(7, 0), 22, 7, time.Time{}, false},
		{"midnight start is a valid hour", at(0, 15), 0, 6, time.Date(2026, 12, 15, 6, 0, 0, 0, kolkata), true},
		{"same-day window", at(13, 59), 13, 14, time.Date(2026, 12, 15, 14, 0, 0, 0, kolkata), true},
		{"start equal to end is off", at(9, 0), 9, 9, time.Time{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, quiet := QuietUntil(c.now, kolkata, c.start, c.end)
			if quiet != c.quiet || !got.Equal(c.want) {
				t.Fatalf("QuietUntil = %v, %v; want %v, %v", got, quiet, c.want, c.quiet)
			}
		})
	}
}

func TestQuietUntilUsesUserTimezoneNotUTC(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 15, 3, 0, 0, 0, time.UTC)
	if _, quiet := QuietUntil(now, ny, 22, 7); !quiet {
		t.Fatal("22:00 in New York is inside 22-7 but was not quiet")
	}
	if _, quiet := QuietUntil(now, time.UTC, 22, 7); !quiet {
		t.Fatal("03:00 UTC is inside 22-7 but was not quiet")
	}
	if _, quiet := QuietUntil(now, ny, 0, 6); quiet {
		t.Fatal("22:00 in New York is outside 0-6 but was quiet")
	}
}

func TestPrefsEnabledDefaultsOnAndRespectsFalse(t *testing.T) {
	p := Prefs{"email.paths": false, "push.paths": true}
	if p.Enabled(ChannelEmail, CategoryPaths) {
		t.Error("email.paths=false should disable")
	}
	if !p.Enabled(ChannelPush, CategoryPaths) || !p.Enabled(ChannelEmail, CategoryOps) {
		t.Error("unset or true should enable")
	}
}

func TestCategory(t *testing.T) {
	for typ, want := range map[string]string{
		"assignment_overdue": CategoryAssignments, "path_buddy_request": CategoryPaths,
		"workspace.added_to_project": CategoryWorkspace, "workspace_bug_s1": CategoryWorkspace,
		"gitlab.ci_failed": CategoryWorkspace, "lab_provisioning_unstable": CategoryLabs,
		"content.approval_requested": CategoryContent, "ops.health": CategoryOps, "something_new": CategoryOther,
	} {
		if got := Category(typ); got != want {
			t.Errorf("Category(%q) = %q, want %q", typ, got, want)
		}
	}
}

func TestValidatePrefs(t *testing.T) {
	ok := map[string]any{"email.paths": false, "quiet_start": 0.0, "quiet_end": 23.0, "weekly_recap": true, "email": true}
	if err := ValidatePrefs(ok); err != nil {
		t.Fatalf("valid prefs rejected: %v", err)
	}
	for _, bad := range []map[string]any{
		{"quiet_start": 24.0}, {"quiet_end": 6.5}, {"quiet_start": "6"},
		{"email.unknown": true}, {"push.paths": "no"},
	} {
		if err := ValidatePrefs(bad); !errors.Is(err, ErrInvalidPrefs) {
			t.Errorf("ValidatePrefs(%v) = %v, want ErrInvalidPrefs", bad, err)
		}
	}
}
