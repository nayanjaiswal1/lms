# backend/internal/auth

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## accounts.go

### `const deviceCookie, MaxDeviceAccounts, deviceCookieTTL, ...`

Multi-account (account switcher). A browser holds one active session in the
usual access/refresh/CSRF cookies plus an opaque device_id cookie. The
device_accounts table links that device to every account signed in on it, by
refresh-token family, so switching mints a fresh token inside the target's
existing family; no credential is ever stored or sent back to the browser.

MaxDeviceAccounts is how many accounts one browser can keep in its chooser.

deviceCookieTTL matches the longest lifetime browsers honour for a cookie.

authMethodSwitch labels access tokens minted by an account switch. "switch"
is already taken by org switching.

### `const liveFamilySQL`

liveFamilySQL is true for a device_accounts row (alias da) whose refresh
family still has an unrevoked, unexpired token.

### `type deviceAccount`

deviceAccount is one entry in the account chooser.

### `func requestDeviceHash`

requestDeviceHash returns the hash of the request's device_id cookie, or "".

### `func (Handler) ensureDevice`

ensureDevice returns the request's device hash, issuing a new device_id
cookie when the browser has none.

### `func (Handler) linkDevice`

linkDevice records that userID is signed in on the device in family, and
reports whether the link is new. Beyond MaxDeviceAccounts the least recently
used links are dropped from the chooser; their sessions stay valid.

### `func (Handler) linkAccountToDevice`

linkAccountToDevice is called by every sign-in. It links the new session to
the browser and also adopts the session the request arrived with, so
sessions that predate this feature join the chooser the first time a second
account is added. It never fails the sign-in: the worst outcome is an account
missing from the chooser.

### `func (Handler) listDeviceAccounts`

listDeviceAccounts returns the accounts on the device whose session is still
live and whose user is active, most recently used first. currentID marks the
active one.

### `func (Handler) HandleAccountsList`

HandleAccountsList lists the accounts signed in on this browser. The caller's
own account is always included, even when it predates the feature and has no
link yet.

### `func (Handler) HandleDeviceAccounts`

HandleDeviceAccounts is the signed-out chooser on /login: the accounts still
signed in on this browser. It needs only the device cookie, which identifies
a browser and grants no access; switching still requires a signed-in session
or a fresh sign-in.

### `func (Handler) rotateIntoFamily`

rotateIntoFamily replaces the family's live token with refreshHash and
reports whether it did. The replacement is inserted only from a row this
statement itself retired, as in HandleRefresh: reading the live row and
inserting separately would revive a family revoked in between. When the
statement waited on another rotation it matches nothing, so it runs once more
to see that rotation's successor; a revoked family matches nothing again.

### `func (Handler) HandleAccountSwitch`

HandleAccountSwitch makes another account on this browser the active one.
It mints a new refresh token inside the target's existing family and revokes
that family's previous token (marked rotated, so a stale replay is rejected
instead of revoking the family). The previously active account's family is
left untouched so switching back works.

### `func (Handler) HandleAccountRemove`

HandleAccountRemove signs one account out of this browser: its session is
revoked and its link dropped. Removing the active account behaves like
logout.

### `func (Handler) HandleAccountsSignOutAll`

HandleAccountsSignOutAll signs every account out of this browser and forgets
the device: the shared-computer escape hatch.

Sorted: each revoke locks its user row, and a fixed order cannot deadlock
against another sign-out of the same accounts.

## accounts_db_test.go

### `func offlineCache`

offlineCache is a session cache whose Redis is unreachable, so every check
takes its PostgreSQL fallback.

### `func assertAccessCookieSession`

assertAccessCookieSession checks that the minted access token names its
session, without which revoking the session would not end the token.

### `func TestLinkDeviceKeepsOneLinkPerUserAndCapsTheList`

last_used_at must differ so the eviction order is deterministic.

## context.go

### `func GetClaims`

GetClaims retrieves the validated Claims from the request context.
Returns false if RequireAuth middleware was not applied or the token was invalid.

### `func RequireClaims`

RequireClaims retrieves validated Claims from the request context, writing a 401
response and returning false if authentication is missing.

### `func SetClaims`

SetClaims stores validated Claims in a context. Called by RequireAuth middleware.

## email.go

### `func SendVerification`

SendVerification sends the email-verification message: a 6-digit code to
type on any device, and a link for one-tap verification. code may be empty
for a job queued before codes existed; the email is then link-only.
In local dev, logs to stdout instead of using SMTP unless `to` is in
config.Config.DevEmailAllowlist (see Config.ShouldSendRealEmail).

Neither the token nor the code is ever logged: logs are routinely
copied into tickets and chat, and both are credentials.

### `func SendPasswordReset`

SendPasswordReset sends the password-reset link to the given address.
In local dev, logs to stdout instead of using SMTP unless `to` is in
config.Config.DevEmailAllowlist (see Config.ShouldSendRealEmail).

The token value is never logged: logs are routinely copied into
tickets and chat, and a reset token is a credential.

### `func SendCalendarInvite`

SendCalendarInvite emails the one-time accept link for a calendar event
invite to the invited address. The token only ever travels by email, so
the inviter cannot redeem it. In local dev it logs instead of using SMTP
unless `to` is allow-listed (see Config.ShouldSendRealEmail).

### `func DuplicateRegistrationMessage`

DuplicateRegistrationMessage is the email sent to an existing account holder
when someone attempts to register with their address. It is sent instead of
revealing the account's existence in the registration API response
(anti-enumeration). Delivered by the email.send queue
(handlers.EmailHandler, type duplicate_registration).

### `func PasskeyCloneAlertMessage`

PasskeyCloneAlertMessage notifies the user that a passkey sign-in produced a
signature-counter regression — a signal (not proof) that the credential's
private key may exist in more than one place. The login is allowed to
proceed (see webauthn.go); this is advisory, mirroring the existing
impossible-travel posture. Delivered by the email.send queue
(type passkey_clone_alert).

### `func SessionEvictedMessage`

SessionEvictedMessage tells the account owner that a new sign-in went over
the session limit and signed out their least recently used session.
Delivered by the email.send queue (type session_evicted).

### `func SendSecurityNotice`

SendSecurityNotice tells the account owner that a credential changed, so a
takeover is noticed. In development it logs instead of using SMTP.

### `func sendSMTP`

─── internal ─────────────────────────────────────────────────────────────────

sendSMTP delivers the email via cfg.BrevoAPIKey's HTTPS API when set
(needed on hosts that block outbound SMTP ports, e.g. Render's free tier —
see mailer.BrevoAPISender), otherwise falls back to mailer.SendRaw over
SMTP. Either path bounds the delivery attempt to a fixed deadline and
classifies a permanent rejection as such (see mailer.IsPermanent) — this
package's callers don't carry a context of their own, so a fixed timeout is
applied here rather than leaving the call unbounded like the old direct
net/smtp.SendMail did.

## handler.go

### `const emailSendHandler, emailPriorityHigh, emailTypeDuplicateRegistration, ...`

emailSendHandler mirrors handlers.HandlerEmailSend (internal/jobs/handlers),
and emailPriorityHigh mirrors jobs.PriorityHigh — both duplicated as
literals rather than importing those packages. jobs/handlers imports this
auth package already (to call SendVerification/SendPasswordReset from its
own "auth_verify"/"password_reset" job cases); internal/jobs itself is
imported by internal/middleware, which auth's own HTTP layer depends on —
so either import back from here would cycle. MUST stay in sync with
handlers.HandlerEmailSend ("email.send") and jobs.PriorityHigh (2).

EmailHandler types for the account-security notices (mirror
handlers.emailTypeDuplicateRegistration / emailTypePasskeyCloneAlert /
emailTypeSessionEvicted).

### `const MaxEmailLen, minPasswordLen, MaxPasswordLen, ...`

Credential size limits, checked before any DB or bcrypt work. The frontend
mirrors them in lib/validation/auth.ts.

RFC 5321 path limit

bcrypt ignores everything past 72 bytes

### `func IsValidEmail`

IsValidEmail is the address format every sign-up path accepts.

### `func validPasswordLen`

validPasswordLen reports whether a new password is within the allowed size.

### `const dummyBcryptHash`

dummyBcryptHash is a syntactically valid cost-12 bcrypt hash used to equalize
response timing when no real password hash is available (unknown email, or an
account without a password). It must parse so that CompareHashAndPassword runs
the full cost-12 key derivation; the checksum does not correspond to any
password. The cost MUST match the cost used by GenerateFromPassword elsewhere.

### `func NewHandler`

NewHandler constructs a Handler with the given config, DB pool, session cache,
and Redis client (used for passkey in-flight challenge storage and for the
account-scoped rate limiter).

FrontendURL is validated at config load, so RPID/RPOrigin are always
well-formed here — this only trips on a config bug, and the passkey
endpoints degrade to a clear 503 rather than panicking the server.

### `func (Handler) enqueueAuthEmail`

enqueueAuthEmail queues an "auth_verify" or "password_reset" email as an
email.send background job instead of sending it inline on the request
path. Register/resend-verification/forgot-password used to call
SendVerification/SendPasswordReset synchronously: an SMTP outage or a slow
relay blocked the HTTP response on the send, and a failed send was only
ever logged once with no retry and no record for support to find later.
Routing through the job queue picks up its existing retry/backoff and
dead-letter handling (see jobs.Fail, and the dead-letter hook registered
for HandlerEmailSend in cmd/server/main.go) for free.

idempKey is derived from the token hash so a client retry (or a double
submit) never queues the same email twice.

### `func enqueueEmailJob`

enqueueEmailJob queues one email.send job; q is the pool or the caller's open
transaction. templateData carries the credentials the email delivers.

### `func (Handler) limitByAccount`

limitByAccount applies a rate limit keyed on the account being acted upon,
independent of the per-IP limit the RateLimit middleware already applied.

The IP limit cannot carry this load on its own: every browser-facing auth
call reaches this service from the Next.js server rather than from the user's
browser, so one address fronts the entire user base. Keyed on IP alone, ten
bad passwords from one person would lock every user out of login, while an
attacker working through a password list against a single account would never
be singled out. Keying on the account fixes both directions.

action namespaces the key so login attempts and password-reset requests do
not consume each other's budget. Returns true when the caller should stop.

Hashed so the key does not put a plaintext email address into Redis.

### `const maxLoginBackoff, emailFailWindow, emailDelayFactor, ...`

Failed-login throttling (M-04). Locks are keyed by (email, client IP), so a
remote attacker who fails against a victim's address only locks their own
address out, never the victim. Only failures count; a success never spends
budget. A separate per-email counter across all IPs can only add delay, so a
distributed attack is slowed without ever denying the real owner.

emailFailWindow is how long failures across all IPs are remembered.

emailDelayFactor scales AuthRateLimitMax into the per-email failure count
beyond which responses start to be delayed.

### `func remoteHost`

remoteHost is the client address RealIP middleware resolved, without port.

### `func loginFailKey`

loginFailKey is the Redis counter of failed logins for one (email, IP).

### `func (Handler) loginBackoff`

loginBackoff returns how long login for (email, ip) is locked, or zero.

Redis is down: the limiter keeps a per-replica in-process window, so
throttling degrades instead of switching off.

### `func (Handler) recordLoginFailure`

recordLoginFailure counts a failed login against the (email, IP) lock, whose
window doubles per failure past the limit, and against the per-email delay
counter.

### `func loginDelayFor`

loginDelayFor is the response delay once failures across all IPs for one
email pass the delay threshold.

### `func (Handler) delayForEmail`

delayForEmail sleeps (honouring cancellation) when the email is under a
distributed guessing attack.

### `func loginLockWindow`

loginLockWindow is the counter lifetime after the failures-th failure: the
base window until max is reached, then doubling per extra failure, capped.

### `const StatusActive, StatusSuspended, StatusDeactivated`

Account statuses, mirrored from the users.status CHECK constraint.

### `const registrationLegalVersion`

registrationLegalVersion is the Terms/Privacy version stamped on the
acceptance rows written at registration. Must match
legal.CurrentVersion(legal.DocTerms) / (legal.DocPrivacy) — kept as a
literal here rather than imported to avoid an auth<->legal import cycle.

### `func accountLockedMessage`

accountLockedMessage returns the message to show for a non-active account, or
"" when the account may sign in.

Deliberately vague about which of the two locked states applies. The
distinction matters to operators, not to whoever is at the keyboard, and
spelling it out would tell an attacker probing an address whether the account
was banned or closed by its owner.

### `type registerRequest`

─── request / response types ─────────────────────────────────────────────────

### `type verifyEmailRequest`

verifyEmailRequest carries either the emailed link token, or the address plus
the 6-digit code from the same email.

### `type userResponse`

Timezone is null until the student (or their device, via the app shell) sets it.

### `type orgResponse`

Status lets the client show "suspended" instead of failing on the 403.

### `func (Handler) HandleRegister`

─── HandleRegister ───────────────────────────────────────────────────────────

Before the duplicate check, so a closed deployment answers the same for
registered and unregistered emails (no enumeration oracle).

Runs after the length/format checks so an obviously-invalid request never
reaches the breach lookup, and after the rate limit so the endpoint cannot
be used to drive traffic at a third party.

Equalize timing with the new-email path, which pays for a cost-12 bcrypt.

Anti-enumeration: never reveal that the email is already registered.
Respond exactly as a fresh registration would and notify the existing
account holder out-of-band. This is unconditional — the previous
version returned a plain 409 outside production, which turned a
mis-set ENV into an account-enumeration oracle.
Hour-bucketed key: repeated attempts within the hour send one notice
(no mail-bombing the account holder), later attempts notify again.

Brand-new user ID, so no permission cache entry can exist to invalidate.

Records consent to both documents at once, since the registration form
has a single "I agree to the Terms and Privacy Policy" checkbox.
Version literals must match legal.CurrentVersion(legal.DocTerms) /
(legal.DocPrivacy) — duplicated here rather than imported to avoid an
auth<->legal import cycle (legal's handler imports auth for RequireClaims).

The queued email.send job (handled by EmailHandler's "auth_verify" case)
itself decides between SMTP and a stdout log based on the environment.
The token is never returned in the response body: it used to be echoed
as "dev_token" outside production, which meant a mis-set ENV handed
anyone a verification token for an address they do not own — i.e.
account takeover by registering as someone else. Queued in the register
transaction, so an account never exists without its verification email.

### `func (Handler) HandleLogin`

─── HandleLogin ──────────────────────────────────────────────────────────────

No stored credential can exceed these, so reject before backoff, DB and
bcrypt spend anything on it.

A database fault is not a wrong password: do not count it against the account.

Checked only after the password matched: an unauthenticated caller must
not be able to probe which addresses are locked.

### `func withinReuseGrace`

─── HandleRefresh ────────────────────────────────────────────────────────────

withinReuseGrace reports whether a token rotated at rotatedAt was rotated
recently enough that a second presentation is a multi-tab race, not theft.
A never-rotated token (nil) is never in grace.

### `const sessionEndedMessage, sessionReuseMessage`

The 401 bodies for a consumed refresh token.

### `type replayAction`

replayAction is what HandleRefresh does with an already-consumed token.

### `const replayRevokeFamily, replayReissueSuccessor, replayReject, ...`

replayRevokeFamily: rotated, and outside the grace window — treat as theft.

replayReissueSuccessor: inside the window and the successor this token
rotated into is still live — answer exactly as the winning request did.

replayReject: inside the window but the successor is gone (logged out,
family revoked, or already rotated on). Refuse without revoking, so a
chain that legitimately moved on is left intact.

replaySessionEnded: revoked without ever being rotated, so the session
was ended on purpose and the token was never used twice.

### `func classifyReplay`

classifyReplay decides how to answer a refresh token that was already
rotated or revoked. successorLive reports whether the token derived from it
by successorRefreshToken still exists unrevoked and unexpired.

### `type refreshUser`

refreshUser is the identity HandleRefresh mints the new access token for.

### `func (Handler) HandleRefresh`

Claim the token and rotate it in a single statement. Splitting this into a
SELECT that checks rotated_at/revoked_at followed by a later UPDATE let two
concurrent refreshes both pass the check and both rotate; the loser then
issued a token descending from an already-rotated parent, whose next use
tripped the theft detection below and revoked the entire family — signing
the user out of everything. That race is not theoretical: the Next.js edge
middleware fires this endpoint on any protected navigation with an expired
access token, and parallel navigations and prefetches overlap by design.

Because the UPDATE carries the predicates, only one caller can ever match.
It runs in the same transaction as the replacement INSERT so that a failure
to issue the new token rolls the rotation back, rather than burning the
user's only refresh token; a concurrent caller blocks on the row lock and
then matches zero rows, which is exactly the intended outcome.

Rotate the old token, insert its replacement, and load the user + org
role in a single round trip instead of six (BEGIN, UPDATE, INSERT,
COMMIT, user SELECT, org-role SELECT). This endpoint fires on every
protected navigation once the access token expires, so each extra
round trip to the DB is latency every such navigation pays. Chaining
the writes through CTEs keeps the same all-or-nothing guarantee an
explicit transaction gave — a single statement is always atomic in
Postgres — without paying for separate BEGIN/COMMIT round trips.
`inserted` only fires when `rotated` actually produced a row (its
SELECT source is `rotated`), so the original race safety holds: a
concurrent refresh against the same token hits the same UPDATE
predicate, the row lock serializes the two attempts, and the loser's
UPDATE matches zero rows — same outcome as before, just without a
manual transaction to express it.

No row claimed. Either the token never existed or simply aged out —
both unremarkable — or it was already consumed, which is either the
theft signal or a benign race: the Next.js proxy fires this endpoint
on any protected navigation with an expired access token, so parallel
navigations/prefetches legitimately submit the same stale cookie
moments after a sibling request rotated it, and a client can lose the
winning response entirely (aborted navigation). rotated_at/revoked_at
are set together at rotation time (see the UPDATE above), so a
rotated_at within the grace window identifies that race rather than
reuse of a stolen or independently-revoked token.

No clearCookies: the browser may already hold the live successor,
and expiring it here would sign the user out for nothing.

Signed out, evicted by the session limit or revoked: revoking
already covered the whole family, so there is nothing to protect.

A token that has already been rotated must never be accepted
again. Revoke the whole family so neither the legitimate user
nor the attacker keeps a live session.

Fall through to the normal response below with the same derived
successor the winning request issued, so every racing response
sets an identical refresh_token and the browser converges on it
whichever arrives last (or if the winner's never arrived at all).

A locked account must not be able to extend its session. The status
writer also bumps session_version, so live access tokens are already
dead; this closes the refresh path behind them.

### `func (Handler) HandleLogout`

─── HandleLogout ─────────────────────────────────────────────────────────────

Cookies stay so the client can retry; clearing them would orphan a live refresh token.

### `func (Handler) HandleLogoutAll`

─── HandleLogoutAll ─────────────────────────────────────────────────────────

### `func revokeAllSessions`

revokeAllSessions revokes the user's refresh tokens and bumps session_version
in one transaction, so a partial failure cannot leave refresh tokens revoked
while access tokens stay valid.

### `func (Handler) HandleVerifyEmail`

─── HandleVerifyEmail ────────────────────────────────────────────────────────

### `func (Handler) verifyEmailByToken`

A reused link (refresh, double click) for an already-verified account is
success, not an error. The token hash is secret, so this leaks nothing.

### `func (Handler) completeEmailVerification`

completeEmailVerification consumes the verification row and flips
email_verified in one transaction. It is the only place that does so, for
both the link and the code.

The consume is the guarded `consumeAuthToken` UPDATE (`consumed_at IS NULL
AND expires_at > now() RETURNING user_id`), not a SELECT followed by an
UPDATE by id, so two concurrent requests with the same link or code cannot
both pass. The loser gets `pgx.ErrNoRows` and is answered like any other
spent token.

### `func consumeAuthToken`

consumeAuthToken is the one way a single-use `auth_tokens` row
(`password_reset`, `email_verify`, `oauth_exchange`) is redeemed: one
conditional UPDATE ... RETURNING, so Postgres' row lock makes the check and
the consume a single step (no TOCTOU window). Zero rows returns a wrapped
`pgx.ErrNoRows`; callers map it to their generic "invalid or expired"
message and never say whether the token was used or expired.

### `func (Handler) HandleResendVerification`

─── HandleResendVerification ─────────────────────────────────────────────────

Account-scoped so this endpoint cannot be used to mail-bomb one address,
nor to keep re-issuing verification links for an account someone else
registered under a victim's address.

One transaction: superseding the old code, inserting the new one and
queueing its email land together, so a failure never leaves the account
with no live code.

### `func (Handler) HandleForgotPassword`

─── HandleForgotPassword ─────────────────────────────────────────────────────

Account-scoped so one address cannot be mail-bombed with reset links.

Burn a fixed bcrypt's worth of time on every path so the response time does
not distinguish a known address from an unknown one.

Supersede any reset token still outstanding for this account. Without
this, every unused link ever requested stays live until it ages out, so a
link that leaked from an inbox or a proxy log keeps working even after the
user has requested a fresh one.

### `func (Handler) notifySecurityChange`

notifySecurityChange emails the account owner about a credential change in
the background; delivery failure is logged, never surfaced to the request.

### `func (Handler) HandleResetPassword`

─── HandleResetPassword ─────────────────────────────────────────────────────

A reset must not reactivate or extend a suspended/deactivated account.

The same policy registration applies — a reset must not be a way around it.

email_verified is set here too. Following a reset link proves control of
the mailbox just as the signup verification link does, so leaving the flag
alone stranded anyone who reset before verifying: they held a valid
password and still got "Please verify your email" at login, with the
verification mail sitting in the same inbox they had just proven they own.

The token is looked up first only to read the account for the lock and
password-policy checks and to run bcrypt outside the transaction; it is
redeemed inside the transaction with `consumeAuthToken`, before the
password is written (ticket #433). Two concurrent requests with one token
used to both pass the initial SELECT and both reset the password; now
only the first UPDATE gets the row and the others return "Invalid or
expired reset token." A lock or policy rejection returns before the
transaction, so the token stays usable for a corrected retry.

Consume every outstanding reset token for the account, not just the one
presented, so a second link mailed earlier cannot be redeemed afterwards.
The same transaction bumps session_version and revokes refresh tokens and
MCP connections, so every other session dies with the old password.

### `func (Handler) HandleMe`

─── HandleMe ────────────────────────────────────────────────────────────────

Drives the app-wide "viewing as" banner.

### `func (Handler) HandleCSRFToken`

─── HandleCSRFToken ─────────────────────────────────────────────────────────

HandleCSRFToken issues a fresh CSRF token for unauthenticated page loads.

Reuse the existing cookie only if it carries a valid signature — never echo
back an unsigned or attacker-injected value, which would defeat the guard.

### `func (Handler) queryUserOrgs`

─── shared helpers ───────────────────────────────────────────────────────────

### `type sessionSubject`

─── session minting ──────────────────────────────────────────────────────────

sessionSubject is the verified user every sign-in path has loaded and
cleared (password match / authenticator response / provider vouching, plus
the account-lock check) before it mints a session.

### `type sessionBody`

sessionBody is the JSON body every sign-in endpoint returns.

### `func (Handler) mintSession`

mintSession is the tail shared by password, passkey and social sign-in:
cap the number of live session families, resolve the default-org role, mint
the access/refresh/CSRF triple, persist the refresh row, set the three
cookies and assemble the sign-in response.

It exists because the same ~80 lines were copied into each sign-in path, so
a fix to any one of them (a new claim, a cookie attribute, the session cap)
had to be repeated everywhere and drifted where it was not.

op labels the caller in the error log ("login", "webauthn login finish", ...)
and failMsg is the message written with a 500. onboardingOverride supplies a
value the caller already knows (social carries it across the one-time
exchange token); nil makes the helper read it from the database.

Returns ok=false with the response already written on failure.

The canonical form, as family_id::text returns it: it becomes the access
token's sid.

### `func (Handler) activeOrg`

activeOrg resolves the org a fresh access token is scoped to: the org the
user last switched to, else the default org, when the membership is still
active.

### `func (Handler) setSessionCookies`

setSessionCookies mints the access token for the user's active org and sets
the access/refresh/CSRF triple. Sign-in and account switching share it so the
cookie set cannot drift between them.

### `func SetAccessCookie`

─── cookie helpers ───────────────────────────────────────────────────────────

Cookie lifetimes derive from the configured token TTLs rather than being
written out as literals, so the cookie and the JWT cannot drift apart.

Exported because org-switch (internal/orgs) re-issues the access cookie too;
every caller must go through here so the cookie and the token cannot pick up
different lifetimes again.

### `func setCSRFCookie`

setCSRFCookie sets a readable (non-HttpOnly) cookie so the browser can read
the value and echo it back via the X-CSRF-Token header on each mutation.

It is scoped to the refresh TTL, not the access TTL: /api/auth/refresh now
requires a CSRF token, and that call happens precisely when the access token
has expired. A CSRF cookie that died alongside the access token would make
every silent refresh fail and force a fresh login every ACCESS_TOKEN_TTL.
The value is a signed random nonce, not a credential — its lifetime carries
no secrecy requirement of its own.

### `func clearCookies`

clearCookies expires all three auth cookies. Secure must match the attribute
they were set with: browsers key a cookie on (name, domain, path) and ignore
Secure when matching, so deletion worked either way, but an intermediary that
does inspect the attribute should see a consistent pair.

### `func truncate`

─── string helpers ───────────────────────────────────────────────────────────

## jwt.go

### `type Claims`

SessionID is the refresh-token family the token was minted for, so
revoking that session ends the token too. Empty on tokens minted before
it existed.

ViewAs is set in memory by RequireAuth while a platform
staff member is viewing the account read-only; UserID/OrgID then describe
the viewed account. Never minted into a token.

### `type ViewAs`

ViewAs describes an active read-only "view as user" session.

### `func CreateAccessToken`

CreateAccessToken mints a new HS256-signed access token.
jti is a fresh UUID-like random hex string; exp = now + ACCESS_TOKEN_TTL.

### `func ParseToken`

ParseToken parses and validates a JWT string, pinning the algorithm to HS256.
Returns Claims on success; wraps the underlying jwt error on failure.

Rotation window: tokens signed before the key change stay valid until they expire.

### `top of file`

─── helpers ──────────────────────────────────────────────────────────────────

## jwt_test.go

### `func TestParseTokenRejectsTamperedClaims`

Re-encode the payload with an escalated role but keep the old signature.

## login_backoff_test.go

### `func TestLoginRejectsOversizedCredentialsBeforeAnyWork`

A zero Handler has no pool or Redis: reaching either would panic, so a
clean 401 proves the length check runs first.

## mfa.go

### `const mfaChallengeTTL, mfaVerifyMax, mfaVerifyWindow, ...`

TOTP MFA (M-01). Password and social sign-in are gated by mfaGate: accounts
with MFA enabled, and privileged accounts (platform super_admin, org
owner/admin) which must have it, receive a short-lived challenge instead of
a session. Passkeys are exempt for every account, privileged included: login
finish refuses any assertion without the user-verification flag, so a passkey
is already a possession + biometric/PIN factor.

mfaFailWindow is how long wrong codes count toward cfg.MFAFailMax.

mfaChallengeFailMax is the wrong codes one challenge survives.

### `type mfaChallenge`

mfaChallenge is what a half-authenticated sign-in carries between the first
factor and the second. Enroll marks privileged accounts that still have to
enrol before they get a session.

### `func (Handler) isPrivileged`

isPrivileged reports whether MFA is mandatory for the account: a platform
super_admin or platform_admin, or a holder of admin.manage_org or admin.manage_roles in any
org (effective_permissions view — auth cannot import authz, which imports
auth).

### `func (Handler) activeOrgRequiresMFA`

activeOrgRequiresMFA reports whether the org the user would sign in to has
switched MFA on and its grace period is over, so the user must enrol before
getting a session. Other orgs' requirements are enforced when the user
switches into them (see orgs.handleSwitch).

### `func (Handler) mfaGate`

mfaGate returns true when sign-in may proceed straight to a session. Otherwise
it has written the challenge response (or a 500) and the caller must stop.

### `func (Handler) peekChallenge`

peekChallenge loads a challenge without consuming it.

A locked account's outstanding challenges are dead.

### `func (Handler) mfaLocked`

mfaLocked reports whether the account has hit its 24h wrong-code ceiling.

### `func (Handler) recordMFAFailure`

recordMFAFailure counts one wrong second-factor code against the account.

### `func (Handler) failChallenge`

failChallenge counts a wrong code against one challenge and spends it after
mfaChallengeFailMax, so a stolen first factor cannot be used to guess codes.

### `func (Handler) consumeChallenge`

consumeChallenge atomically spends the challenge; false means another
request already did.

### `func (Handler) mfaLimited`

mfaLimited applies the per-account verify limit (shared by every code-checking
endpoint) and writes the 429 when exceeded.

### `func (Handler) beginMFASetup`

beginMFASetup stores a fresh pending secret (replacing any earlier pending
one) and returns it with its provisioning URI.

### `func (Handler) confirmMFA`

confirmMFA activates the pending secret when code is valid and issues a fresh
set of recovery codes (returned once, stored hashed).

### `func (Handler) regenerateRecoveryCodes`

regenerateRecoveryCodes replaces every recovery code (used or not) with a
fresh set once a current TOTP code proves possession of the authenticator.
A recovery code is deliberately not accepted: a leaked code must not be able
to mint its own replacements.

### `func (Handler) checkSecondFactor`

checkSecondFactor validates a TOTP or recovery code for an MFA-enabled user.
recovery reports which kind was spent.

### `func (Handler) verifySecondFactor`

Guarded on last_step so two concurrent requests cannot both spend one code.

### `func secondFactorFailed`

secondFactorFailed maps a checkSecondFactor error to a response.

### `func (Handler) finishChallengeLogin`

finishChallengeLogin spends the challenge and mints the session it was guarding.

### `func (Handler) HandleMFAVerify`

HandleMFAVerify completes sign-in for an MFA-enabled account.

### `func (Handler) HandleMFAEnrollBegin`

HandleMFAEnrollBegin starts mandatory enrolment for a privileged account
that signed in with its first factor.

### `func (Handler) HandleMFAEnrollFinish`

HandleMFAEnrollFinish confirms the first code, returns the recovery codes
and completes the sign-in.

### `func (Handler) HandleMFAStatus`

─── authenticated management ────────────────────────────────────────────────

HandleMFAStatus reports the caller's MFA state for the Settings card.

org_deadline: when the active org starts refusing members
without MFA; nil when the org does not require it.

### `func (Handler) HandleMFADisable`

HandleMFADisable removes MFA after a valid code. Privileged accounts cannot
disable it: it is required for their role.

Recovery codes cascade with the user_mfa row.

### `func (Handler) HandleMFARecoveryRegenerate`

HandleMFARecoveryRegenerate issues a new set of recovery codes, invalidating
the old ones. Requires a current authenticator code and shares the MFA
verify rate limit.

## mfa_db_test.go

### `func newMFAHandler`

Real Redis: the lockout counter fails closed when Redis is unreachable.

### `func enrol`

enrol runs setup + confirm using the TOTP step one period behind now, so a
later code at a newer step is still accepted by the replay guard.

## mfa_lockout_test.go

### `func TestMFAAccountFailureCeiling`

The 24h per-account failure ceiling refuses further verification and kills
outstanding challenges, however many fresh ones the attacker mints.

### `func TestMFAChallengeDeletedAfterBadCodes`

Three wrong codes burn the challenge even though the account is not locked.

### `func TestSetupEndpointsRequireStepUp`

Passkey registration and TOTP setup demand step-up: no/incorrect password is refused.

### `func TestWebAuthnLoginBeginDoesNotLeakAccounts`

Login begin is identical for known and unknown emails (no allowCredentials)
and demands user verification.

## password_change.go

### `func (Handler) HandleChangePassword`

HandleChangePassword lets a signed-in user replace their password. Every other
session is revoked and the caller gets a fresh one, so a stolen session does
not survive the change.

Guards current-password guessing from a hijacked session.

The version bump invalidated the caller's own tokens too; re-issue them.

### `func (Handler) applyPasswordChange`

applyPasswordChange stores the new hash, bumps session_version and revokes
every refresh token in one transaction; it returns the new session version.

### `func revokeMCPConnections`

revokeMCPConnections revokes the user's active MCP connections. They hold
their own long-lived refresh tokens, so credential resets and "log out
everywhere" must kill them too or a stolen MCP grant survives the reset.

## password_test.go

### `func TestAccountLockedMessage`

A locked account must be refused, and the message must not distinguish a
suspension from a self-deactivation.

## provision.go

### `const SignupClosedMessage`

SignupClosedMessage is shown when closed sign-ups turn a new email away.

### `var errSignupClosed`

errSignupClosed stops a first-time sign-in (password or social) for an email
that closed sign-ups reject and that holds no pending invite.

### `func CanCreateAccount`

CanCreateAccount reports whether email may create a new account: sign-ups
are open or the email is allowlisted (config.SignupAllowlisted), or someone has
invited it — a pending, unexpired org or group invitation — so closing
sign-ups never breaks the invite flow.

## rbac_membership_db_test.go

### `func TestRegister_AssignsMemberRole`

Unreachable Redis: the limiter falls back to its in-memory window.

## refresh_grace_test.go

### `func TestHandleRefreshReplay`

TestHandleRefreshReplay drives the real handler: a replay of a just-rotated
token inside the grace window must hand back the very successor the first
call issued (no revocation), and the same replay after the window must
revoke the whole family.

Never rotated, only revoked: no token was used twice.

## revoke_race_db_test.go

### `func runWhileBlocked`

runWhileBlocked holds the queries in an open transaction, starts fn, and
commits only once fn is waiting on one of its row locks. That pins the
interleaving instead of hoping goroutines collide.

### `var inFlightRefresh`

inFlightRefresh is a rotation that has not committed: the live token is
consumed and its successor inserted.

### `func TestRevokeDuringRefresh`

No revoke path may leave the successor of an in-flight refresh alive.

A parent rotated long ago: presenting it again is token reuse.

### `func TestAccountSwitchDuringRevoke`

An account switch rotates inside the target's family, so it must not revive
one that is being revoked.

## session_limit.go

### `const LoginSessionsQuotaKey, DefaultLoginSessions, MinLoginSessions, ...`

The sign-in session limit is users.max_sessions (per-user override), else the
user's plan_limits row for LoginSessionsQuotaKey, else DefaultLoginSessions.
The constants live here because entitlements imports auth.

MaxLoginSessions matches users_max_sessions_check (migration 055).

### `type newSession`

newSession is the refresh-token row that starts a session family.

### `func (Handler) createSessionFamily`

createSessionFamily makes room under the user's session limit and inserts the
new family in one transaction. The user row lock serialises concurrent
sign-ins, which could otherwise both pass the check and exceed the limit.
The families refreshed longest ago are revoked first; their ids are returned.

NO KEY UPDATE: does not block inserts that only reference the user row.
The limit is read after the lock, in its own statement.

Wait out in-flight refreshes before choosing what to revoke, so the
choice sees when each session was really last refreshed.

Keep limit-1 live families, leaving room for the one inserted below; a
user far over a lowered limit is brought under it at once.

### `func (Handler) warnSessionsEvicted`

warnSessionsEvicted tells the account owner that this sign-in ended another
session: a security-trail entry and a queued email. Best effort, because the
sign-in has already committed. signInFamilyID keys the email so a sign-in
warns once.

## session_limit_db_test.go

### `func TestSessionLimit`

liveAfter signs in n times at once and returns the live family count.

### `func TestSignInOverLimitEndsAndReportsTheEvictedSession`

A sign-in that goes over the limit ends the evicted session's access token and
warns the owner once; a sign-in that evicts nothing sends nothing.

### `func TestSessionLimitEvictsRefreshingSession`

A session being refreshed while a sign-in evicts it must not survive through
the replacement token the refresh inserts.

## sessions.go

### `type sessionResponse`

sessionResponse is one signed-in device. ID is the refresh-token family_id:
it is stable across rotations, which is what makes it addressable.

### `func (Handler) currentFamilyID`

currentFamilyID returns the family of the request's refresh cookie, or ""
when the cookie is absent or unknown.

### `func (Handler) HandleSessionsList`

HandleSessionsList lists the caller's live sessions, newest activity first.
A family is live while its latest token is unrevoked and unexpired; each
rotation revokes the previous token, so that row's created_at is the last
refresh.

### `func (Handler) endSession`

endSession revokes one session family and drops its account-chooser entry,
then ends its access tokens. It reports false when the user has no live
session by that id. Every single-session sign-out goes through it.

### `func (Handler) endSessionOfToken`

endSessionOfToken signs out the whole session a refresh token belongs to. The
token may already be rotated (a stale cookie, or a refresh racing the
logout), so revoking only its own row could leave the session alive.

### `func (Handler) HandleSessionRevoke`

HandleSessionRevoke signs out one device: it can no longer refresh, and its
access tokens are refused from the next request. Revoking the caller's own
session behaves like logout.

### `func (Handler) blockCurrentAccessToken`

blockCurrentAccessToken blocklists the caller's access-token JTI, the same
way HandleLogout does, so signing out the current device is immediate.

## signup_gate_db_test.go

### `func TestCanCreateAccount_ClosedSignups`

Closed sign-ups admit only allowlisted emails and people holding a live
invite; an expired or revoked invite no longer counts.

## social.go

### `func getOIDCUser`

Google and LinkedIn both use the OpenID Connect userinfo shape (`sub`, `email`, `email_verified`, `name`,
`picture`), so one reader serves both. The verified flag is passed through as is: `findOrCreateSocialUser` links
to an existing account only when it is true. A non-200 answer is an error, never an empty user.

### `func (Handler) HandleOAuthRedirect` (unconfigured provider)

A provider with no client ID answers 404 before setting any cookie. Without that check the browser would be sent
to the provider with an empty `client_id` and see the provider's error page.

### `social_oidc_test.go`

- `TestGetOIDCUserKeepsVerifiedFlag`: verified and unverified emails come through unchanged; no `sub` and a
  provider error both fail.
- `TestLinkedInCallbackRejectsForgedState`: a forged `state` redirects to `state_mismatch`.
- `TestOAuthRedirectRefusesUnconfiguredProvider`: an unconfigured provider gets 404.

Replay: the exchange token is consumed before the nonce is compared, so any second use fails
(`TestSocialExchangeTokenIsSingleUse` in `social_nonce_db_test.go`, shared by every provider).

### `func oauthStateCookie`

oauthStateCookie namespaces the CSRF state cookie per provider. A single
shared "oauth_state" cookie meant a state issued by /api/auth/google was
accepted by /api/auth/github/callback and vice versa, so the state no longer
pinned the callback to the flow that started it.

### `func oauthAgeCookie`

oauthAgeCookie carries the 18+ declaration made on the sign-in page across
the provider round trip, so it is on record before an account is created.

### `const oauthNonceCookie`

oauthNonceCookie binds the exchange token to the browser that started the
flow: only its hash is stored with the token, and the Next.js callback
forwards the cookie value on exchange. Without it an attacker could finish
their own OAuth flow and plant the resulting exchange token in a victim's
browser (login CSRF).

### `var errAgeDeclarationRequired`

errAgeDeclarationRequired stops a first-time social sign-in that did not
declare 18+ before any account row is written.

### `func (Handler) HandleOAuthRedirect`

HandleOAuthRedirect starts the OAuth flow for the given provider.
Returns an http.HandlerFunc so it can be registered once per provider.

The cookie name carries the provider so a state minted by one
provider's redirect cannot satisfy another provider's callback.

Adding an account: force the provider's chooser so it does not
silently re-pick the account that is already signed in.

### `func (Handler) HandleOAuthCallback`

HandleOAuthCallback receives the provider redirect after user authorization,
exchanges the code for user info, finds or creates the MindForge account,
issues a short-lived exchange token, then redirects to the Next.js callback page.

The success redirect carries the one-time exchange token in its query
string; suppress the Referer header so the token cannot leak to any
third-party origin the destination page might contact.

The nonce cookie must survive this redirect: the Next.js /auth/callback
route reads it, forwards it on exchange, and clears it.

### `func (Handler) HandleSocialExchange`

HandleSocialExchange consumes a one-time exchange token and issues full auth cookies.
Called server-to-server by Next.js after the OAuth callback redirect lands on the browser.

Claim the one-time token in the same statement that checks it. Selecting on
used_at IS NULL and marking it used afterwards let two concurrent posts of
the same token both pass the check and both mint a session.

Fetch user first so SessionVersion is available for the access token claim.

A locked account cannot sign in, whichever provider vouched for it.

### `func (Handler) getProviderUser`

─── provider user fetching ───────────────────────────────────────────────────

### `func getGitHubUser`

Always resolve through /user/emails, which states verified explicitly, and
ignore the public-profile email entirely. Since a verified address is what authorises linking into an
existing account (findOrCreateSocialUser), it has to be read from the
field that actually says so.

### `func (Handler) findOrCreateSocialUser`

─── user upsert ─────────────────────────────────────────────────────────────

Social account already linked → fast path

Email match → link social account to existing user.

Two verification checks are required here, not one. The provider's
email_verified proves the person in front of the provider owns the
address. The *local* row's email_verified proves the MindForge account
claiming that address was ever confirmed to belong to it.

Checking only the provider side allowed account pre-hijacking: an attacker
registers victim@domain with a password and never verifies it — no
mailbox access needed — and when the victim later signs in with the
provider, they are linked into the attacker's row, which still carries the
attacker's password_hash. The attacker then triggers a verification mail
the victim has every reason to click, and the password becomes live.

So an unverified local row is not treated as belonging to the same person.
The social identity is the stronger claim on the address, so it takes the
row over: the unverified password is cleared, any sessions minted under it
are invalidated, and the address is marked verified on the provider's word.

No existing user → create account, but only when sign-ups admit this
email and once 18+ was declared. With sign-ups closed, an allowlist or
invite match counts only for a provider-verified address.

Brand-new user ID, so no permission cache entry can exist to invalidate.

Signing up through a provider is acceptance of the Terms and Privacy
Policy shown on the sign-in page; record it like the password path does.

### `func (Handler) backfillAvatarFromProvider`

backfillAvatarFromProvider fills avatar_url from the provider's picture
only while the user has never set one. Once set — by this backfill or by
a manual upload — it is never overwritten again, so a later profile
picture change on Google/GitHub is not pushed onto an account that has
customized its avatar.

## social_nonce_db_test.go

### `func TestSocialExchangeRequiresBrowserNonce`

TestSocialExchangeRequiresBrowserNonce covers login CSRF: an exchange token
minted in one browser must not be redeemable without that browser's nonce.

## stepup.go

### `type StepUp`

StepUp is the re-verification a signed-in user must pass before a sensitive
self-service action (data export, account deletion): the account's password
when it has one, plus a current TOTP/recovery code when MFA is enabled.
Social/passkey-only accounts without MFA have no factor to re-prove, so the
session itself is the boundary. Failures share the per-account MFA rate
limit and answer 403, so the frontend doesn't treat them as a dead session.

### `func (Handler) VerifyStepUp`

VerifyStepUp implements StepUp; it writes the error response and returns
false when verification fails.

### `type stepUpBody`

stepUpBody is the re-verification payload for endpoints with no other body.

### `func (Handler) requireStepUp`

requireStepUp reads {password, code} from the request and runs VerifyStepUp;
it writes the error response and returns false on failure.

## stepup_db_test.go

### `func TestVerifyStepUp`

TestVerifyStepUp: a password account must re-enter its password, an MFA
account must also present a current code, and an account with neither
factor passes on its session alone.

## verification.go

### `type Execer`

Execer is satisfied by *pgxpool.Pool and pgx.Tx.

### `func QueueVerificationEmail`

QueueVerificationEmail issues a fresh email_verify row for userID (link token
plus 6-digit code, superseding any older one) and queues the email carrying
both. q is the pool or the caller's open transaction; pass a transaction, so
the supersede, the new row and the job commit together. Neither credential is
returned: they only travel by email.

## verifycode.go

### `const verifyCodeDigits, verifyCodeTTL, maxVerifyCodeAttempts`

Email-verification one-time code.

The verification email carries both a link (high-entropy token, one tap) and
a 6-digit code (type it on another device). Both live on the same
auth_tokens row, so verifying by either one consumes the other: the row is
the single source of truth and there is exactly one way to flip
users.email_verified.

A 6-digit code has ~20 bits of entropy, so unlike the link it must not be
guessable by brute force. Three limits bound that: a short lifetime
(verifyCodeTTL, independent of the longer link TTL), a hard cap on wrong
guesses per row (maxVerifyCodeAttempts, burned atomically before the
compare so parallel guesses cannot race past it), and the per-account rate
limit on the endpoint.

### `func newVerifyCode`

newVerifyCode returns a uniformly random zero-padded 6-digit code.

### `func verifyCodeHash`

verifyCodeHash binds the code to its row's token hash, so a stolen hash
from one row is useless against another and the table never stores a
plaintext code.

### `type rowQuerier`

rowQuerier is the subset of pgxpool.Pool that checkVerifyCode needs.

### `func issueEmailVerification`

issueEmailVerification supersedes any outstanding verification rows for the
user and inserts a fresh one carrying both the link token and the code. It
returns the raw token and code to email. Superseding keeps one live code per
user, which is what makes the per-row attempt cap a per-account cap.

### `func checkVerifyCode`

checkVerifyCode burns one attempt on the live verification row for email and
reports whether code matches, returning the row and user ids on a match.
Every failure (unknown email, no live row, locked row, expired code, wrong
code) is the same (ok=false, nil), so the endpoint cannot be used to probe
which addresses are registered. Pass the pool, not a transaction: the burn
must commit even when the guess is wrong, or the cap would never trip.

The increment is the guard: it only matches while attempts < max and the
code window is open, and it is atomic, so N parallel guesses spend N
attempts rather than all reading the same counter.

## verifycode_db_test.go

### `func TestVerifyCodeLocksAfterMaxWrongGuesses`

The correct code is now refused: the row is burned out, not just the guesses.

### `func TestVerifyCodeSupersededAndExpired`

a collision is a 1-in-a-million coincidence, not a failure

## webauthn.go

### `type webAuthnUser`

─── webauthn.User adapter ────────────────────────────────────────────────────

webAuthnUser adapts a MindForge user + their registered passkeys to the
interface go-webauthn needs to run a registration or login ceremony. The
WebAuthn user handle is the user's UUID, raw 16 bytes (not the 36-char
string) — it must round-trip through an authenticator's storage, so it stays
as small and stable as possible.

### `func (Handler) loadWebAuthnUser`

loadWebAuthnUser loads a user and their registered passkeys into the shape
go-webauthn needs. Returns an error if the user does not exist — callers
that must not reveal account existence (login/begin) check that themselves
before calling this.

### `func parseWebAuthnUserID`

parseWebAuthnUserID recovers the MindForge user UUID string from a raw
WebAuthn user handle (the bytes an authenticator hands back at login).

### `func (Handler) saveWebAuthnSession`

─── in-flight challenge storage (Redis, one-time, 5 min TTL) ────────────────

go-webauthn's SessionData carries the ceremony challenge between the
begin/finish calls. It must never be trusted from the client, so it is
stashed server-side under an opaque handle and consumed exactly once.

### `func (Handler) requireWebAuthn`

requireWebAuthn reports whether passkey ceremonies are usable, writing a 503
and returning false otherwise. wa is only nil when WebAuthnRPID failed
config validation at startup (see NewHandler) — practically unreachable
since it derives from the already-validated FrontendURL, but the endpoints
degrade cleanly instead of panicking on a nil *webauthn.WebAuthn.

### `func (Handler) HandleWebAuthnRegisterBegin`

─── HandleWebAuthnRegisterBegin / Finish ─────────────────────────────────────
Enrollment for an already-authenticated user adding a passkey to their
account. This is never how a MindForge account is created — the user must
already have signed up with a password or OAuth.

### `type webauthnCredentialResponse`

─── HandleWebAuthnCredentials{List,Rename,Delete} ────────────────────────────

### `func (Handler) HandleWebAuthnCredentialDelete`

HandleWebAuthnCredentialDelete removes a registered passkey. Blocked when
this is the account's last-standing auth method (no password, no linked
social account, no other passkey) — otherwise the delete would lock the
user out with no way back in.

### `func (Handler) HandleWebAuthnLoginBegin`

─── HandleWebAuthnLoginBegin / Finish ────────────────────────────────────────

HandleWebAuthnLoginBegin starts a discoverable login ceremony. A request
email is deliberately ignored: scoping the challenge to an account's
credentials (allowCredentials) would tell an unauthenticated caller whether
that account exists and has a passkey. The authenticator picks the credential.

### `func (Handler) HandleWebAuthnLoginFinish`

HandleWebAuthnLoginFinish verifies the authenticator's response and, on
success, mints the same session cookies as every other login method. The
cookie-minting tail is deliberately identical to HandleSocialExchange in
social.go — same createSessionFamily/refresh-family/CSRF/cookie flow — the
only difference is AuthMethod:"passkey" in the JWT claims.

Policy: a passkey assertion with user verification is possession plus
biometric/PIN, so it satisfies MFA for every account, privileged ones
included (see mfaGate). That only holds if UV is really set, so refuse
anything else rather than trust the ceremony options alone.

Clone detection is advisory, not a block: platform authenticators can
report spurious regressions across sync/restore. Mirrors the existing
impossible-travel posture (alert + let the session proceed) rather than
silently killing a legitimate login.

Day-bucketed per user: a flapping authenticator sends one alert a day.

Checked only after the authenticator response verified, so the passkey
ceremony cannot be used to probe which accounts are locked.

### `func (Handler) notifyUserSecurityChange`

notifyUserSecurityChange looks up the user's email and sends a security
notice in the background.

## handler.go (refresh successor chain)

### `const refreshReplayChain = 4`

Two tabs (or a prefetch plus a navigation) can refresh with the same cookie at once. The loser's token
is already rotated, so the replay check looks for a live successor in the same family. It walks up to four
successors (`successorChain`, derived with `authtoken.Successor`), not one, because the winner may rotate
again before the loser's request lands. QA #816 saw phone pages render signed out until reload when the
chain was one deep.
