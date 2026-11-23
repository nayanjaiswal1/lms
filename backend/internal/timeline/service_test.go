package timeline

import (
	"testing"
	"time"
)

func TestMerge_OrderCapAndEmpty(t *testing.T) {
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	if f := Merge(nil, now, MaxTokens); f.Items == nil || len(f.Items) != 0 || f.Truncated {
		t.Fatalf("empty feed must be [] and not truncated: %+v", f)
	}

	items := []Item{
		{At: now.Add(48 * time.Hour), Type: TypeEvent, Title: "later"},
		{At: now.Add(-72 * time.Hour), Type: TypeAttempt, Title: "attempt"},
		{At: now.Add(-time.Hour), Type: TypeEvent, Title: "earlier"},
	}
	f := Merge(items, now, MaxTokens)
	if f.Truncated || len(f.Items) != 3 || f.Items[0].Title != "attempt" || f.Items[1].Title != "earlier" || f.Items[2].Title != "later" {
		t.Fatalf("want time ascending, untruncated: %+v", f)
	}

	// A tiny budget keeps events before attempts, nearest to now first.
	small := Merge(items, now, 40)
	if !small.Truncated || len(small.Items) == 0 || len(small.Items) >= 3 || small.Items[0].Type != TypeEvent {
		t.Fatalf("cap should truncate and keep events first: %+v", small)
	}
}
