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

const legacyBaselineChecker = "5b72ad34f45a96ff"

var legacySince = time.Date(2026, 11, 22, 0, 0, 0, 0, time.FixedZone("IST", 5*3600+1800))

const legacySkipImage = "mindforge/lab-debug:1"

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
		return nil, nil
	}
	return &r, nil
}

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
