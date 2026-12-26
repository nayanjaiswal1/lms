# backend/internal/middleware

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## auth.go

### `const ReadOnlyViewMessage`

ReadOnlyViewMessage is the 403 body for a write attempted while a platform
owner is viewing an account.

### `const AccountHeader`

AccountHeader is sent by browser clients with the id of the account the page
was rendered for. A mismatch means the browser switched accounts in another
tab, so a stale tab must not act as the new account.

### `const AccountMismatchMessage`

AccountMismatchMessage is the 409 body for an AccountHeader mismatch.

### `const lastActiveTouchTimeout`

lastActiveTouchTimeout bounds the background last_active_at write.

### `func validateSession`

validateSession runs the cookie → JWT → JTI-block → session-version →
session-family checks
shared by RequireAuth and OptionalAuth. Returns the validated claims, or an
error describing which check failed (never written to the response here —
callers decide whether that's fatal).

### `func RequireAuth`

RequireAuth validates the access_token cookie and injects Claims into ctx.
Checks (in order): cookie present → JWT valid → JTI not blocked →
session_version matches DB value → the token's session is not revoked.
Returns 401 on any failure.

Also touches users.last_active_at — the WHERE clause skips the write
unless the stored value is stale by more than 5 minutes, so a user
clicking around the app doesn't turn every request into a write. Best
effort: a failed touch is logged but never fails the request, since
presence tracking isn't worth rejecting an otherwise-valid session over.

When the request also carries a live view_as cookie owned by the caller (a
platform owner viewing an ordinary account), the claims are swapped for the
viewed account's and every request that is not a safe method is refused with
403, except the one that ends the view.

Viewing must not make the viewed user look active.

### `func applyViewAs`

applyViewAs rewrites claims in place to the viewed account when the request
carries a live view_as cookie of this caller; a missing, foreign, ended or
expired cookie is ignored and the caller stays themselves.

### `func touchLastActive`

touchLastActive stamps users.last_active_at off the request path. Presence
tracking must not add a DB round trip to every authenticated call;
WithoutCancel keeps the write alive after the response is sent and the
timeout bounds it.

### `func OptionalAuth`

OptionalAuth validates the access_token cookie the same way RequireAuth
does, but never rejects the request — a missing, invalid, or revoked
cookie just means the request proceeds with no Claims in ctx. For routes
that serve both an owner's full view and a public read-only view from the
same URL (e.g. a roadmap that's either yours or shared is_public), so the
handler itself branches on auth.GetClaims instead of the URL carrying a
separate "public" path.

## idempotency.go

### `const idemPendingStatus, idemPendingTimeout, idemMaxKeyLen`

idemPendingStatus marks a claimed key whose request is still running.

idemPendingTimeout is how long a pending claim blocks retries before it
is treated as abandoned (process died mid-request) and can be reclaimed.

### `type responseCapture`

responseCapture wraps http.ResponseWriter to capture status + body while
still writing through to the underlying writer so the client receives the
response normally.

### `func Idempotency`

Idempotency returns middleware that runs a request carrying an
Idempotency-Key header at most once per (key, endpoint, user).

Behaviour:
  - GET, DELETE, HEAD, OPTIONS, requests without a key, and unauthenticated
    requests (no user to scope the key to) pass through unchanged.
  - The key is claimed atomically before the handler runs, so a concurrent
    duplicate (double-click) gets 409 instead of a second execution.
  - A 2xx response is stored and replayed for later duplicates with
    Idempotency-Replayed: true; any other outcome releases the claim so a
    retry re-executes.
  - Reusing a key with a different body is 422.
  - Storage errors are logged and the request runs normally: idempotency
    storage never fails a request on its own.

Rows are purged by the retention.purge cron.

The client may have gone away; the claim must still be settled.

### `func (idemRecord) claim`

claim inserts a pending row, or takes over an abandoned pending one. It
returns the row id, or "" when another request owns the key.

### `func (idemRecord) answerDuplicate`

answerDuplicate replays the stored response, or rejects a mismatched body
or a still-running original.

The original settled with a failure between our claim and this read.

### `func (idemRecord) settle`

settle stores a successful response for replay, or releases the claim so a
retry runs again.

## idempotency_db_test.go

### `func TestIdempotencyClaimReplayRelease`

TestIdempotencyClaimReplayRelease covers the middleware's contract: one
execution per key, replay of a success, 409 while the original runs, 422 on
a reused key with a different body, and a released claim after a failure.

A duplicate arriving while the original is still running gets 409.

A failed request releases its claim, so a retry executes again.

## llmquota.go

### `func LLMQuotaContext`

LLMQuotaContext attributes every LLM call made while serving the request to
the signed-in user (see ai.QuotaProvider). Handlers surface provider errors
in their own ways, so when the quota rejected a call this rewrites any
error status they chose to 429. It must run after RequireAuth.

### `func (quotaWriter) WriteHeader`

The org's monthly AI budget is spent; waiting an hour will not help.

### `func (quotaWriter) Unwrap`

Unwrap lets http.ResponseController reach the underlying writer (flush, hijack).

### `func (quotaWriter) Flush`

Flush keeps SSE handlers working: they assert w.(http.Flusher), which Unwrap alone does not satisfy.

## llmquota_test.go

### `func TestQuotaWriter_FlushReachesUnderlyingWriter`

SSE handlers (lab readiness) assert w.(http.Flusher) at runtime; the quota
wrapper must keep that working and reach the underlying writer's Flush.

### `func TestQuotaWriter_UntrippedServerErrorPassesThrough`

A 500 from a handler whose calls were not rejected by the quota must pass
through unchanged: no 429 rewrite and no Retry-After header.

## logredact.go

### `var secretPathSegments`

secretPathSegments matches routes whose last path segment is a bearer
credential: public attempt tokens and calendar invite tokens.

### `var secretQueryParams`

secretQueryParams are query parameters that carry credentials (the ICS feed
URL token, OAuth authorization code and state, lab preview token "t").

### `func RedactedURI`

RedactedURI returns requestURI with credential path segments and query
parameters masked, for access logs.

### `func RedactRequestURI`

RedactRequestURI must run before chimiddleware.Logger, which logs
r.RequestURI: downstream handlers route on r.URL and are unaffected.

## maintenance.go

### `var maintenanceExempt`

maintenanceExempt are the write paths that keep working in maintenance mode:
signing in (password, MFA step and forced enrolment, passkey, social),
refreshing, switching and signing out of sessions (staff must be able to log
in, and anyone may leave), ending a view-as, the browser error report, and
machine callers (payment and GitLab webhooks, OAuth and MCP, whose POSTs are
mostly reads) authenticated by their own credentials. Account changes under
/api/auth (register, verify, password reset or change, MFA and passkey setup)
are writes like any other and pause too.
ponytail: MCP tool calls that write are not blocked; ceiling is per-tool
write gating inside internal/mcp.

### `func Maintenance`

Maintenance makes the API read-only while the platform maintenance switch is
on: every non-safe request gets 503 with the staff-written message, except
the exempt paths above and callers who are platform staff. It runs before
the auth groups, so it resolves the session itself; a request with no valid
session is not staff and is refused like any other writer. The switch is a
primary-key lookup, read only for writes; if it cannot be read the request
goes through, since a settings outage must not take the whole API down.

## maintenance_db_test.go

### `func TestMaintenance`

TestMaintenance: with the switch on, writes get a 503 carrying the staff
message, reads and the exempt paths pass, and platform staff may still write;
with it off nothing is blocked.

Only signing in is exempt under /api/auth: account changes pause like any write.

## org.go

### `func GetOrgCtx`

GetOrgCtx retrieves the OrgCtx injected by RequireOrgMember.

### `func OrgCtxOr403`

OrgCtxOr403 returns the OrgCtx RequireOrgMember injected, or writes a 403
and reports false when the chain did not run it.

### `func RequireOrgMember`

RequireOrgMember validates that the authenticated user is an active member of
the target organization. It must be chained after RequireAuth.

Org resolution order:
 1. Chi URL param {id} — used for /orgs/{id}/... routes.
 2. X-Org-Id header.
 3. OrgID embedded in the JWT claims.

Resolve the target org ID. It also becomes the database scope, since it may differ from the token's org
([tenant-row-security.md](../../../tenant-row-security.md)).

### `func orgBlockedMessage`

orgBlockedMessage is the 403 text for an org the platform has suspended or
deleted, or "" when the org may be used. One place so the two gates agree.

### `func RequireActiveOrg`

RequireActiveOrg blocks every request from a user whose JWT org is suspended
or archived. Orgs still onboarding or pending verification pass so they can
finish setup. Chain after RequireAuth; users with no org pass through.

## orgsecurity.go

### `func orgSecurityExempt`

orgSecurityExempt are the paths a user blocked by their org's policy still
needs: to see who they are, sign out, set up MFA, manage their own sessions,
or leave for another org. Everything else in the org is refused.

### `func RequireOrgSecurity`

RequireOrgSecurity enforces the active org's security policy on every
request: the IP allowlist, required MFA once its grace period is over, and the
session's maximum lifetime and idle timeout. It runs after RequireAuth, keyed
on the org the token is scoped to, so switching org switches the policy; the
switch handler applies the target org's access rules before it moves anyone.
A platform staff member viewing an account is not bound by that org's policy.

Session limits first, and on exempt paths too: an expired session
must end, not linger because it hit /api/me.

### `func endSession`

endSession revokes one session family and tells every replica. Best effort:
the request is refused either way, and a failure here is retried by the next.

## orgsecurity_db_test.go

### `func TestRequireOrgSecurity`

TestRequireOrgSecurity: each policy is enforced against the org the token is
scoped to, so one user in a strict org and an open org is blocked in the first
and free in the second.

IP allowlist.

Org switching: the same user from the same address is free in the open org.

Required MFA: enforced after the grace period, exempt paths stay open.

Session lifetime ends the session itself.

Idle timeout.

A view-as session is not bound by the viewed org's allowlist.

## ratelimit.go

### `func RateLimit`

RateLimit returns a middleware that enforces a sliding-window request limit
per client IP per URL path.

The window itself lives in internal/ratelimit so auth handlers can apply a
second, account-scoped limit on the same request without an import cycle.
The IP limit alone is not sufficient for credential-stuffing defence: every
browser-facing auth call reaches this service from the Next.js server, so a
great many users share one source address (see RealIP and
auth.Handler.limitByAccount).

A Retry-After header is always included on 429 responses.

### `type PathLimit`

PathLimit is one per-IP limit applied to every request whose path starts
with Prefix. Requests sharing a Bucket share one budget per client IP, so a
scanner cannot dodge the limit by varying the path (attempt tokens, short
codes).

### `func RateLimitPaths`

RateLimitPaths enforces the first PathLimit whose Prefix matches the
request, per client IP. Requests matching no rule pass through untouched.
Used for the unauthenticated surface (public tests, OAuth, MCP, certificate
lookup), which sits outside every authenticated group.

### `func RateLimitUser`

RateLimitUser enforces a per-user request budget on an authenticated group.
It must run after RequireAuth.

## role.go

### `const RoleOwner, RoleAdmin, RoleInstructor, ...`

Org-level roles, mirrored from the org_members.role CHECK constraint.
Centralised here so route guards never compare bare strings.

### `var OrgRoleRank`

OrgRoleRank orders org_members.role labels for "may the actor manage or
grant this role" checks. The single copy shared by orgs and authz.

### `const PlatformRoleSuperAdmin, PlatformRoleAdmin, PlatformRoleUser`

Platform-level roles, mirrored from the users.platform_role CHECK constraint.

PlatformRoleSuperAdmin is the platform owner (the UI label); PlatformRoleAdmin
is limited platform staff who can review orgs and approve org change requests
but never gets tenant content access (they hold no org membership).

### `var PlatformStaff`

PlatformStaff is the role set allowed on staff-level platform routes.

### `func LiveOrgRole`

LiveOrgRole looks up userID's current org_members.role label in orgID
directly from the database, never from the JWT's org_role claim (minted at
sign-in, it outlives a demotion). Authorization is permission-code based
(authz.RequirePermission); this label is only for membership checks,
ownership and the OrgRoleRank grant-ceiling rules.
Reports false when the user is not an active member of orgID.

### `func IsPlatformSuperAdmin`

IsPlatformSuperAdmin reports whether userID currently holds the super_admin
platform role, looked up live (the role is not in the JWT).

### `func IsPlatformStaff`

IsPlatformStaff reports whether userID is a platform_admin or the platform
owner, looked up live.

### `func RequirePlatformStaff`

RequirePlatformStaff allows platform admins and the platform owner; use
RequirePlatformRole(pool, PlatformRoleSuperAdmin) for owner-only routes.

### `func RequirePlatformRole`

RequirePlatformRole returns middleware that allows the request only if the
authenticated user's platform_role (stored in the users table) is one of the
permitted roles. It must be chained after RequireAuth. Because platform_role
is not embedded in the JWT, this middleware performs a single DB lookup. Allowed requests see every org's rows.

## trustedip.go

### `func TrustedClientIPHeader`

TrustedClientIPHeader runs before kit's RealIP. When TRUSTED_CLIENT_IP_HEADER
is set and the direct peer is a trusted proxy, a single IP literal in that
header becomes RemoteAddr; RealIP then sees a public address and leaves it.
An untrusted peer's header, a list or garbage is ignored, so a client that
reaches the backend without passing the edge cannot pick its address. Unset
header name = no-op. ponytail: generic (rule 13) and belongs in the shared
kit's RealIP; move it there with the next kit release.

## view_as_db_test.go

### `func TestRequireAuthViewAs`

TestRequireAuthViewAs: while a live view_as session is on the request the
handler sees the viewed account, every write is refused except ending the
view, and an ended or foreign cookie changes nothing.

Someone else's cookie value: the caller stays themselves and may write.

Once ended, the cookie is inert.

An expired session is inert too.
