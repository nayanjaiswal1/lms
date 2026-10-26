package gitlab

import (
	"context"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/ai"
)

const testMaxDiffChars = 16000

func TestBuildReviewPromptSkipsDeletedFiles(t *testing.T) {
	mr := &GitlabMergeRequest{Title: "Add login"}
	changes := []MRChange{
		{NewPath: "old.go", DeletedFile: true, Diff: "should not appear"},
		{NewPath: "new.go", Diff: "+func Login() {}"},
	}
	got := buildReviewPrompt(mr, changes, testMaxDiffChars)
	if got == "" {
		t.Fatal("expected non-empty prompt")
	}
	if want := "should not appear"; strings.Contains(got, want) {
		t.Errorf("prompt should skip deleted files, got: %s", got)
	}
	if want := "new.go"; !strings.Contains(got, want) {
		t.Errorf("prompt should include non-deleted file %q, got: %s", want, got)
	}
}

func TestBuildReviewPromptEmptyWhenNothingToReview(t *testing.T) {
	mr := &GitlabMergeRequest{Title: "Delete dead code"}
	changes := []MRChange{{NewPath: "dead.go", DeletedFile: true}}
	if got := buildReviewPrompt(mr, changes, testMaxDiffChars); got != "" {
		t.Errorf("expected empty prompt when every change is a deletion, got: %s", got)
	}
}

func TestBuildReviewPromptTruncatesLargeDiff(t *testing.T) {
	big := make([]byte, testMaxDiffChars+5000)
	for i := range big {
		big[i] = 'a'
	}
	mr := &GitlabMergeRequest{Title: "Huge change"}
	changes := []MRChange{{NewPath: "huge.go", Diff: string(big)}}
	got := buildReviewPrompt(mr, changes, testMaxDiffChars)
	if !strings.Contains(got, "(truncated)") {
		t.Errorf("expected truncation marker in prompt for an oversized diff")
	}
	if len(got) > testMaxDiffChars+500 {
		t.Errorf("prompt length %d not bounded near maxDiffChars=%d", len(got), testMaxDiffChars)
	}
}

// countingProvider reports a token count proportional to the prompt length.
type countingProvider struct {
	ai.NoopProvider
	charsPerToken int
	unsupported   bool
}

func (p countingProvider) CountTokens(_ context.Context, req ai.CompletionRequest) (int, error) {
	if p.unsupported {
		return 0, ai.ErrTokenCountUnsupported
	}
	return len(req.UserPrompt) / p.charsPerToken, nil
}

// TestFitReviewPromptShrinksToTokenBudget: a dense diff (2 chars a token, so
// the first 4-chars-a-token guess is twice too big) is cut until the counted
// prompt fits without wasting most of the budget, and a provider that can't
// count gets the conservative budget.
func TestFitReviewPromptShrinksToTokenBudget(t *testing.T) {
	ctx := context.Background()
	mr := &GitlabMergeRequest{Title: "Huge change"}
	changes := []MRChange{{NewPath: "huge.go", Diff: strings.Repeat("ab", aiReviewMaxPromptTokens*4)}}

	dense := countingProvider{charsPerToken: 2}
	got, err := fitReviewPrompt(ctx, &dense, mr, changes)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := dense.CountTokens(ctx, ai.CompletionRequest{UserPrompt: got})
	if n > aiReviewMaxPromptTokens || n < aiReviewMaxPromptTokens*8/10 {
		t.Errorf("fitted prompt is %d tokens, want just under the %d budget", n, aiReviewMaxPromptTokens)
	}

	got, err = fitReviewPrompt(ctx, &countingProvider{unsupported: true}, mr, changes)
	if err != nil || len(got) > aiReviewMaxPromptTokens*aiReviewMinCharsPerToken+500 {
		t.Errorf("uncountable provider: len=%d err=%v, want the conservative budget", len(got), err)
	}
}
