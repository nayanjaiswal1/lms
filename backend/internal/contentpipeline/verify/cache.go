package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

func SpecHash(spec *canonical.LabSpec, seeds []string) (string, error) {
	raw, err := json.Marshal(struct {
		Spec  *canonical.LabSpec
		Seeds []string
	}{spec, seeds})
	if err != nil {
		return "", fmt.Errorf("lab spec hash: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

var keyParts = []string{"runtime class", "image", "checker"}

func LabKey(spec *canonical.LabSpec, seeds []string, img Image, checkerID string) (string, error) {
	h, err := SpecHash(spec, seeds)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{"lab-" + h, img.Class, strings.TrimPrefix(img.ID, "sha256:"), checkerID}, "."), nil
}

type DirCache struct{ Dir string }

func (c DirCache) path(key string) string { return filepath.Join(c.Dir, key+".json") }

func (c DirCache) Get(key string) (*Result, bool, error) {
	raw, err := os.ReadFile(c.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("dir cache read: %w", err)
	}
	var r Result
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, false, nil
	}
	return &r, true, nil
}

func (c DirCache) Put(key string, r *Result) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("dir cache encode: %w", err)
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return fmt.Errorf("dir cache: %w", err)
	}
	tmp, err := os.CreateTemp(c.Dir, ".put-*")
	if err != nil {
		return fmt.Errorf("dir cache: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("dir cache write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("dir cache write: %w", err)
	}
	if err := os.Rename(tmp.Name(), c.path(key)); err != nil {
		return fmt.Errorf("dir cache: %w", err)
	}
	return nil
}

func (c DirCache) missReason(key string) string {
	want := strings.Split(key, ".")
	paths, err := filepath.Glob(filepath.Join(c.Dir, want[0]+".*.json"))
	var closest []string
	for _, p := range paths {
		got := strings.Split(strings.TrimSuffix(filepath.Base(p), ".json"), ".")
		if len(got) != len(want) {
			continue
		}
		var changed []string
		for i, name := range keyParts {
			if got[i+1] != want[i+1] {
				changed = append(changed, name)
			}
		}
		if closest == nil || len(changed) < len(closest) {
			closest = changed
		}
	}
	if err != nil || len(closest) == 0 {
		return "no pass recorded for this lab content (new or edited lab, or other seeds)"
	}
	return "changed: " + strings.Join(closest, ", ")
}
