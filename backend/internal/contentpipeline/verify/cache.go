package verify

import (
	"context"
	"sync"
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
