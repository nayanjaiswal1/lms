package activity

import (
	"slices"
	"testing"
)

func TestOrgVisibleDropsPersonalContent(t *testing.T) {
	got := OrgVisible([]Entry{
		{Kind: KindReflection, Title: "Module 1", Summary: "my private journal"},
		{Kind: "annotation:mistake", Title: "I goed home", Summary: "I went home"},
		{Kind: "annotation:highlight", Title: "quoted text", Summary: "my note"},
		{Kind: KindCardReviewed, Title: "card front", Summary: "Next review in 3d"},
		{Kind: KindQuizAttempt, Title: "Quiz", Summary: "80% - Passed"},
	})
	want := []Entry{
		{Kind: KindReflection, Title: "Module 1"},
		{Kind: KindQuizAttempt, Title: "Quiz", Summary: "80% - Passed"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("OrgVisible = %+v, want %+v", got, want)
	}
}
