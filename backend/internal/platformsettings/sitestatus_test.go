package platformsettings

import (
	"errors"
	"testing"
	"time"
)

func TestBannerActiveAt(t *testing.T) {
	at := func(h int) *time.Time { v := time.Date(2026, 1, 1, h, 0, 0, 0, time.UTC); return &v }
	now := *at(12)
	cases := []struct {
		name string
		b    Banner
		want bool
	}{
		{"no window", Banner{}, true},
		{"before start", Banner{StartsAt: at(13)}, false},
		{"at start", Banner{StartsAt: at(12)}, true},
		{"before end", Banner{EndsAt: at(13)}, true},
		{"at end", Banner{EndsAt: at(12)}, false},
		{"after end", Banner{StartsAt: at(1), EndsAt: at(11)}, false},
		{"inside", Banner{StartsAt: at(11), EndsAt: at(13)}, true},
	}
	for _, c := range cases {
		if got := c.b.ActiveAt(now); got != c.want {
			t.Errorf("%s: ActiveAt = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBannerValidate(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Hour)
	bad := []Banner{
		{Message: "  ", Severity: SeverityInfo},
		{Message: "x", Severity: "loud"},
		{Message: "x", Severity: SeverityWarn, StartsAt: &t1, EndsAt: &t0},
		{Message: "x", Severity: SeverityWarn, StartsAt: &t0, EndsAt: &t0},
	}
	for i, b := range bad {
		if err := b.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("case %d: err = %v, want ErrInvalid", i, err)
		}
	}
	ok := Banner{Message: "  Planned downtime  ", Severity: SeverityCritical, StartsAt: &t0, EndsAt: &t1}
	if err := ok.Validate(); err != nil || ok.Message != "Planned downtime" {
		t.Errorf("valid banner: err=%v message=%q", err, ok.Message)
	}
}
