package drift_test

import (
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/drift"
)

// The committed bundles must reproduce every id and row hash of the baseline
// that the legacy seed produced (M8 nightly drift check, offline).
func TestBundlesMatchBaseline(t *testing.T) {
	n, err := drift.CheckDir("../../../../content/bundles", "../../../../content/baseline-ids.json")
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no rows compared")
	}
}

func TestDriftDetectsChangedRow(t *testing.T) {
	trees, err := drift.ReadBundles("../../../../content/bundles")
	if err != nil {
		t.Fatal(err)
	}
	want, err := drift.ReadBaseline("../../../../content/baseline-ids.json")
	if err != nil {
		t.Fatal(err)
	}
	want[0].SHA256 = "00"
	if _, err := drift.Check(trees, want); err == nil {
		t.Fatal("a changed baseline hash was not reported")
	}
}
