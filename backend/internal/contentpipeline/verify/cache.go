package verify

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// Cache stores finished results by Key(digest, runtimeID). Implementations
// must be safe for concurrent use. Tenant verification does not cache (a
// digest-keyed result would be shared across tenants); MemCache serves tests
// and single-run CLIs.
type Cache interface {
	Get(ctx context.Context, key string) (*Result, bool, error)
	Put(ctx context.Context, key string, r *Result) error
}

// Key is the cache key: the bundle digest plus the runtime the labs ran on.
func Key(digest, runtimeID string) string { return digest + "-" + runtimeID }

// LabKey is the per-lab cache key: everything a container lab's run depends on (its whole spec, the seeds it is
// verified under) plus the runtime. The lab's stable key is excluded, so renaming a lab does not re-run it.
func LabKey(spec *canonical.LabSpec, seeds []string, runtimeID string) (string, error) {
	raw, err := json.Marshal(struct {
		Spec  *canonical.LabSpec
		Seeds []string
	}{spec, seeds})
	if err != nil {
		return "", fmt.Errorf("lab key: %w", err)
	}
	sum := sha256.Sum256(raw)
	return "lab-" + hex.EncodeToString(sum[:]) + "-" + runtimeID, nil
}

// DirCache is a Cache of one JSON file per key under Dir (shared across processes; writes are atomic).
type DirCache struct{ Dir string }

func (c DirCache) path(key string) string { return filepath.Join(c.Dir, key+".json") }

func (c DirCache) Get(_ context.Context, key string) (*Result, bool, error) {
	raw, err := os.ReadFile(c.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("dir cache read: %w", err)
	}
	var r Result
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, false, nil // a torn or foreign file is a miss; the next Put replaces it
	}
	return &r, true, nil
}

func (c DirCache) Put(_ context.Context, key string, r *Result) error {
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
	defer func() { _ = os.Remove(tmp.Name()) }() // best-effort: gone after a successful rename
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

// MemCache is an in-process Cache.
type MemCache struct {
	mu sync.Mutex
	m  map[string]*Result
}

func (c *MemCache) Get(_ context.Context, key string) (*Result, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.m[key]
	return r, ok, nil
}

func (c *MemCache) Put(_ context.Context, key string, r *Result) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]*Result{}
	}
	c.m[key] = r
	return nil
}
