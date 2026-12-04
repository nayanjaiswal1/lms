# backend/internal/orgpolicy

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## policy.go

### `package`

Package orgpolicy holds an org's security policies — required MFA, session
lifetime and idle timeout, sign-in IP allowlist — and the pure rules that
decide whether a request, a session or an account satisfies them. The
middleware, the sign-in MFA gate and the org-switch handler all ask it, so the
rules live in one place.

### `const MaxAllowlistEntries, MinSessionMax, MaxSessionMax, ...`

Limits mirrored from the org_auth_config CHECK constraints.

### `const CodeIPBlocked, CodeMFARequired, CodeSessionExpired`

Violation codes. They are the `code` of the 403/401 body, so the frontend can
route the user to the right place.

### `type Policy`

Policy is one org's security policy. The zero value enforces nothing.

### `func (Policy) None`

None reports whether the policy enforces nothing, so callers can skip work.

### `func (Policy) IPAllowed`

IPAllowed reports whether ip may use the org. An empty allowlist allows all;
an unparseable address is denied when a list is set.

### `func (Policy) MFADeadline`

MFADeadline is the moment members without MFA are locked out; ok is false
when MFA is not required.

### `func (Policy) MFAEnforced`

MFAEnforced reports whether a member without MFA must enrol now: the
requirement is on and its grace period is over.

### `func (Policy) SessionExpired`

SessionExpired reports whether a session started at `started`, last active at
`lastSeen` (zero = unknown), has outlived the policy.

### `var ErrInvalid`

ErrInvalid wraps every validation failure of an update.

### `func (Policy) Validate`

Validate checks and normalises a policy an admin submitted: allowlist entries
become canonical masked CIDRs (a bare address is a single-host range), and the
idle timeout may not exceed the maximum lifetime.

### `func NormalizeCIDRs`

NormalizeCIDRs canonicalises and de-duplicates an allowlist, always returning
a non-nil slice.

## store.go

### `const policyPrefix, startPrefix, seenPrefix, ...`

policyTTL bounds how stale another replica's cached policy can be if the
invalidation on save is lost.

seenGranularity is how often a session's last-activity stamp is rewritten.

seenTTL outlives the longest idle timeout, after which the stamp is moot.

### `type Store`

Store loads, caches and saves org policies, and tracks session activity.

### `type DB`

DB is the query surface shared by the pool and a transaction.

### `func LoadFrom`

LoadFrom reads the policy straight from the database; an org with no
org_auth_config row has no policy.

### `func (Store) Get`

Get returns the org's policy through a short Redis cache — it is read on
every authenticated request. A cache failure falls back to the database.

### `func (Store) Invalidate`

Invalidate drops the cached policy; call it after a save commits.

### `func Save`

Save writes the policy in the caller's transaction. mfa_required_since is
stamped when the requirement is newly switched on and cleared when it is
switched off, so changing only the grace period does not restart the clock.

### `func (Store) SessionTimes`

SessionTimes returns when the session family began and when it was last seen
(zero if not tracked yet), and stamps it as seen now. The start is immutable,
so it is cached; the stamp is rewritten at most every seenGranularity.

no rows: nothing to measure a lifetime from

A Redis failure leaves lastSeen zero: the idle check is skipped rather
than signing everyone out of an org during a cache outage.

### `func HasMFA`

HasMFA reports whether the user has MFA enabled.

### `var messages`

Messages for each violation code.

### `func Message`

Message is the user-facing text for a violation code.

### `func (Store) CheckAccess`

CheckAccess applies the IP allowlist and the MFA requirement of orgID to a
user arriving from ip. It returns "" when access is allowed, else a violation
code. Session lifetime is separate (CheckSession): it needs a live session.

### `func CheckAccess`

CheckAccess is the pure-policy form used when the policy is already loaded.
