package mcpconnect

import (
	"reflect"
	"testing"
)

func TestClassifyRelated_ThresholdEdges(t *testing.T) {
	const dup, rel = 0.88, 0.78
	cases := []struct {
		name            string
		trigram, cosine float64
		want            string
	}{
		{"cosine at dup threshold", 0, 0.88, matchDuplicate},
		{"cosine just under dup, no title overlap", 0, 0.879, matchRelated},
		{"strong title overlap lifts a related cosine to duplicate", 0.6, 0.78, matchDuplicate},
		{"title overlap just under the lift", 0.599, 0.78, matchRelated},
		{"strong title overlap alone never blocks", 0.95, 0.779, matchRelated},
		{"cosine at related threshold", 0, 0.78, matchRelated},
		{"trigram at its threshold is not a match", 0.3, 0.779, ""},
		{"trigram just over its threshold", 0.31, 0, matchRelated},
		{"unrelated", 0.1, 0.5, ""},
	}
	for _, c := range cases {
		if got := classifyRelated(c.trigram, c.cosine, dup, rel); got != c.want {
			t.Errorf("%s: classifyRelated(%v, %v) = %q, want %q", c.name, c.trigram, c.cosine, got, c.want)
		}
	}
}

// A cached vector is reused only while its hash still matches the content; changed or missing ones are
// queued for embedding, up to the limit, and a stale vector is never compared.
func TestStaleCandidates(t *testing.T) {
	v := []float32{1, 0}
	cands := []relatedCandidate{
		{hash: "a", storedHash: "a", vec: v},  // fresh
		{hash: "b2", storedHash: "b", vec: v}, // content changed
		{hash: "c"},                           // never embedded
		{hash: "d"},                           // over the limit
	}
	if got, want := staleCandidates(cands, 2), []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("stale = %v, want %v", got, want)
	}
	if cands[0].vec == nil || cands[1].vec != nil {
		t.Errorf("fresh vector must be kept and stale one dropped: %v / %v", cands[0].vec, cands[1].vec)
	}
}

// Duplicates outrank a higher-scoring look-alike, and a candidate whose vector has another size cannot match.
func TestRankRelated(t *testing.T) {
	cand := func(id string, vec []float32) relatedCandidate {
		return relatedCandidate{relatedHit: relatedHit{ID: id}, vec: vec}
	}
	cands := []relatedCandidate{cand("lookalike", []float32{0, 1}), cand("same", []float32{1, 0}), cand("resized", []float32{1, 0, 0})}
	trig := []relatedHit{{ID: "lookalike", Score: 0.95, Match: matchRelated}}
	got := rankRelated([]float32{1, 0}, cands, trig, 0.88, 0.78)
	if len(got) != 2 || got[0].ID != "same" || got[0].Match != matchDuplicate || got[1].ID != "lookalike" || got[1].Match != matchRelated {
		t.Errorf("got %+v, want [same duplicate, lookalike related]", got)
	}
}
