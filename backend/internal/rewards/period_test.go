package rewards

import (
	"testing"
	"time"
)

func TestPeriodSince(t *testing.T) {
	now := time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC)
	if got, ok := PeriodSince("week", now); !ok || !got.Equal(now.AddDate(0, 0, -7)) {
		t.Fatalf("week: %v %v", got, ok)
	}
	if _, ok := PeriodSince("month", now); !ok {
		t.Fatal("month rejected")
	}
	if _, ok := PeriodSince("year", now); ok {
		t.Fatal("year accepted")
	}
}
