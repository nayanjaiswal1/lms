package courses

import (
	"fmt"
	"math"
	"testing"
)

func cand(id string, tags []string, co, learners int) relatedCandidate {
	return relatedCandidate{RelatedCourse: RelatedCourse{ID: id, Title: id}, tags: tags, coEnrolled: co, learners: learners}
}

func TestRankRelatedCourses(t *testing.T) {
	src := relatedSource{title: "Go", tags: []string{"go", "Backend"}}
	cands := []relatedCandidate{
		cand("popular", nil, 0, 500),
		cand("topical", []string{"backend", "GO"}, 0, 3),
		cand("together", nil, 40, 40),
	}

	got := rankRelatedCourses(src, cands, nil)
	if got[0].ID != "topical" || got[0].Reason != ReasonSameTopics {
		t.Fatalf("without embeddings the topic match leads: %+v", got)
	}
	if got[1].ID != "together" || got[1].Reason != ReasonTakenTogether {
		t.Fatalf("co-enrolment second: %+v", got)
	}

	got = rankRelatedCourses(src, cands, []float64{0.95, 0.1, 0.1})
	if got[0].ID != "popular" || got[0].Reason != ReasonSimilar {
		t.Fatalf("with embeddings the most similar leads: %+v", got)
	}

	cold := rankRelatedCourses(relatedSource{title: "x"}, []relatedCandidate{cand("a", nil, 0, 0), cand("b", nil, 0, 0)}, nil)
	for _, c := range cold {
		if math.IsNaN(c.Score) || c.Score != 0 || c.Reason != ReasonPopular {
			t.Fatalf("empty signals must score 0 with a reason, got %+v", c)
		}
	}
	if cold[0].ID != "a" {
		t.Fatalf("ties break by title: %+v", cold)
	}

	many := make([]relatedCandidate, 10)
	for i := range many {
		many[i] = cand(fmt.Sprint(i), nil, i, i)
	}
	if n := len(rankRelatedCourses(src, many, nil)); n != relatedLimit {
		t.Fatalf("got %d, want %d", n, relatedLimit)
	}
}
