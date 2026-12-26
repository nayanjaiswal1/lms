# backend/internal/rewards

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## group_leaderboard_e2e_test.go

### `type groupLBFixture`

groupLBFixture seeds Class 10 -> Section A / Section B, one student per
section (userA 150 XP, userB 200 XP), a student of Class 10 itself
(userC 40 XP), and a mentor of Section A (never counted).

### `func TestGroupLeaderboard_SubtreeMemberTotal`

TestGroupLeaderboard_SubtreeMemberTotal verifies the "group" scope sums the
student members of the whole subtree: the Class board includes both
sections' students and its own, a Section board only its own, and mentors
never appear.

### `func TestGroupUserRank_ComputesFromDBWhenRedisCold`

TestGroupUserRank_ComputesFromDBWhenRedisCold verifies GetUserRank falls
back to a live Postgres computation for "group" scope, since no XP-award
path ZIncrBy's a group's Redis key.

## handler.go

### `func (Handler) ListDefinitions`

─── GET /api/rewards/definitions ────────────────────────────────────────────

### `func (Handler) GetMyProfile`

─── GET /api/rewards/me ─────────────────────────────────────────────────────

### `func (Handler) GetLeaderboard`

─── GET /api/rewards/leaderboard ────────────────────────────────────────────

Query params:

	scope        — global | org | group | course | feature  (default: org)
	scope_id     — UUID of the org/group/course (required for non-global scopes)
	feature_type — problems | quizzes (required when scope=feature)
	limit        — 1–100 (default 20)
	offset       — (default 0)

Include the caller's own rank.

### `func (Handler) GetMyRank`

─── GET /api/rewards/leaderboard/me ─────────────────────────────────────────

### `func (Handler) resolveLBKey`

─── helpers ──────────────────────────────────────────────────────────────────

resolveLBKey builds the Redis key and rejects any scope the caller's org does
not own. org/feature scopes are pinned to the caller's own org; group
and course ids must belong to it.

### `func anonymiseGlobal`

anonymiseGlobal hides identity of everyone but the caller on the
platform-wide board so it cannot be used as a cross-tenant user directory.

A learner who opted in (`ui_prefs.leaderboard_name = on`) keeps the display name and picture, plus a link when the public
profile is on. The real user id is never sent. The opt-in is read on every request, not from the Redis profile cache, so
switching it off hides the name at once. This is the first part of "learners see each other" (#552), next to the week and month
boards, badges and live path presence. Follow, friends, squads and head-to-head are not built.

## handler_leaderboard_rank_error_test.go

### `type rankFailHook`

rankFailHook serves a one-row leaderboard page and fails ZREVRANK, so only
the caller's own rank lookup errors. No network connection is ever made.

## models.go

### `type xpLevelDef`

─── XP level definitions (hardcoded — not in DB) ────────────────────────────

-1 for the final level

### `const XPProblemSolved, XPQuizPassedFirst, XPQuizPassedRepeat, ...`

─── XP award constants ───────────────────────────────────────────────────────

### `var StreakMilestones`

StreakMilestones maps streak day threshold → XP bonus. Used by CheckStreakMilestones.

### `type RewardDefinition`

─── Public types ─────────────────────────────────────────────────────────────

### `type AwardResult`

AwardResult is returned by AwardXP and piggybacked on API responses.

### `type AwardXPRequest`

AwardXPRequest bundles all context for a single XP award event.

non-nil when the event happens inside a course

DedupeKey makes an award once-per-user: it is stored as xp_events.ref_key under a partial unique index
(user_id, ref_key), so a repeat is a no-op. Solves use "cp:<problem_id>" (coding practice) and
"path:<topic_tag>" (path problems).

### `func ComputeLevel`

─── Helpers ──────────────────────────────────────────────────────────────────

## repo.go

### `const userProfileTTL`

─── Redis key schema ─────────────────────────────────────────────────────────

	leaderboard:global                          — platform-wide
	leaderboard:org:{org_id}                    — org-scoped
	leaderboard:group:{group_id}                — group-scoped (total XP of the students in its subtree, DB-computed)
	leaderboard:course:{course_id}              — course-scoped
	leaderboard:feature:org:{org_id}:problems   — problems only
	leaderboard:feature:org:{org_id}:quizzes    — quizzes only
	user_lb_profile:{user_id}                   — display data hash (TTL 10 min)

### `type Repo`

Repo handles all DB and Redis operations for the rewards domain.

### `func (Repo) AddXPAndGetTotal`

─── PostgreSQL: XP ──────────────────────────────────────────────────────────

AddXPAndGetTotal inserts an xp_event and atomically increments user_stats.total_xp.
Returns (newTotalXP, currentLevelInDB, awarded, error). The level in DB is the value
BEFORE this call updates it — used to detect a level-up. awarded is false when the
DedupeKey was already used; user_stats is then left untouched.

UPSERT user_stats — returns new total_xp and the CURRENT (pre-level-update) xp_level.

### `func (Repo) UpdateUserLevel`

UpdateUserLevel writes the computed level name and number to user_stats.

### `func (Repo) UpdateDailyStreak`

UpdateDailyStreak counts the user's current day into the streak: unchanged if
already counted, +1 after the previous day, otherwise back to 1. Days are cut
in the user's timezone. Returns the new streak value.

>= : after a timezone change the stored day can be ahead of today.

### `func (Repo) GetAllDefinitions`

─── PostgreSQL: badges ───────────────────────────────────────────────────────

### `func (Repo) GetDefinitionsByEvent`

GetDefinitionsByEvent returns definitions for a specific trigger event.

### `func (Repo) GrantAchievement`

GrantAchievement inserts a user_achievement row.

already earned — ON CONFLICT returned no row

### `func (Repo) GetCountForBadgeCheck`

GetCountForBadgeCheck returns the current stat value for a given trigger event.
Counts are derived from their source tables; only course/streak use user_stats.

problem_solved = done topics (user_topics) that sit on one of the user's paths + distinct coding-practice problems
with an accepted submission. Counting the source tables (not xp_events) means solves from before XP was
awarded for them still count toward the problem badges.

ponytail: solves made before migration 080 got no XP and are not backfilled; their badges catch up on the
next solve. Backfill xp_events with ref_keys if historical XP is ever wanted.

early_bird = lessons completed (module_completed XP events) before 08:00 in the learner's
user_profiles.timezone; an empty or unknown zone name falls back to UTC (checked against
pg_timezone_names, since AT TIME ZONE errors on a bad name). AwardXP checks it after every
module_completed award, so a learner with earlier early lessons gets it on their next lesson.

### `func (Repo) CheckAndGrantBadges`

CheckAndGrantBadges checks all badge definitions for the given event against the
user's current stat and grants any newly earned badges. Returns only newly granted ones.

already earned (ON CONFLICT DO NOTHING returned nothing)

### `func (Repo) GrantEventBadges`

GrantEventBadges grants every definition of an event whose condition the caller checked and
which no stored count can rebuild: speed_demon, granted by coding practice when an accepted run
beats at least SpeedDemonPct (85%) of other solvers (codingpractice `standing`).

### `func (Repo) CheckAndGrantLevelBadges`

CheckAndGrantLevelBadges checks and grants level_reached badges for a specific level.

### `func (Repo) GetUserRewardProfile`

─── PostgreSQL: user profile ─────────────────────────────────────────────────

GetUserRewardProfile returns the full XP + achievement profile for a user.

### `func (Repo) IncrementSortedSets`

─── Redis: sorted sets ───────────────────────────────────────────────────────

IncrementSortedSets updates all applicable leaderboard sorted sets for one award event.

### `func (Repo) GetLeaderboard`

GetLeaderboard fetches a page from the sorted set and joins user display data.
Falls back to PostgreSQL for users missing from the profile hash cache.

Sorted set empty or missing — fall back to PostgreSQL.

### `func (Repo) SetUserProfileCache`

SetUserProfileCache writes the user's display data to the Redis hash with a 10-min TTL.

### `func (Repo) GetUserRank`

GetUserRank returns the 0-based rank of a user in a sorted set and their score.

"group" scope has no real-time ZIncrBy write path (IncrementSortedSets
only touches global/org/course/feature on XP award — membership of a
subtree is not known to a single XP event), so its Redis key is never
populated. Compute directly from Postgres instead of
silently reporting "not ranked".

### `func (Repo) groupUserRankFromDB`

groupUserRankFromDB computes a user's 0-based rank and total XP among the
students of a group's subtree directly from Postgres — the DB-fallback
counterpart to leaderboardFromDB's "group" case, needed because group scope
has no Redis sorted set to rank against (see GetUserRank).

### `const groupStudentIDsSQL`

groupStudentIDsSQL selects the text user ids of the students of every group in
the "sub" subtree CTE (callers prepend groups.SubtreeCTE("sub", ...)). Archived
groups in the subtree are skipped, so an archived sub-group's students drop off
the parent's board.

### `func (Repo) leaderboardFromDB`

─── PostgreSQL: fallback leaderboard ────────────────────────────────────────

leaderboardFromDB builds a leaderboard page directly from the DB when Redis is cold.

Determine scope from the key

Member-based subtree total: every student of the group or any
descendant, scored by their total XP.

Matches IncrementSortedSets: both quiz_passed and quiz_perfect XP count.

### `const warmupPageSize`

─── Leaderboard warm-up ─────────────────────────────────────────────────────

warmupPageSize bounds how many org ids WarmLeaderboards loads per
round-trip, so startup doesn't spike memory pulling every active org
into one slice at once on a large deployment.

### `func (Repo) WarmLeaderboards`

WarmLeaderboards rebuilds all Redis sorted sets from xp_events on startup.
Runs in a background goroutine — never blocks the server start.

Each board is replaced, not merged (`replaceBoard`: DEL + ZADD in one MULTI). Merging with
ZADD left members whose XP no longer exists in PostgreSQL (a reset or restored database, a
deleted account), so the leaderboard showed XP the profile's `user_stats.total_xp` did not
(issue #794: 200 XP on the leaderboard, 0 / 500 on the profile). An empty board is deleted,
and reads fall back to `leaderboardFromDB`.

Global

Per-org + per-org feature boards, keyset-paginated so a large org
count is never loaded into memory all at once.

### `func (Repo) listActiveOrgIDs`

listActiveOrgIDs returns up to limit active org ids with id::text > afterID
(afterID = "" for the first page), ordered by id::text — a keyset page for
WarmLeaderboards' paginated startup sweep.

### `func (Repo) rebuildFeatureBoard`

rebuildFeatureBoard rebuilds a feature-scoped leaderboard sorted set from xp_events.
reasons vararg supports one or more reason values (e.g. "quiz_passed", "quiz_perfect").

### `func parseLBKey`

parseLBKey decodes a leaderboard Redis key into (scope, scopeID, featureType).

16 chars

18 chars

19 chars

24 chars

### `var scopeOwnerSQL`

scopeOwnerSQL is the ownership check per leaderboard scope. A group must also be
active: an archived group has no leaderboard, matching the group picker, which
lists active groups only (QA #794).

### `func (Repo) ScopeInOrg`

ScopeInOrg reports whether a group/course id belongs to orgID (and, for a group, is active).
Other scopes are keyed by the caller's own org and need no lookup.

## routes.go

### `func NewServiceFromPool`

NewServiceFromPool creates a Service directly for injection into other services.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts reward endpoints. Caller has already applied RequireAuth + RequireCSRF.

Public — badge catalog (cache-able).

Authenticated — user profile and leaderboard.

## scope_isolation_db_test.go

### `func TestScopeInOrg_RejectsOtherTenantsGroup`

Leaderboard scope ids come from the client; ScopeInOrg is the tenancy gate, and an archived group fails it.
A group owned by org A must not be accepted as an org B scope.
(XP/achievement tables are per-user with no by-id read/update API, so the
scope owner check is the cross-tenant read boundary in this repo.)

## service.go

### `func (Service) WarmLeaderboards`

WarmLeaderboards rebuilds Redis sorted sets from PostgreSQL on startup.
Call in a goroutine — it never blocks.

### `func (Service) AwardXP`

AwardXP awards XP for an event, updates the leaderboard, recomputes the
user's level, and checks for newly earned badges. Always returns a valid
AwardResult — reward failures are logged but never propagated to the caller,
so a reward bug can never break the primary action.

1. Persist XP event and increment user_stats.total_xp. A repeated DedupeKey stops here with an empty result.

2. Compute new level and persist if changed.

3. Update Redis sorted sets.

4. Refresh user profile hash in Redis.

5. Check and grant event-specific badges.

6. Check level-up badges if the user just levelled up.

### `func (Service) CheckStreakMilestones`

CheckStreakMilestones awards bonus XP and grants badges when a streak threshold
is crossed. Safe to call after every streak increment — only fires on milestones.

### `func (Service) UpdateStreakAndCheckMilestones`

UpdateStreakAndCheckMilestones updates the daily streak counter for a user and
fires milestone rewards (XP + badges) when a threshold is first crossed.
Non-fatal: errors are logged but never returned.

### `func (Service) GetUserRewardProfile`

GetUserRewardProfile returns the full XP, level, and achievement profile for a user.

### `func (Service) GetLeaderboard`

GetLeaderboard returns a paginated leaderboard for the given scope.
key is a Redis sorted-set key (e.g. "leaderboard:org:{id}").

### `func (Service) GetUserRank`

GetUserRank returns the 1-based rank and XP score of a user in a leaderboard scope.

not ranked

convert 0-based to 1-based

### `func (Service) ScopeInOrg`

ScopeInOrg reports whether the group/course scope id belongs to orgID.
Scopes keyed by org (org, feature, global) are always owned.

## repo.go

### `func shareTiedRanks`

Equal XP shares one rank (1, 2, 2, 4), on every board list and in `GetUserRank`, which counts strictly higher scores.
ponytail: ties are merged within one page; a tie split across two pages restarts at the row position. Pass the score of the
row before the page if boards ever show page 2 with ties.
