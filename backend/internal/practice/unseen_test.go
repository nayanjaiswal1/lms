package practice

import (
	"testing"

	"github.com/mindforge/backend/internal/knowledge"
)

func TestUnseenNeverServesSeenQuestion(t *testing.T) {
	seen := map[string]bool{knowledge.Fingerprint("What is a channel?"): true}
	got := unseen([]Question{{Text: "What is a channel?"}, {Text: "what is  a goroutine?"}, {Text: "What is a goroutine?"}}, seen)
	if len(got) != 1 || got[0].Text != "what is  a goroutine?" {
		t.Fatalf("got %+v, want only the unseen goroutine question once", got)
	}
}

func TestNextDifficultyClimbsOneRung(t *testing.T) {
	if nextDifficulty("beginner") != "intermediate" || nextDifficulty("expert") != "expert" {
		t.Fatal("difficulty ladder wrong")
	}
}
