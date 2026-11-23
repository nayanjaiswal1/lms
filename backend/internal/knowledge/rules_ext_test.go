package knowledge_test

import (
	"testing"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/mistakes"
)

// knowledge cannot import mistakes outside tests (import cycle once practice
// calls knowledge), so its copy of the mastery interval is pinned here.
func TestMasteryIntervalMatchesMistakes(t *testing.T) {
	if knowledge.MasteryIntervalDays != mistakes.MasteredIntervalDays {
		t.Fatalf("knowledge %d != mistakes %d", knowledge.MasteryIntervalDays, mistakes.MasteredIntervalDays)
	}
}
