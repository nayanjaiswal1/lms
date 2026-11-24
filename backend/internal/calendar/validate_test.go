package calendar

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeAndValidateEvent_KindStatusCompanyRound(t *testing.T) {
	base := func() Event {
		return Event{EventType: "custom", Title: "Onsite", StartsAt: time.Now()}
	}
	long := strings.Repeat("x", MaxLabelLen+1)

	e, err := normalizeAndValidateEvent(base())
	if err != nil || e.Kind != KindOther || e.Status != EventStatusScheduled {
		t.Fatalf("defaults: kind=%q status=%q err=%v", e.Kind, e.Status, err)
	}
	for name, mut := range map[string]func(*Event){
		"bad kind":     func(e *Event) { e.Kind = "party" },
		"bad status":   func(e *Event) { e.Status = "ghosted" },
		"long company": func(e *Event) { e.Company = &long },
		"long round":   func(e *Event) { e.Round = &long },
	} {
		ev := base()
		mut(&ev)
		if _, err := normalizeAndValidateEvent(ev); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", name, err)
		}
	}
	ev := base()
	ev.Kind, ev.Status = KindInterview, "offer"
	if _, err := normalizeAndValidateEvent(ev); err != nil {
		t.Errorf("valid interview/offer rejected: %v", err)
	}
}

// The DB CHECK is length() (characters), so multi-byte labels must be measured in runes.
func TestNormalizeAndValidateEvent_LabelLengthInRunes(t *testing.T) {
	ev := func(label string) Event {
		return Event{EventType: "custom", Title: "x", StartsAt: time.Now(), Company: &label}
	}
	if _, err := normalizeAndValidateEvent(ev(strings.Repeat("\u00e9", MaxLabelLen))); err != nil {
		t.Errorf("120 characters (240 bytes) must be accepted: %v", err)
	}
	if _, err := normalizeAndValidateEvent(ev(strings.Repeat("\u00e9", MaxLabelLen+1))); !errors.Is(err, ErrInvalid) {
		t.Errorf("121 characters must be rejected, got %v", err)
	}
}

func TestCheckStatusChange(t *testing.T) {
	rule := "FREQ=WEEKLY"
	cases := []struct {
		name        string
		base, patch Event
		ok          bool
	}{
		{"outcome on one-off", Event{Status: "scheduled"}, Event{Status: "done"}, true},
		{"cancel via status", Event{Status: "scheduled"}, Event{Status: "cancelled"}, false},
		{"restore via status", Event{Status: "cancelled"}, Event{Status: "scheduled"}, false},
		{"outcome on series", Event{Status: "scheduled", RecurrenceRule: &rule}, Event{Status: "offer", RecurrenceRule: &rule}, false},
		{"series unchanged", Event{Status: "scheduled", RecurrenceRule: &rule}, Event{Status: "scheduled", RecurrenceRule: &rule}, true},
	}
	for _, c := range cases {
		if err := checkStatusChange(c.base, c.patch); (err == nil) != c.ok {
			t.Errorf("%s: ok=%v err=%v", c.name, c.ok, err)
		}
	}
}
