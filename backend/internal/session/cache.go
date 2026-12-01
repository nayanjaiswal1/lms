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

	// sidLive and sidEnded are the cached states of one session family.
	sidLive  = "1"
	sidEnded = "0"
)

var errSessionEnded = errors.New("session revoked (ended session)")

// Cache wraps Redis for JTI blocklist and session-version caching.
// Falls back to PostgreSQL on Redis errors so a Redis outage degrades
// gracefully rather than locking all users out.
type Cache struct {
	rdb  *redis.Client
	pool *pgxpool.Pool
}

// NewCache constructs a Cache backed by Redis with the given DB pool as fallback.
func NewCache(rdb *redis.Client, pool *pgxpool.Pool) *Cache {
	return &Cache{rdb: rdb, pool: pool}
}

// BlockJTI marks a JWT ID as revoked in Redis until the token expires.
// The caller also writes to jti_blocklist in Postgres for restart durability.
func (c *Cache) BlockJTI(ctx context.Context, jti string, tokenExpiry time.Time) {
	ttl := time.Until(tokenExpiry)
	if ttl <= 0 {
		return
	}
	_ = c.rdb.Set(ctx, jtiPrefix+jti, "1", ttl).Err()
}

// RevokeJTI durably blocklists a JWT ID: Postgres first (survives a Redis
// restart), then Redis (fast per-request check). A Postgres failure is returned
// so the caller can refuse to report the token as revoked.
func (c *Cache) RevokeJTI(ctx context.Context, jti, userID string, tokenExpiry time.Time, reason string) error {
	if _, err := c.pool.Exec(ctx,
		`INSERT INTO jti_blocklist (jti, user_id, expires_at, reason)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT DO NOTHING`,
		jti, userID, tokenExpiry, reason,
	); err != nil {
		return fmt.Errorf("insert jti_blocklist: %w", err)
	}
	c.BlockJTI(ctx, jti, tokenExpiry)
	return nil
}

// CheckSession runs the JTI-blocklist, session-version and session-family
// checks in a single Redis round trip (pipelined) — it runs on every
// authenticated request, so sequential round trips to a remote Redis would be a
// fixed per-call tax. Any Redis failure other than a cache miss falls back to
// the individual checks, which carry their own PostgreSQL fallbacks.
//
// familyID is empty for access tokens minted before they carried one; those
// skip the family check and simply expire.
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
		// Cache miss (redis.Nil) or Redis error — CheckVersion reads through
		// to the DB and repopulates the cache.
		if err := c.CheckVersion(ctx, userID, claimVersion); err != nil {
			return err
		}
	} else if claimVersion != cached {
		return fmt.Errorf("session version mismatch")
	}

	if family == nil {
		return nil
	}
	switch family.Val() { // "" on a miss or a Redis error
	case sidLive:
		return nil
	case sidEnded:
		return errSessionEnded
	}
	return c.checkFamily(ctx, userID, familyID)
}

// checkFamily reads whether the session family still has a live refresh token
// and caches the answer for cacheTTL.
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
	// NX: this read may predate a revocation that has since been published, and
	// must not overwrite it.
	_ = c.rdb.SetNX(ctx, sidPrefix+familyID, state, cacheTTL).Err()
	if !live {
		return errSessionEnded
	}
	return nil
}

// EndFamilies tells every replica that these session families were revoked, so
// their access tokens are refused from the next request. Call it after the
// revoking transaction commits. The entry only has to outlive a cached "live"
// answer; after it expires the database gives the same one. If the write fails,
// a cached "live" answer lasts at most cacheTTL.
func (c *Cache) EndFamilies(ctx context.Context, familyIDs ...string) {
	if len(familyIDs) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx) // the revocation has committed
	pipe := c.rdb.Pipeline()
	for _, id := range familyIDs {
		pipe.Set(ctx, sidPrefix+id, sidEnded, cacheTTL)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		slog.ErrorContext(ctx, "session: publish ended sessions", "error", err, "count", len(familyIDs))
	}
}

// IsJTIBlocked reports whether a JWT ID has been revoked.
// Falls back to the jti_blocklist table if Redis is unavailable.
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
		return true // both stores failed: fail closed rather than honour a possibly revoked token
	}
	return exists
}

// InvalidateVersionCache removes the cached session_version for a user so the
// next request re-fetches from the database immediately.
func (c *Cache) InvalidateVersionCache(ctx context.Context, userID string) {
	_ = c.rdb.Del(ctx, svPrefix+userID).Err()
}

// CheckVersion compares claimVersion against the authoritative session_version
// in the database. Uses a 30s Redis read-through cache to avoid a DB hit on
// every request. Falls back to a direct DB query if Redis is unavailable.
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
