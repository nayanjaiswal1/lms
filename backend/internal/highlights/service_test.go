package highlights

import (
	"strings"
	"testing"
)

func TestComputeHash_ScopedBySourceID(t *testing.T) {
	a := computeHash("index", "lesson", "lesson-docker-1")
	b := computeHash("index", "lesson", "lesson-sql-1")
	if a == b {
		t.Fatalf("computeHash must differ across source_id, got same hash %q for both", a)
	}

	c := computeHash("Index", "lesson", "lesson-docker-1")
	if a != c {
		t.Fatalf("computeHash must be case/whitespace-normalized and stable, got %q vs %q", a, c)
	}
}

func TestBuildExplainUserPrompt_IncludesSourceContext(t *testing.T) {
	req := ExplainRequest{
		SourceType:   SourceTypeLesson,
		SourceID:     "lesson-1",
		SelectedText: "index",
	}

	prompt := buildExplainUserPrompt(req)

	if !strings.Contains(prompt, "index") {
		t.Fatalf("prompt must include the highlighted text, got:\n%s", prompt)
	}
}

func TestBuildExplainUserPrompt_WikiPageSource(t *testing.T) {
	req := ExplainRequest{
		SourceType:   SourceTypeWikiPage,
		SourceID:     "page-1",
		SelectedText: "idempotent",
	}

	prompt := buildExplainUserPrompt(req)

	if !strings.Contains(prompt, "idempotent") {
		t.Fatalf("prompt must include the highlighted text, got:\n%s", prompt)
	}
}
