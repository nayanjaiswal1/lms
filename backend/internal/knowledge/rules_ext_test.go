package knowledge_test

import (
	"testing"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/mistakes"
)

func TestMasteryIntervalMatchesMistakes(t *testing.T) {
	if knowledge.MasteryIntervalDays != mistakes.MasteredIntervalDays {
		t.Fatalf("knowledge %d != mistakes %d", knowledge.MasteryIntervalDays, mistakes.MasteredIntervalDays)
	}
}
