package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// The migration may only carry a recorded, recent pass to the pinned checker: anything else would turn an
// unverified lab into a pass.
func TestMigrateLegacyCache(t *testing.T) {
	const own, other = "sha256:aaaaaaaaaaaaaaaa", "sha256:bbbbbbbbbbbbbbbb"
	lab := func(key, env string) *canonical.Document {
		return &canonical.Document{Kind: canonical.KindLab, Lab: &canonical.Lab{
			Common: canonical.Common{Kind: canonical.KindLab, IDKey: key, Course: "c", Section: "s", SectionTitle: "S", Title: key},
			LabSpec: canonical.LabSpec{LabType: "terminal", Environment: env,
				Tasks: []canonical.Task{{IDKey: "t1", Title: "T", Description: "d", Points: 1, VerificationScript: "v-" + key, SolutionScript: "s"}}},
		}}
	}
	meta := canonical.CourseMeta{Slug: "c", Title: "C", Description: "d", Difficulty: "beginner"}
	tr, err := bundle.FromCanonical(bundle.Course{Meta: meta, Docs: []*canonical.Document{
		lab("passed", "img:1"), lab("never-passed", "img:2"), lab("retagged", legacySkipImage)}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := release.Build(tr)
	if err != nil {
		t.Fatal(err)
	}
	course, err := bundle.ToCanonical(tr)
	if err != nil {
		t.Fatal(err)
	}
	images := map[string]verify.Image{"img:1": {ID: own, Class: "runc"}, "img:2": {ID: other, Class: "runc"}, legacySkipImage: {ID: own, Class: "runc"}}
	runtimeID := legacyRuntimeID(manifestImages(b.Manifest), images)

	keys, hashes := map[string]string{}, map[string]string{} // by environment
	for _, s := range verify.LabSpecs(course) {
		if hashes[s.Environment], err = verify.SpecHash(s, verify.DefaultSeeds); err != nil {
			t.Fatal(err)
		}
		if keys[s.Environment], err = verify.LabKey(s, verify.DefaultSeeds, images[s.Environment], legacyBaselineChecker); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name    string
		checker string
		written time.Time
		want    int
	}{
		{"recent pass is carried to the baseline checker", legacyBaselineChecker, legacySince.Add(time.Hour), 1},
		{"another checker gets nothing", "ffffffffffffffff", legacySince.Add(time.Hour), 0},
		{"a pass older than the verdict code gets nothing", legacyBaselineChecker, legacySince.Add(-time.Hour), 0},
	} {
		cache := verify.DirCache{Dir: t.TempDir()}
		// Old per-lab passes exist for "passed" and for the retagged image; "never-passed" has none.
		for _, env := range []string{"img:1", legacySkipImage} {
			raw, err := json.Marshal(verify.Result{Labs: []verify.LabResult{{Key: "x"}}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(cache.Dir, "lab-"+hashes[env]+"-"+runtimeID+".json")
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(path, tc.written, tc.written); err != nil {
				t.Fatal(err)
			}
		}
		n, err := migrateLegacyCache(cache, b, tr, images, tc.checker)
		if err != nil || n != tc.want {
			t.Fatalf("%s: migrated %d, err %v, want %d", tc.name, n, err, tc.want)
		}
		for env, key := range keys {
			_, hit, err := cache.Get(key)
			if err != nil || hit != (tc.want == 1 && env == "img:1") {
				t.Errorf("%s: %s cached = %t (err %v)", tc.name, env, hit, err)
			}
		}
	}
}
