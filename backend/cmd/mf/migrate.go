package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/release"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// One-shot migration of the lab cache from the old "every image of the bundle" keys to verify.LabKey.
// Delete this file (with its call and test) once the first build has migrated the CI host's cache.
//
// It lives outside the checker closure (scripts/checker-id.sh), so pinning the baseline below does not change it.

// legacyBaselineChecker is the one checker id old passes are carried to: the verifier that introduced the new keys.
// Any later change to a file the id hashes turns the migration off. Carrying bundle-lab passes is sound because on master
// go.mod, go.sum and the verifier packages did not change after 59afe92b, and the change that brought the new keys leaves
// grading alone (it keys the cache and starts the same images by id). The cmd/coursegen files in the id judge only
// recipes, and no recipe pass is carried over.
const legacyBaselineChecker = "5b72ad34f45a96ff"

// legacySince bounds the evidence: every old pass written from this time on came from a verifier that judges labs
// exactly like the baseline one (the verdict code last changed on 2026-11-21 23:10 IST; the only later commit,
// 59afe92b, added the per-lab cache). Older passes are not carried over.
var legacySince = time.Date(2026, 11, 22, 0, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))

// legacySkipImage is never carried over: while the old keys were written, ci-lab-artifacts.sh retagged it in a parallel
// stage and the old verifier started sandboxes by tag, so an old key does not prove which image actually ran.
const legacySkipImage = "mindforge/lab-debug:1"

// migrateLegacyCache writes the new key of every container lab of b whose old key, on the images that exist now,
// holds a recorded pass. It returns how many it wrote; it never overwrites and leaves the old files alone.
// ponytail: the runtime class is taken from this host (old keys did not record it); right for the one CI host.
func migrateLegacyCache(cache verify.DirCache, b release.Bundle, t bundle.Tree, images map[string]verify.Image, checkerID string) (int, error) {
	if checkerID != legacyBaselineChecker {
		return 0, nil
	}
	course, err := bundle.ToCanonical(t)
	if err != nil {
		return 0, fmt.Errorf("migrate lab cache: %w", err)
	}
	specs := verify.LabSpecs(course)
	runtimeID := legacyRuntimeID(manifestImages(b.Manifest), images)
	whole, err := legacyPass(cache.Dir, strings.ReplaceAll(b.Digest, ":", "-")+"."+runtimeID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, ml := range b.Manifest.Labs {
		spec := specs[ml.StableKey]
		if spec == nil || spec.RecipeSpec != nil || spec.LabType == "code" || ml.Image == "" || ml.Image == legacySkipImage {
			continue
		}
		key, err := verify.LabKey(spec, verify.DefaultSeeds, images[ml.Image], checkerID)
		if err != nil {
			return n, fmt.Errorf("migrate lab cache: %w", err)
		}
		if _, done, err := cache.Get(key); err != nil {
			return n, fmt.Errorf("migrate lab cache: %w", err)
		} else if done {
			continue
		}
		hash, err := verify.SpecHash(spec, verify.DefaultSeeds)
		if err != nil {
			return n, fmt.Errorf("migrate lab cache: %w", err)
		}
		// Evidence: the lab's own old entry, or the old whole-bundle pass of this exact bundle digest.
		own, err := legacyPass(cache.Dir, "lab-"+hash+"-"+runtimeID)
		if err != nil {
			return n, err
		}
		var pass *verify.LabResult
		if own != nil && len(own.Labs) == 1 && passedLab(own.Labs[0]) {
			pass = &own.Labs[0]
		} else if whole != nil && whole.Digest == b.Digest && whole.Passed() {
			i := slices.IndexFunc(whole.Labs, func(l verify.LabResult) bool { return l.Key == ml.StableKey })
			if i >= 0 && passedLab(whole.Labs[i]) {
				pass = &whole.Labs[i]
			}
		}
		if pass == nil {
			continue
		}
		if err := cache.Put(key, &verify.Result{Labs: []verify.LabResult{*pass}}); err != nil {
			return n, fmt.Errorf("migrate lab cache: %w", err)
		}
		n++
	}
	return n, nil
}

func passedLab(l verify.LabResult) bool { return l.Skipped == "" && len(l.Failures) == 0 }

// legacyPass reads an old cache file; nil when it does not exist, is not a result, or predates legacySince.
func legacyPass(dir, name string) (*verify.Result, error) {
	path := filepath.Join(dir, name+".json")
	st, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("migrate lab cache: %w", err)
	}
	if st.ModTime().Before(legacySince) {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("migrate lab cache: %w", err)
	}
	var r verify.Result
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, nil // a torn file proves nothing
	}
	return &r, nil
}

// legacyRuntimeID is the old cache key suffix: the short ids of every image of the bundle, in image-name order.
func legacyRuntimeID(names []string, images map[string]verify.Image) string {
	if len(names) == 0 {
		return "routed-no-images"
	}
	ids := make([]string, 0, len(names))
	for _, n := range names {
		id := strings.TrimPrefix(images[n].ID, "sha256:")
		ids = append(ids, id[:min(12, len(id))])
	}
	return "routed-" + strings.Join(ids, ".")
}
