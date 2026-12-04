# backend/internal/presence

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the two presence endpoints. optionalAuth sets Claims when a valid session exists
and never rejects, so a signed-in visitor is counted by account and a guest by their anonymous id.

public: anonymous visitors of a public subject ping and read its stats; no account exists to authenticate.
Per-IP budget comes from the /api/public/ rate-limit rule; id issuance has its own daily limit.

### `func (Handler) Ping`

Ping handles POST /api/public/presence: issue an id, count a visit, or report progress.

### `func (Handler) Online`

Online handles POST /api/public/presence/online: a viewer heartbeat; answers with how many are viewing now.

### `func (Handler) Stats`

Stats handles GET /api/public/presence/{kind}/{ref}. Cacheable: the snapshot is at most an hour old anyway.

## kind.go

### `package`

Package presence holds anonymous community stats for public subjects: how many people visit, how many are
learning, how far along they are. It knows nothing about paths: a feature registers a Kind (what "public"
means for it, what its items are) and gets the ping/stats endpoints, the hourly rollup and the public MCP
tools for free. No personal data is stored; a guest is a random signed id.

### `var ErrNotFound, ErrBadID, ErrBadBucket, ...`

ErrNotFound covers an unknown kind and a subject that does not exist or is not public, so the two are
indistinguishable to a caller.

### `type Subject`

Subject is one public thing a visitor can open, e.g. a public path.

stable internal id, the key of every presence table

### `type Item`

Item is one step of a subject, in order. Ref is what a progress set holds.

1-based, in path order

### `type Detail`

Detail is a subject with its items.

### `type CatalogEntry`

CatalogEntry is one row of a kind's public catalog.

### `type UserProgress`

UserProgress is what signed-in learners have done in a subject: Total items and, per learner with at least
one item done, how many and when they last finished one.

### `type Kind`

Kind is implemented once per feature. Every method must treat only public subjects as existing.

### `const bucketCount`

Buckets: 0 = no progress (not a learner), 1 = up to 24%, 2 = 25-49%, 3 = 50-74%, 4 = 75-99%, 5 = done.

### `func BucketOf`

BucketOf is the one rule for turning progress into a bucket; the page mirrors it for guests.

### `var bucketMid`

bucketMid is the progress value reported for a bucket.

### `func Clean`

Clean makes author-written text safe to hand to a model as tool output: markup and control characters
removed, whitespace collapsed, length capped (in runes).

## presence_db_test.go

### `type fakeKind`

fakeKind has one public subject, "pub" (id s1); every other ref is not public.

### `func TestStatsThresholdPublicOnlyAndVisitorRollup`

Stats stay hidden (and unstored) under the k-threshold, a non-public subject is not found, and a visitor who
came on several days counts once for the month but once per day.

An older client's row has no percent: it counts at its bucket's midpoint.

### `func TestPingForgedIDAndDistinctLearners`

A forged id is rejected, a guest is one learner however often they report, and forgetting needs a valid id.

A percent implies its bucket (80% is bucket 4) and is stored exactly.

A signed-in visitor is counted by account and gets no learner row.

### `func TestOnlineCountsDistinctRecentViewers`

Online counts distinct viewers (a repeat heartbeat is the same viewer), and drops one that stopped beating.

both earlier beats age out of the window; the next beat leaves only itself

## rollup.go

### `func (Service) Rollup`

Rollup is the hourly job: for every registered kind and public subject it records unique visitors per UTC
day and calendar month, rebuilds the stats snapshot, and drops guest rows idle past LearnerRetention. One
subject failing does not stop the others; the first error is returned after all ran.

### `func (Service) monthUnion`

monthUnion counts distinct visitors over every day of the month of `month` up to `today`: PFCOUNT over
several keys is a true union, so a visitor on 20 days counts once (summing the days would count them 20 times).

### `func (Service) rollupSubject`

Yesterday is recounted so pings that landed after midnight are included. The previous month is recounted
too while it is still within the HyperLogLog TTL, so its last run before it expires is its final value.

A guest row without a percent (sent by an older client) counts at its bucket's midpoint.

### `func median`

median returns the middle learner's progress percent (the lower middle for an even count); 0 for none.

## service.go

### `const MinLearners, LearnerRetention, activeWindow, ...`

MinLearners is the privacy threshold (k): a subject with fewer learners shows no stats and none are stored.

LearnerRetention is how long an idle guest row is kept. The page pings at most weekly, so an active
guest keeps their row alive.

### `func New`

New builds the service. secret signs anonymous ids; the server refuses to boot without it (config.Load).

### `func (Service) Register`

Register adds a kind; call it before the server starts serving.

### `func (Service) Resolve`

Resolve returns the public subject for (kind, ref), or ErrNotFound.

### `func (Service) Kind`

Kind returns a registered kind (for the public MCP tools).

### `type PingRequest`

PingRequest is one visit or progress report. Bucket and Percent nil = a visit only. Percent (0-100) is
the guest's exact progress and implies its bucket; Bucket alone is what older clients send.

### `type PingResult`

PingResult carries a newly issued anonymous id, empty when the caller already had one or is signed in.

### `func (Service) Ping`

Ping records a visit and, for a guest reporting a bucket, their progress. userID is the signed-in user
from the session ("" for a guest): a signed-in visitor is counted by user id and their progress is read
from their account, so no learner row is written for them.

A Redis outage must not break the page or local progress: the visit is simply not counted.

### `func (Service) viewer`

viewer names who is calling: a signed-in user by account, a guest by their signed anonymous id. A guest
without one is issued a new id (returned as issued), within the per-IP daily limit.

### `const onlineWindow`

onlineWindow is how long after its last heartbeat a viewer still counts as online; clients beat every 60s.

### `type OnlineResult`

OnlineResult is the live viewer count of a public subject; ID is a newly issued anonymous id, if any.

### `func (Service) Online`

Online records a heartbeat of this viewer on a subject and returns how many distinct viewers beat in the last
onlineWindow. Count only: no identity is stored beyond the opaque viewer key, which expires with the window.
ponytail: no subject lookup (no DB hit per beat), so any ref gets a counter, bounded by length limits and the
150s key expiry; add a Redis-cached Resolve if arbitrary refs become a problem. Stale members are pruned on
1 beat in 10 (reads use ZCOUNT over the window), so a beat is ZADD + ZCOUNT + EXPIRE.

A Redis outage must not break the page: no count is shown.

### `func (Service) saveLearner`

saveLearner stores a guest's bucket and, when the client sent it, exact percent (nil for older clients).

### `func (Service) ForgetGuest`

ForgetGuest deletes a guest's learner row after they import their progress into an account. Best effort by
design: a bad id is ignored (nothing to forget), and the caller only logs a failure.

### `type Stats`

Stats is the snapshot shown on a public page. Visible is false below the privacy threshold.

Unique visitors per UTC day (last historyDays) and per calendar month (last historyMonths), oldest first.
Only present while Visible, so history is hidden under the same privacy threshold as the snapshot.

### `type HistoryPoint`

HistoryPoint is one period of visitor history; Start is the UTC day, or the first day of the month.

### `func (Service) history`

history reads the newest n rows of one period kind, returned oldest first.

### `func (Service) Stats`

Stats returns the stored snapshot for a public subject, ErrNotFound otherwise.

## signer.go

### `func (Service) issueID`

issueID returns a new anonymous id: 32 random hex chars, a dot, and an HMAC tag. Only this server can mint
one, so a client cannot invent ids to inflate counts or overwrite another guest's row.

### `func (Service) verifyID`

verifyID returns the random part of a signed id, or ErrBadID.
