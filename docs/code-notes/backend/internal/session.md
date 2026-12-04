# backend/internal/session

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## cache.go

### `const cacheTTL, jtiPrefix, svPrefix, ...`

sidLive and sidEnded are the cached states of one session family.

### `type Cache`

Cache wraps Redis for JTI blocklist and session-version caching.
Falls back to PostgreSQL on Redis errors so a Redis outage degrades
gracefully rather than locking all users out.

### `func NewCache`

NewCache constructs a Cache backed by Redis with the given DB pool as fallback.

### `func (Cache) BlockJTI`

BlockJTI marks a JWT ID as revoked in Redis until the token expires.
The caller also writes to jti_blocklist in Postgres for restart durability.

### `func (Cache) RevokeJTI`

RevokeJTI durably blocklists a JWT ID: Postgres first (survives a Redis
restart), then Redis (fast per-request check). A Postgres failure is returned
so the caller can refuse to report the token as revoked.

### `func (Cache) CheckSession`

CheckSession runs the JTI-blocklist, session-version and session-family
checks in a single Redis round trip (pipelined) — it runs on every
authenticated request, so sequential round trips to a remote Redis would be a
fixed per-call tax. Any Redis failure other than a cache miss falls back to
the individual checks, which carry their own PostgreSQL fallbacks.

familyID is empty for access tokens minted before they carried one; those
skip the family check and simply expire.

Cache miss (redis.Nil) or Redis error — CheckVersion reads through
to the DB and repopulates the cache.

"" on a miss or a Redis error

### `func (Cache) checkFamily`

checkFamily reads whether the session family still has a live refresh token
and caches the answer for cacheTTL.

NX: this read may predate a revocation that has since been published, and
must not overwrite it.

### `func (Cache) EndFamilies`

EndFamilies tells every replica that these session families were revoked, so
their access tokens are refused from the next request. Call it after the
revoking transaction commits. The entry only has to outlive a cached "live"
answer; after it expires the database gives the same one. If the write fails,
a cached "live" answer lasts at most cacheTTL.

the revocation has committed

### `func (Cache) IsJTIBlocked`

IsJTIBlocked reports whether a JWT ID has been revoked.
Falls back to the jti_blocklist table if Redis is unavailable.

both stores failed: fail closed rather than honour a possibly revoked token

### `func (Cache) InvalidateVersionCache`

InvalidateVersionCache removes the cached session_version for a user so the
next request re-fetches from the database immediately.

### `func (Cache) CheckVersion`

CheckVersion compares claimVersion against the authoritative session_version
in the database. Uses a 30s Redis read-through cache to avoid a DB hit on
every request. Falls back to a direct DB query if Redis is unavailable.

## cache_test.go

### `func newRedis`

newRedis starts a throwaway Redis container for one test.

### `func TestCheckSessionPipelined`

Regression (2026-09-25): CheckSession pipelines the JTI-blocklist and
session-version lookups into one Redis round trip. The pipelined replies
must still be interpreted correctly: blocked JTI, version mismatch and
version match from cache, and a cache miss falling back to the DB.

nil pool: every case below is answered from Redis alone.

### `func TestCheckSessionFamily`

Revoking one session family must refuse its access tokens at once, even with
a cached "live" answer, and must leave the user's other sessions alone.

The database alone gives the same answers: after the entry expires or is
flushed, and when Redis is down.

## revoke.go

### `func RevokeFamilies`

Every refresh-token revocation goes through this file.

A single UPDATE is not enough under READ COMMITTED. A refresh revokes the
live row and inserts its replacement in one transaction; a revoking UPDATE
that waited on that row re-checks only the row itself, skips it, and never
sees the replacement, which then stays live. The next statement does see it,
so revoke repeats until a fresh statement finds nothing live. At that point no
later refresh can succeed either: each one needs a live parent.

RevokeFamilies revokes the live tokens of userID's listed session families in
the caller's transaction and returns the families it revoked. After commit,
pass them to Cache.EndFamilies so their access tokens stop working.

### `func RevokeAllTokens`

RevokeAllTokens revokes every refresh token of userID in the caller's
transaction. It does not end access tokens: the caller must also bump
users.session_version (RevokeUserSessions does both).

### `func RevokeUserSessions`

RevokeUserSessions ends every session of userID in the caller's transaction:
all refresh tokens are revoked and session_version is bumped so live access
tokens die too. Callers invalidate the version cache after commit.

### `func revoke`

revoke revokes userID's live tokens in familyIDs, or in every family when
familyIDs is nil.

The user row is locked before any token row, as sign-in does, so two
revocations of one account queue up instead of deadlocking. NO KEY UPDATE
leaves a refresh free to insert rows that reference the user.
