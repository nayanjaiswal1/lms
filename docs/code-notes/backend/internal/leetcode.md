# backend/internal/leetcode

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## client.go

### `package`

Package leetcode links a user's LeetCode account and imports the problems they solved there into
their path progress (paths.MarkSolved), so every sheet containing those problems shows them as solved elsewhere until the user confirms them there.

Two sources:
  - public GraphQL (username only): the 20 most recent accepted submissions, with dates. Used on
    link, on "Sync now" and by the hourly auto-sync job (handlers.HandlerLeetcodeSync).
  - /api/problems/all/ with the user's LEETCODE_SESSION cookie: every solved problem, undated. Used
    once by a full import. The cookie is sent to leetcode.com in that one request and never stored
    or logged; it also proves which account it belongs to, which becomes the linked username.

### `const baseURL, userAgent, requestTimeout, ...`

/api/problems/all/ is ~2 MB for ~4,000 problems

### `var ErrUserNotFound, ErrSessionInvalid, ErrUpstream, ...`

usernameRe matches what LeetCode allows plus "." for old accounts; kept in step with
leetcode_accounts_username_check.

sessionRe is the JWT alphabet: no ';', ',', spaces or CR/LF, so the value cannot smuggle other
cookies or headers into the request.

slugRe filters upstream data before it becomes a topic_tag.

### `func validSession`

validSession reports whether s can be a LEETCODE_SESSION value (a JWT, a few hundred bytes).

### `const recentACLimit`

recentACLimit is LeetCode's cap for the public recent-accepted list.

### `func newClient`

LeetCode answers a bad session with a redirect to the login page; never follow one, so
the cookie only ever reaches the URL we built.

### `func (client) recent`

recent returns the canonical username and the user's most recent accepted solves (dated).

### `func (client) allSolved`

allSolved returns the session owner's username and every problem they solved (undated).

### `func (client) do`

do sends req and decodes a 200 JSON answer into dst. A redirect, 401 or 403 is errSignedOut (what
LeetCode answers a bad session with); anything else is ErrUpstream.

## client_test.go

### `func TestValidSession`

TestValidSession: only a bare JWT-alphabet value passes, so a pasted value can never add another
cookie or header to the request sent to leetcode.com.

## handler.go

### `const rateKeyPrefix, rateMax, rateWindow`

Every call that reaches LeetCode (link, sync, import) shares one per-user budget.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the LeetCode sync API, gated like the path tracker it writes into. The caller
applies RequireAuth + RequireCSRF.

### `func (Handler) GetAccount`

GetAccount handles GET /api/leetcode: {account: Account|null}.

### `func (Handler) Link`

Link handles PUT /api/leetcode {username}: links the username and imports its recent solves.

### `func (Handler) Sync`

Sync handles POST /api/leetcode/sync: imports the linked account's recent solves now.

### `func (Handler) Import`

Import handles POST /api/leetcode/import {session}: a one-shot full import with the user's
LEETCODE_SESSION cookie. The value is validated, sent to leetcode.com once and dropped; it is
never stored, logged or echoed back.

### `func (Handler) Unlink`

Unlink handles DELETE /api/leetcode: forgets the account, keeps the progress it marked.

### `func (Handler) allow`

allow spends one slot of the user's LeetCode budget, answering 429 when it is used up.

## service.go

### `var ErrNotLinked`

ErrNotLinked: the user has no linked LeetCode account.

### `const autoSyncEvery, AutoSyncPause, lastErrNotFound, ...`

autoSyncEvery is how stale an account gets before the hourly job syncs it again.

AutoSyncPause spaces consecutive auto-sync requests so the per-account jobs (run one at a
time, see handlers.LeetcodeSyncUserHandler) stay a polite client of LeetCode.

lastErr* are what the settings card shows when the latest sync failed.

### `type Account`

Account is a user's linked LeetCode account and how its latest sync went.

### `type SyncResult`

SyncResult is one sync: how many solves LeetCode reported and how many were newly marked done.

### `func (Service) Get`

Get returns the user's linked account, ErrNotLinked when there is none.

### `func (Service) Link`

Link checks that username exists on LeetCode, links it (replacing any earlier one) and imports
its recent solves.

### `func (Service) Sync`

Sync imports the linked account's recent solves. A failure is recorded on the account so the
settings card can say why auto-sync stopped marking problems.

### `func (Service) Import`

Import uses a LEETCODE_SESSION cookie once to import every problem its owner solved, and links
that owner's username. The cookie is never stored.

The full list is undated; the recent list adds real dates for the latest solves, so those
still enter the revision schedule. It goes first: MarkSolved keeps the first copy of a slug.

### `func (Service) Unlink`

Unlink forgets the linked account; progress it marked stays.

### `func (Service) save`

save links username to userID and marks solves done, in one transaction.

Imported solves award no XP: they are history from another site (a full import can mark hundreds at once and
would flood the leaderboard). They still count toward the problem badges, which are counted from
user_problem_progress on the next on-platform solve.

A different username starts a new link; the same one keeps linked_at and its last full import.

### `type StaleAccount`

StaleAccount is a linked account due for an auto-sync.

### `func (Service) StaleAccounts`

StaleAccounts lists every account not synced for autoSyncEvery, stalest first.
One account failing never stops the rest; it is recorded on that account (see Sync).
