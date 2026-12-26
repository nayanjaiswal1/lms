package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	cacheTTL  = 30 * time.Second
	jtiPrefix = "jti:blocked:"
	svPrefix  = "sv:"
	sidPrefix = "sid:"

	sidLive  = "1"
	sidEnded = "0"
)

var errSessionEnded = errors.New("session revoked (ended session)")

type Cache struct {
	rdb  *redis.Client
	pool *pgxpool.Pool
}

func NewCache(rdb *redis.Client, pool *pgxpool.Pool) *Cache {
	return &Cache{rdb: rdb, pool: pool}
}

func (c *Cache) BlockJTI(ctx context.Context, jti string, tokenExpiry time.Time) error {
	ttl := time.Until(tokenExpiry)
	if ttl <= 0 {
		return nil
	}
	if err := c.rdb.Set(ctx, jtiPrefix+jti, "1", ttl).Err(); err != nil {
		return fmt.Errorf("block jti: %w", err)
	}
	return nil
}

func (c *Cache) RevokeJTI(ctx context.Context, jti, userID string, tokenExpiry time.Time, reason string) error {
	if _, err := c.pool.Exec(ctx,
		`INSERT INTO jti_blocklist (jti, user_id, expires_at, reason)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT DO NOTHING`,
		jti, userID, tokenExpiry, reason,
	); err != nil {
		return fmt.Errorf("insert jti_blocklist: %w", err)
	}
	return c.BlockJTI(ctx, jti, tokenExpiry)
}

func (c *Cache) CheckSession(ctx context.Context, jti, userID, familyID string, claimVersion int) error {
	pipe := c.rdb.Pipeline()
	blocked := pipe.Exists(ctx, jtiPrefix+jti)
	version := pipe.Get(ctx, svPrefix+userID)
	var family *redis.StringCmd
	if familyID != "" {
		family = pipe.Get(ctx, sidPrefix+familyID)
	}
	_, _ = pipe.Exec(ctx)

	if blocked.Err() != nil {
		if c.IsJTIBlocked(ctx, jti) {
			return fmt.Errorf("session revoked (blocked jti)")
		}
	} else if blocked.Val() > 0 {
		return fmt.Errorf("session revoked (blocked jti)")
	}

	if cached, err := version.Int(); err != nil {
		if err := c.CheckVersion(ctx, userID, claimVersion); err != nil {
			return err
		}
	} else if claimVersion != cached {
		return fmt.Errorf("session version mismatch")
	}

	if family == nil {
		return nil
	}
	switch family.Val() {
	case sidLive:
		return nil
	case sidEnded:
		return errSessionEnded
	}
	return c.checkFamily(ctx, userID, familyID)
}

func (c *Cache) checkFamily(ctx context.Context, userID, familyID string) error {
	var live bool
	if err := c.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM refresh_tokens
		 WHERE family_id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > now())`,
		familyID, userID,
	).Scan(&live); err != nil {
		return fmt.Errorf("check session family: %w", err)
	}
	state := sidEnded
	if live {
		state = sidLive
	}

	_ = c.rdb.SetNX(ctx, sidPrefix+familyID, state, cacheTTL).Err()
	if !live {
		return errSessionEnded
	}
	return nil
}

func (c *Cache) EndFamilies(ctx context.Context, familyIDs ...string) {
	if len(familyIDs) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	pipe := c.rdb.Pipeline()
	for _, id := range familyIDs {
		pipe.Set(ctx, sidPrefix+id, sidEnded, cacheTTL)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		slog.ErrorContext(ctx, "session: publish ended sessions", "error", err, "count", len(familyIDs))
	}
}

func (c *Cache) IsJTIBlocked(ctx context.Context, jti string) bool {
	val, err := c.rdb.Exists(ctx, jtiPrefix+jti).Result()
	if err == nil {
		return val > 0
	}
	var exists bool
	if err := c.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM jti_blocklist WHERE jti = $1 AND expires_at > now())`,
		jti,
	).Scan(&exists); err != nil {
		return true
	}
	return exists
}

func (c *Cache) InvalidateVersionCache(ctx context.Context, userID string) {
	_ = c.rdb.Del(ctx, svPrefix+userID).Err()
}

func (c *Cache) CheckVersion(ctx context.Context, userID string, claimVersion int) error {
	key := svPrefix + userID

	cached, err := c.rdb.Get(ctx, key).Int()
	if err == nil {
		if claimVersion != cached {
			return fmt.Errorf("session version mismatch")
		}
		return nil
	}

	var v int
	if err := c.pool.QueryRow(ctx,
		`SELECT session_version FROM users WHERE id = $1`, userID,
	).Scan(&v); err != nil {
		return err
	}

	_ = c.rdb.Set(ctx, key, v, cacheTTL).Err()

	if claimVersion != v {
		return fmt.Errorf("session version mismatch")
	}
	return nil
}
