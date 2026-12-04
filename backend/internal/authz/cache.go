package authz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	cacheKeyPrefix    = "rbac:perms:"
	cacheTTL          = 5 * time.Minute
	invalidateChannel = "rbac:invalidate"
)

type Cache struct {
	rdb *redis.Client
}

func NewCache(rdb *redis.Client) *Cache {
	return &Cache{rdb: rdb}
}

func cacheKey(tenantID, userID string) string {
	return cacheKeyPrefix + tenantID + ":" + userID
}

func (c *Cache) Get(ctx context.Context, tenantID, userID string) ([]string, error) {
	raw, err := c.rdb.Get(ctx, cacheKey(tenantID, userID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("authz cache: get: %w", err)
	}

	var codes []string
	if err := json.Unmarshal(raw, &codes); err != nil {
		return nil, fmt.Errorf("authz cache: get: unmarshal: %w", err)
	}
	return codes, nil
}

func (c *Cache) Set(ctx context.Context, tenantID, userID string, codes []string) error {
	raw, err := json.Marshal(codes)
	if err != nil {
		return fmt.Errorf("authz cache: set: marshal: %w", err)
	}
	if err := c.rdb.SetEx(ctx, cacheKey(tenantID, userID), raw, cacheTTL).Err(); err != nil {
		return fmt.Errorf("authz cache: set: %w", err)
	}
	return nil
}

func (c *Cache) Invalidate(ctx context.Context, tenantID, userID string) error {
	if err := c.rdb.Del(ctx, cacheKey(tenantID, userID)).Err(); err != nil {
		return fmt.Errorf("authz cache: invalidate: del: %w", err)
	}
	if err := c.rdb.Publish(ctx, invalidateChannel, tenantID+":"+userID).Err(); err != nil {
		return fmt.Errorf("authz cache: invalidate: publish: %w", err)
	}
	return nil
}
