# backend/internal/paths

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## authoring_db_test.go

### `func TestSameTitleItemsKeepIndependentProgress`

Same title in two lists: each item is tagged by its own id, so progress is independent.

### `func TestItemDueOn`

due_on = day start + offset-cur from the pointer; null when untracked or no offset.

### `func TestUpdateItemClearsDayOffset`

An explicit null clears day_offset; an absent key leaves it alone.

external_url and cue_text clear the same way

### `func TestUpdateItemTypeAndGroup`

Type and group move together with the rest of the edit; an absent group leaves the item where it is.

### `func TestForkListCopiesItemsWithoutProgress`

Fork copies items under new tags and carries no progress.

### `func TestAuthoringAuthz`

Item writes are owner-only (403); PATCH /start by someone who does not track the path is 404.

### `func TestForkListIdempotencyScope`

A combine of one list is not a fork, the fork is race-free, and a source the caller can no longer see
does not hand back the old copy.

a pre-existing combine of the same single list (source_path_ids set, forked_from NULL)

### `func TestBulkItemsAreAtomic`

A bulk edit is all-or-nothing: one unknown item rolls back the others, and a bulk add keeps order and the new fields.

## buddies.go

### `imports`

Study buddies: two active members of one org pair up on a plain path and see each other's progress.

HTTP contract (all under content.paths; JSON is snake_case like every other paths DTO):

	GET   /api/paths/today
	      -> TodayResponse     {"paths":[DayPlan]}  (DayPlan/PlanItem: see today.go)
	GET   /api/paths/{id}/buddies
	      -> BuddiesResponse   {"buddies":[BuddyState],"link":{"enabled":bool,"token":".."}}  (token only while enabled)
	PUT   /api/paths/{id}/buddies/link                body {"enabled":bool}: switches the caller's reusable join link on or off
	      -> LinkState         (off cancels the requests still waiting)
	PATCH /api/paths/{id}/buddies/{bid}               body PatchBuddyRequest {"action":"accept|decline|cancel|revoke"}
	                                                    or {"shares_notes":true|false}  (exactly one key; own side only)
	      -> BuddyState        (accept: link owner only, also subscribes the requester to the path, same transaction)
	POST  /api/path-buddies/preview                   body TokenRequest {"token":".."}
	      -> InvitePreview     {"inviter_name":"..","path_title":"..","path_slug":"..","description":"..","items":int}  (404 when invalid or not allowed for you)
	POST  /api/path-buddies/peek                      body TokenRequest; no login: who invited and to which path, nothing more
	      -> InvitePeek        {"inviter_name":"..","path_title":".."}  (404 when invalid or switched off)
	POST  /api/path-buddies/join                      body TokenRequest {"token":".."}
	      -> BuddyState        status "pending": a request the link owner accepts or declines
	GET   /api/paths/{id}/buddies/progress
	      -> BuddyProgressResponse {"buddies":[BuddyProgress]}

	BuddyState    {"id","path_id","path_title","role":"inviter|invitee","status":"pending|accepted|declined|cancelled|revoked",
	               "display_name":string|null,"shares_notes":bool,"other_shares_notes":bool,"created_at","responded_at":string|null}
	BuddyProgress {"buddy_id","display_name","recent_done":[{"title","date"}] (<=5, newest first),"next_up":string,"done":int,"total":int,"current_day":int,"today_planned":int,"today_done":int,
	               "last_14_days":[{"date":"YYYY-MM-DD","done":int}] (14 entries, oldest first),
	               "shares_notes":bool,"notes":[{"item_title","notes"}] (always []; filled only when the buddy shares notes)}

Privacy: there is no user search or list endpoint, and nothing is sent to an address anyone types. A user reads
another user's progress only through an accepted pair. Opening a link only sends a request to its owner, who
sees the requester's name (both are members of the same org) and decides; nothing ranks buddies.

### `const buddyPending, buddyAccepted, buddyCancelled, ...`

Buddy statuses (path_buddies.status).

### `const actionAccept, actionDecline, actionCancel, ...`

Buddy PATCH actions.

### `const roleInviter, roleInvitee`

Roles of the caller in a pair.

### `const NotifTypeBuddyRequest, NotifTypeBuddyAccepted, NotifTypeBuddyRevoked, ...`

Notification types and limits.

maxBuddiesPerPath caps accepted buddies plus waiting requests a member holds on one path.

### `var ErrBuddyTransition, ErrBuddyInvite, ErrBuddyLimit, ...`

ErrBuddyTransition: the action is not allowed from the pair's current state or for the caller's role.

ErrBuddyInvite: the invite token is unknown, used, expired or not usable by the caller; one error for all so
a probe learns nothing.

ErrBuddyLimit: the member already has maxBuddiesPerPath buddies and requests on this path.

ErrBuddyExists: the two users are already paired (or have an open invite) on this path.

### `type LinkState`

LinkState is the caller's join link on a path; Token is empty while it is off.

### `type SetLinkRequest`

SetLinkRequest is the body of PUT /api/paths/{id}/buddies/link.

### `type PatchBuddyRequest`

PatchBuddyRequest changes a pair: either a state action or the caller's own notes-sharing consent.

### `type TokenRequest`

TokenRequest is the body of the token preview/accept endpoints.

### `type InvitePreview`

InvitePreview is all an invitee may see before accepting.

Description is the path's own blurb ("" when none); Items counts what is on it.

### `type InvitePeek`

InvitePeek is the little a signed-out visitor holding a join link may see, so they can decide to sign in.

### `type BuddyState`

BuddyState is one pair as the caller may see it.

### `type BuddiesResponse`

BuddiesResponse wraps the caller's pairs on one path and their join link.

### `type DayCount`

DayCount is one cell of the last-14-days grid.

### `type SharedNote`

SharedNote is one item note a buddy chose to share.

### `type BuddyProgress`

BuddyProgress is an accepted buddy's progress on the path; notes only with their consent.

RecentDone: the buddy's latest finished items (newest first); NextUp: the first unfinished item, "" when all done.

DoneTags are the topic tags of every item the buddy finished, NextTag the first they have not (for row markers).

### `type DoneItem`

DoneItem is one finished item of the path and the buddy's local day it was finished.

### `type BuddyProgressResponse`

BuddyProgressResponse wraps the caller's accepted buddies' progress.

### `type TodayResponse`

TodayResponse is GET /api/paths/today.

### `func nextStatus`

nextStatus is the pair state machine: the status an action leads to, and whether the caller's role may take it.
The link owner (inviter) answers a waiting request; the requester (invitee) may withdraw it; either side may end an accepted pair.

### `type Buddies`

Buddies is the pairing store and its notifications.

### `func NewBuddies`

NewBuddies constructs Buddies.

### `const displayNameSQL`

displayNameSQL is the public name of user alias u (profile display name, else account name).

### `func (Buddies) SetLink`

SetLink switches the caller's join link for a path they track on or off. Switching on twice keeps the same
link; switching off deletes it and cancels the requests still waiting, so nobody can be let in afterwards.

### `func (Buddies) Link`

Link returns the caller's join link for a path.

### `func canAccessBuddyPath`

canAccessBuddyPath reports whether userID is an active member of orgID and may view the plain path.

### `func (Buddies) Respond`

Respond applies a state action or a consent change to a pair the caller belongs to, in one transaction.

### `func (Buddies) acceptTx`

acceptTx turns a pending request into an accepted pair, tracks the path for the requester (userID) and tells them, inside tx.

### `type linkTarget`

linkTarget is what a join token points at.

### `func findLink`

findLink resolves a token to its path and owner; an unknown or switched-off token is ErrBuddyInvite. lock
("FOR UPDATE OF up") serialises joins against the owner's buddy count.

### `func (Buddies) Preview`

Preview returns the only things a token holder may see before asking to join; every refusal is ErrBuddyInvite.

### `func (Buddies) Peek`

Peek names the inviter and the path behind a token for a visitor who is not signed in; an unknown or
switched-off token is ErrBuddyInvite. Whether they may join is checked after they sign in (Preview, Join).

### `func (Buddies) Join`

Join sends a request to the link owner for userID. Nothing is shared and the path is not tracked until the
owner accepts; the owner is notified.

### `func (Buddies) Pairs`

Pairs lists the caller's live pairs on a path.

### `func buddyStates`

buddyStates reads the caller's pairs on a path (or one pair by id) as the caller may see them: the other
party's name is always shown (both are members of the same org).

### `func (Buddies) Progress`

Progress returns each accepted buddy's progress on the path. Only accepted pairs between two still-active
org members are read; notes come back only when that buddy switched sharing on.

### `func (Buddies) progressOf`

untracked: matches no day_offset

### `func (Handler) Today`

---- HTTP ----

Today handles GET /api/paths/today: every tracked path's items due now plus carried-over ones.

### `func (Handler) SetBuddyLink`

SetBuddyLink handles PUT /api/paths/{id}/buddies/link.

### `func (Handler) ListBuddies`

ListBuddies handles GET /api/paths/{id}/buddies.

### `func (Handler) PatchBuddy`

PatchBuddy handles PATCH /api/paths/{id}/buddies/{bid}.

### `func (Handler) PreviewBuddyInvite`

PreviewBuddyInvite handles POST /api/path-buddies/preview.

### `func (Handler) PeekBuddyLink`

PeekBuddyLink handles POST /api/path-buddies/peek (public).

### `func (Handler) JoinBuddyLink`

JoinBuddyLink handles POST /api/path-buddies/join.

### `func (Handler) BuddyProgress`

BuddyProgress handles GET /api/paths/{id}/buddies/progress.

## buddies_db_test.go

### `func testNotifications`

testNotifications builds a notifications service whose email.send job is registered, since reminders and invites
can also email.

### `func TestNextStatus`

only the link owner answers a request

the owner declines, the requester withdraws

### `func TestBuddyLinkConsentAndRevoke`

The join link is reusable and only sends a request: nothing is readable until the owner accepts, notes only after
opting in, a decline or revoke ends access, and switching the link off stops new requests. A stranger reads nothing.

## daily_log.go

### `imports`

The day's study log of a tracked path, stored as the path-linked journal entry of that date.

	GET /api/paths/{id}/daily-log?date=YYYY-MM-DD   (date defaults to today in the user's timezone)
	    -> DailyLog {"date":"YYYY-MM-DD","text":".."}  (text "" when nothing is logged)
	PUT /api/paths/{id}/daily-log                   body DailyLog; empty text removes the day's log
	    -> DailyLog

### `type DailyLog`

DailyLog is one path's study log for one date.

### `func (Handler) logDate`

logDate returns date when set (validated), else today in the user's timezone.

### `func (Handler) GetDailyLog`

GetDailyLog handles GET /api/paths/{id}/daily-log.

### `func (Handler) PutDailyLog`

PutDailyLog handles PUT /api/paths/{id}/daily-log.

## day.go

### `const pauseCompleted, pauseMovedOn, pauseRestarted`

The single place that decides which day of a path a user is on. A day only arrives once the one before it is
done: the stored cursor (user_paths.current_day_offset, started on current_day_since) moves forward as items
are finished, and a day left open simply keeps waiting (a "pause") instead of piling work onto later days.
Reads run advance in memory and never write; the writes that can change the answer (progress, reset, start
date, move on) save the result in their own transaction through syncDayTx.

How a pause ended (path_pauses.how).

### `type dayQuerier`

dayQuerier is the surface the day writes need; pgx.Tx satisfies it.

### `type trackedPath`

trackedPath is one user_paths row with a start date, as stored.

dates at UTC midnight; Since is when day Cur began

0-based day_offset the user is on

### `type dayStat`

dayStat is one day_offset of a path for one user.

items not done or revisit

local date of the latest solved_at among finished items

### `type dayStats`

dayStats are a path's scheduled days; a day_offset with no entry holds no items (a rest day).

highest day_offset, -1 when nothing is scheduled

### `type pauseRow`

pauseRow is one finished (or abandoned) wait on a day, ready to insert into path_pauses.

### `type DayState`

DayState is the evaluated position of one path for one user on one local date.

Cur is past the last scheduled day

Cur's day should have been left by now but still has open items

first day of the wait; only meaningful when Paused

calendar days elapsed since started_on beyond the day reached

waits that ended on the way to Cur, for the writers to log

### `type pathDay`

pathDay is a tracked path with its evaluated state.

### `func dateOf`

dateOf cuts t to its calendar date in t's own location, as a UTC-midnight value comparable with DB dates.

### `func advance`

advance moves the cursor (cur, started on since) forward as far as today allows. While day cur is done, the
next day starts on the later of the day after since and the day after the latest item was finished; it
arrives only once that date is today or past. A day finished after its successor was due is logged as a
completed pause from since+1 up to (excluding) the day after it was finished, which is when the next day starts.

### `func stateOf`

stateOf evaluates a tracked path on the local date today.

### `func (DayState) dueOn`

dueOn is the date item offset falls on for this state, nil for a day already left behind. A paused path's
current day is today and the days after it follow from there.

### `func loadTracked`

loadTracked reads userID's dated paths (system paths or paths of orgID; empty orgID means any org), narrowed
to pathIDs when given, ordered by name. lock takes the rows FOR UPDATE for the writers.

### `func loadDayStats`

loadDayStats reads, per scheduled day of each path, how many items userID still has open and when the
latest one was finished (as a date in loc).

### `func loadDays`

loadDays evaluates every dated path of userID (or just pathIDs) at now, which must be in the user's own
timezone. lock is for writers inside a transaction.

### `func userNow`

userNow is the current time in userID's timezone.

### `func savePauses`

savePauses logs finished pauses; re-running with the same rows adds nothing.

### `func saveCursor`

saveCursor stores where day cur began.

### `func (pathDay) abandonedPause`

abandonedPause is the pause a user leaves on purpose (move on, restart) while paused, or none.

ponytail: the table requires resumed_on > paused_on, so leaving on the very day the pause began is not
logged; it lasted no full day.

### `func syncDayTx`

syncDayTx brings the stored day of the given paths up to date inside the transaction that changed progress,
logging the waits that ended on the way. Safe to repeat.

### `func syncDayTags`

syncDayTags syncs every dated path of userID that holds one of topicTags.

### `func moveOnTx`

moveOnTx leaves the paused day for the next one starting today; the open items stay visible as carried over.
ErrNotPaused when the path is not waiting on a day.

### `func restartTx`

restartTx puts the path back on its first day, logging the wait it abandons. startedOn ("YYYY-MM-DD") also
moves the start date and day one begins then; empty keeps the start date and day one begins today (or the
start date when that is still ahead). ErrNotFound when userID does not track the path.

### `func (Repo) AdvancePath`

AdvancePath moves userID off the day their path is paused on and returns the refreshed plan.

### `type PauseSummary`

PauseSummary is the history of waits a user has had on a path.

### `func (Repo) fillDay`

fillDay sets the caller's start date, day position and pause history on s; untracked leaves them unset.

## day_db_test.go

### `func TestPathPauseLog`

Move on logs moved_on and keeps the open item visible as carried over; syncing twice adds no second row; a
restart while paused logs restarted.

Moving on starts day 2 today, so it is not paused yet and restarting logs nothing. Re-dating the start
back pauses day 1 again (a different wait than the one moved on from); restarting from there logs it, then a repeat sync adds nothing.

### `func TestDayPlanNeedsConfirmation`

A problem solved elsewhere (no sheet confirmed it) is not done on the sheet for the day plan until it is
confirmed there.

## day_test.go

### `func TestAdvance`

days in the single pause row, when wantPauses == 1

## due.go

### `const maxDueRevisions`

maxDueRevisions bounds a due-revision list; the rest surface once these are done.

### `type DueRevision`

DueRevision is a path item whose spaced revision date has arrived.

### `func (Repo) DueRevisions`

DueRevisions lists the caller's path items due for revision at now, oldest first, from paths the caller
tracks; pathID narrows to one path. Items opted out of revision are skipped.

### `func (Repo) TodayPlan`

TodayPlan is TodayAndOverdue over the repo's pool.

### `func (Repo) TrackedPathTitle`

TrackedPathTitle returns the title of a live path userID tracks, or ErrNotFound.

## generate.go

### `const maxGenerationsPerDay`

maxGenerationsPerDay caps how many roadmap generations (create or regenerate)
a user can trigger per day — same cost class and pattern as
interviewprep.maxPlansPerDay (each generation is one AI call).

### `const generateTask`

generateTask is the payload "task" of the shared LLM job handler (jobs/handlers/llm.go).

### `type Service`

Service holds the roadmap flows that span the repo and the job queue: AI generation (async), regenerate
and fork. Generation runs through the shared job queue (handlers.HandlerLLM, task "roadmap_generate")
so a large phases -> milestones -> modules generation never holds an HTTP request open.

### `const generationJobTimeoutMS`

generationJobTimeoutMS bounds one generation job: the AI call (LLM_TIMEOUT) plus catalog matching and the
tree write, which the default 30s job timeout cannot fit.

### `const generationMaxRetries`

generationMaxRetries is 0: a failed attempt has already paid for an AI call and marked the roadmap
failed, so the user retries via Regenerate (which counts against the daily limit) instead.

### `func (Service) startGeneration`

startGeneration is the one path into a generation. In a single transaction, under a per-user advisory
lock, it checks the daily cap and runs prepare (which inserts or flips the roadmap to generating and
returns its id and org); it commits, and only then enqueues the job, so no pooled connection is held
across the queue's own pool calls. The lock is try-only (a waiting request would pin a connection the
holder may need). A roadmap that is generating without a job yet counts toward the cap (see
CountRecentGenerations), which keeps the cap sound across the commit-then-enqueue window.

don't leave the shell spinning forever

### `func (Service) Generate`

Generate validates the goal, inserts a roadmap shell (status generating) and enqueues async generation.

### `func (Service) Regenerate`

Regenerate re-runs generation into the same roadmap, replacing its tree once the job finishes.
ErrAlreadyGenerating if a generation is in flight; ErrNotFound unless userID owns the roadmap.
The job is scoped to the roadmap's own org, which the handler checks against the roadmap.

### `func (Service) Fork`

Fork copies a list userID can view into a new list they own (ForkList), or else a public roadmap into
a brand-new roadmap owned by userID, active immediately (no AI
call — the content already exists). Resource links are re-matched against the caller's own org scope
rather than copied verbatim (see RematchForOrg) so a fork never points at content the new owner's
org can't see; progress is never copied (every item gets its own rm:<id> topic_tag).

### `func defaultTitle`

Cap the whole title at 60 runes: 59 of goal plus the ellipsis.
(Cutting at 60 and appending "…" yields 61 with zero shortening
for a 61-rune goal.) Rune-wise, so a multibyte tail is never split.

## generate_db_test.go

### `func TestGenerateDailyLimit`

The daily cap holds under the advisory lock: once the user has maxGenerationsPerDay jobs, Generate
refuses and leaves no roadmap shell behind.

### `func TestGenerateParallelRespectsLimit`

Parallel requests from one user never get past the cap (extra ones lose the lock or hit the limit).

### `func TestRegenerateUsesRoadmapOrg`

Regenerate scopes the job to the roadmap's own org, not the caller's current one.

### `func TestFailStaleGenerating`

The sweep fails only roadmaps stuck in generating past the cutoff whose job is no longer live: a stale
roadmap with a queued/running job is still waiting its turn and must be kept.

## generate_test.go

### `func TestParseGeneratedSanitizes`

The AI-output sanitization ladder runs before anything touches the catalog tables; a nil org skips matching,
so this needs no DB.

duplicate phase titles stay distinct group_meta keys, and "/" never appears inside a key part

### `func TestTruncateKeepsRunes`

2 bytes each: cutting at 3 would split the second rune

### `func TestValidateGenerateRequest`

"" = valid

### `func TestParseGeneratedCapsItemsAndDescriptions`

AI output is capped so one runaway response can't bloat the tree or fan out into thousands of lookups.

### `func TestGenerationBusyIsConflict`

A concurrent generation start is retryable, so it must map to 409 with a message, not a 500.

## groups.go

### `var ErrGroupExists`

ErrGroupExists: renaming a phase or milestone to a name a sibling already has.

### `const maxGroupSpan`

maxGroupSpan caps estimated_weeks and estimated_hours.

### `type UpdateGroupRequest`

UpdateGroupRequest is the body for PATCH /api/paths/:id/groups: it edits one phase ([phase]) or
milestone ([phase, milestone]). Nil fields stay; "" clears Description, 0 clears a span.

phases only

milestones only

### `func (UpdateGroupRequest) validate`

validate returns the field errors of the request.

### `func (Repo) UpdateGroup`

UpdateGroup renames a phase or milestone and sets its description and span. Renaming moves the group's
items and its group_meta entries (a phase's milestones included) in one transaction. Caller must verify
ownership first.

a phase keeps its milestones (the tail), a milestone is the last level

### `func rekeyGroupMeta`

rekeyGroupMeta moves the entry at from, and every entry below it ("from/..."), to to.

### `func (Handler) UpdateGroup`

UpdateGroup handles PATCH /api/paths/:id/groups.

## groups_test.go

### `func TestUpdateGroupRenamesPhase`

Renaming a phase moves its items and every group_meta key below it; a sibling's name is refused.

items a, b in P1/M1; c in P2/M2

### `func TestUpdatePathRoleAndSkill`

target_role and skill_level set, keep (absent key) and clear ("").

## handler.go

### `type GuestForgetter`

GuestForgetter drops a guest's anonymous community-stats row once they import their progress into an
account (presence.Service).

### `func (Handler) SetGuestForgetter`

SetGuestForgetter wires the presence service; without it an import simply leaves the guest row to expire.

### `const maxDiscoverPageSize`

maxDiscoverPageSize caps the Discover gallery page size.

### `func (Handler) requireOwner`

requireOwner answers 403 (or the domain error) and returns false unless userID owns pathID.

### `func (Handler) ListAnonymousPaths`

ListAnonymousPaths handles GET /api/paths/catalog: the public system lists, no authentication.

### `func (Handler) ListPublicPaths`

ListPublicPaths handles GET /api/paths/public.

### `func (Handler) GetPathItems`

GetPathItems handles GET /api/paths/:slug/items. It is mounted with optional auth (see
RegisterOptionalAuthRoutes): an anonymous caller may only read a path published to Discover or a public system list;
a signed-in caller reads what they track plus published paths (read-only, nothing of the
owner's progress). A path that isn't the caller's and isn't published is 404, never 403.

### `func (Handler) ListUserPaths`

ListUserPaths handles GET /api/user/paths; generated paths carry pace.

### `func (Handler) CreatePath`

CreatePath handles POST /api/paths.

### `func (Handler) GetPathPreview`

GetPathPreview handles GET /api/paths/:slug — minimal metadata for the
share/join flow, visible to any authenticated user.

### `func (Handler) UpdatePath`

UpdatePath handles PATCH /api/paths/:id (name, description; roadmaps also status and is_public).

### `func (Handler) DeletePath`

DeletePath handles DELETE /api/paths/:id.

### `func (Handler) CombinePaths`

CombinePaths handles POST /api/paths/combine.

### `func (Handler) AddItem`

AddItem handles POST /api/paths/:id/items.

### `const maxItemTitleLen, maxItemCueLen, maxItemCategoryLen, ...`

Item field limits; the frontend mirrors them in PATH_ITEM_LIMITS.

### `func ValidateItemFields`

ValidateItemFields is the one check for the fields AddItem and UpdateItem share (the HTTP handlers and the
MCP tools), run before any DB call.
A nil argument is "not being set" (title is nil on a partial update); it returns field -> message.

### `func ValidateAddItem`

ValidateAddItem checks every field of a new item (HTTP handler and MCP bulk add); it returns field -> message.

### `func ValidateUpdateItem`

ValidateUpdateItem checks the fields an item update sets (HTTP handler and MCP bulk update); it returns field -> message.

### `func validateItemPlacement`

validateItemPlacement adds to fields the errors of an item's type and group (phase, milestone).

### `func (Handler) SetStart`

SetStart handles PATCH /api/paths/:id/start — the caller's own start date; 404 when they don't track the path.

### `func (Handler) AdvancePath`

AdvancePath handles POST /api/paths/:id/advance — the caller leaves the day their path is paused on and gets
the refreshed plan; 409 when the path is not paused, 404 when they don't track it.

### `func (Handler) UpdateItem`

UpdateItem handles PATCH /api/paths/:id/items/:itemId.

### `func (Handler) DeleteItem`

DeleteItem handles DELETE /api/paths/:id/items/:itemId.

### `func (Handler) Subscribe`

Subscribe handles POST /api/paths/:id/subscribe.

### `func (Handler) Unsubscribe`

Unsubscribe handles DELETE /api/paths/:id/subscribe.

### `func (Handler) ImportExcel`

10MB

ImportExcel handles POST /api/paths/import/excel — a multipart .xlsx
upload. Parses only; nothing is persisted until the client later submits
the path with these rows as custom items.

### `func reviewTarget`

reviewTarget reads the path_id every revision-history endpoint needs to
resolve the schedule, answering 422 when it is missing.

### `func (Handler) RecordReview`

RecordReview handles POST /api/progress/{topic_tag}/reviews — "I revised
this": records a dated revision (default today) of an already-solved
problem and dates the next step per the given path's schedule.

### `func (Handler) UpdateReviewDate`

UpdateReviewDate handles PATCH /api/progress/{topic_tag}/reviews/{review_no}
— correct the date of one revision already made.

### `func (Handler) UndoLastReview`

UndoLastReview handles DELETE /api/progress/{topic_tag}/reviews/last?path_id=.

### `func (Handler) ResetReviews`

ResetReviews handles DELETE /api/progress/{topic_tag}/reviews?path_id= —
clears the revision history and restarts the schedule from the solve date.

### `func (Handler) GetPathSettings`

GetPathSettings handles GET /api/paths/settings?path_id=...

### `func (Handler) UpdatePathSettings`

UpdatePathSettings handles PUT /api/paths/settings.

### `const maxProgressNotesBytes`

maxProgressNotesBytes caps a topic note (TipTap JSON).

### `func (Handler) PatchProgress`

PatchProgress handles PATCH /api/progress/{topic_tag} — a partial update of
the caller's progress on one topic (shared by every path that tracks it):
any of status, revision_at, notes, starred, no_revision. Marking "done" without an
explicit revision_at, or switching no_revision off, needs path_id, whose
schedule dates the next revision; revision_at alone reschedules a done/revisit item.

### `type bulkLimits`

bulkLimits caps one bulk request: updates (problems), ops per problem and ops overall.

### `var clickLimits, importLimits`

a few seconds of clicking, never a bulk edit of a whole path

a restored backup: every problem of a sheet in one transaction

### `func validateBulk`

validateBulk checks the shape of a bulk request (each op carries the fields its type needs); the first
problem found is returned as a field-error map, empty when the request is well formed.

### `func (Handler) BulkProgress`

BulkProgress handles POST /api/progress/bulk — many progress changes (status, star, revisions...) to many
problems, applied in order in one transaction. It is what the path page's debounced save sends, so a burst
of clicks costs one request and lands all or nothing.

### `func (Handler) ImportProgress`

ImportProgress handles POST /api/paths/:id/progress/import — a restored backup: the same body as the bulk
endpoint, with limits sized for a whole sheet, applied in one transaction.

### `func (Handler) serveBulk`

serveBulk applies a bulk request under lim; a non-empty pathID overrides the one in the body.

name the problem whose change failed, so the page can tell the user which one

Best effort: the import already succeeded, and the guest row expires on its own if this fails.

### `func (Handler) ResetPathProgress`

ResetPathProgress handles POST /api/paths/:id/progress/reset — resets the caller's progress on this sheet: wipes the problems that
belong to this sheet and hides the shared ones on it only (see Repo.ResetPathProgress).

### `func (Handler) GetPathPreferences`

GetPathPreferences handles GET /api/paths/preferences — the caller's saved view and grouping (null = never chosen).

### `func (Handler) UpdatePathPreferences`

UpdatePathPreferences handles PUT /api/paths/preferences — saves the fields sent, keeps the rest.

### `func (Handler) Generate`

Generate handles POST /api/paths/generate — creates a roadmap shell (status generating) and enqueues the AI job.

### `const maxGoalLen, maxRoleLen, maxFocusAreas, ...`

Generate request limits; the frontend mirrors them in ROADMAP_LIMITS.

### `func validateGenerateRequest`

validateGenerateRequest checks the generate body before any DB or AI call; it returns field -> message.

### `func (Handler) Regenerate`

Regenerate handles POST /api/paths/{id}/regenerate — owner only (404 otherwise), 409 while generating.

### `func (Handler) Replan`

Replan handles POST /api/paths/{id}/replan — re-estimates a behind-schedule roadmap (deterministic, no AI).

### `func (Handler) Fork`

Fork handles POST /api/paths/{id}/fork — copies a viewable list, or a public roadmap, into a new one owned by the caller: 201 for a new copy, 200 when the caller already had one.

### `func (Handler) ListDiscover`

ListDiscover handles GET /api/paths/discover — public, no auth: one page of the published roadmaps gallery.

## handler_db_test.go

### `func TestGetPathItemsAccess`

TestGetPathItemsAccess pins the read rules of GET /api/paths/{slug}/items for roadmaps: anonymous
callers read only published ones, a stranger gets 404 (not 403) on a private one.

## icons.go

### `var pathIcons`

pathIcons is the allow-list of icon names a path or a group may use: Lucide icon names, so the frontend renders
them without any uploaded file. Keep in step with PATH_ICONS in frontend/lib/paths/icons.ts.

### `const maxGroupIcons, maxGroupKey`

a roadmap has a few dozen groups; the cap only stops a runaway request

### `const maxDurationDays`

maxDurationDays caps a path's duration (three years); mirrors paths_duration_days_check.

### `func validateIcons`

validateIcons checks a path icon and a group-key → icon map against the allow-list. The returned map holds the
message per bad field. An empty icon clears it.

## icons_test.go

### `func TestUpdatePathIcons`

Icons persist on the path and in group_meta; "" clears; unrelated group_meta fields survive.

### `func TestBackfillIconsAreAllowed`

Every icon the backfill picks must be one the allow-list (and so the frontend) knows.

### `func TestApplyPathDurations`

A duration written into a title moves to duration_days; titles that merely contain a number are left alone.

## import_excel.go

### `type ImportedItem`

ImportedItem is one row parsed from an uploaded sheet — the client merges
these into its draft list before the path is actually created.

### `var titleHeaders`

titleHeaders and topicHeaders list the accepted header spellings
(case-insensitive) for each column; the first match wins.

### `func ParsePathExcel`

ParsePathExcel reads the first sheet of an uploaded .xlsx and returns one
ImportedItem per non-blank row. Recognized headers: title/question/
problem/name, topic/category, difficulty. Unrecognized columns are
ignored. It does not persist anything.

## import_solved.go

### `type ExternalSolve`

ExternalSolve is a problem solved outside MindForge (a LeetCode import): its topic_tag (the
LeetCode slug, see TopicTag) and, when the source knows it, when it was solved.

### `const importRevisionWindow`

importRevisionWindow: an imported solve this recent enters the default revision schedule from its
real date. Older or undated ones are marked "no revision needed", so linking an account with
hundreds of solves never floods the revision queue with overdue problems; the user switches
revision on per problem from the revision panel.

### `func MarkSolved`

MarkSolved marks each topic done for userID inside tx, but only where the user has no progress or
it is still "todo": an import never downgrades, re-dates or resets progress the user made here.
Returns how many topics it newly marked.

ON CONFLICT cannot touch the same row twice in one statement

## import_solved_db_test.go

### `func TestMarkSolved`

TestMarkSolved: an import marks new and todo topics done (a recent dated solve on the default
schedule, an old or undated one as "no revision needed") and never touches progress made here.

duplicate: first copy wins

untouched: still the user's own revision date

## matcher.go

### `const matchThreshold`

matchThreshold is the minimum pg_trgm similarity score for a catalog match
to be trusted. Below this, the item is left unmatched rather than linked
to a plausibly-wrong resource — an unmatched checklist item is harmless, a
wrong link sends the learner to the wrong content.

### `type itemDraft`

itemDraft is one roadmap item before it is persisted: the AI never supplies ids, order or resource
links — those are assigned server-side.

DayOffset is the planned day, 0-based; nil when the item has no day.

### `type roadmapTree`

roadmapTree is a roadmap's content: items in display order plus the metadata of the two grouping levels.

Title is the AI's name for the path; empty when the source has none (a fork keeps its own name).

### `type generatedRoadmap`

─── AI generation response shape ──────────────────────────────────────────
Mirrors ai.RoadmapSystemPrompt's required JSON exactly.

### `type generatedModule`

Day is the 1-based planned day; 0 or absent = no day.

### `func groupKey`

groupKey is the key of a group in Path.GroupMeta: its path joined with "/".

### `func groupTitle`

groupTitle makes a phase / milestone title safe as a group_meta key part: no "/" and unique among
its siblings (a repeated title gets " (2)", " (3)"...).

### `const maxGeneratedItems, maxGeneratedDescLen, maxGeneratedTitleLen`

Caps on AI output: a runaway response must not bloat the stored tree or fan out into thousands of
catalog lookups (linkResources queries once per item).

### `var ErrGeneratedInvalid`

ErrGeneratedInvalid marks an AI response that is unusable as a roadmap (bad JSON, no phases or modules),
as opposed to an infrastructure failure while matching it, so callers can word the failure differently.

### `func optDesc`

optDesc is optText capped at maxGeneratedDescLen.

### `func dayOffsetOf`

dayOffsetOf turns the AI's 1-based day into a 0-based day_offset; out of range (or absent) means no day.

### `func ParseAndMatchGenerated`

ParseAndMatchGenerated unmarshals the AI's JSON roadmap response, validates
it, and resolves every item against the real content catalog. Returns the
fully ordered tree ready for Repo.ReplaceTree. Used by the async job handler
(jobs/handlers/llm.go) after the AI call completes. A nil orgID (or nil pool) skips catalog matching.

### `func RematchForOrg`

RematchForOrg re-resolves every item of t against orgID's own visibility
scope, discarding whatever resource links the source tree had. Used when
forking a public roadmap: courses/labs/questions are org-scoped catalogs, so
a resource_id that was visible to the original creator's org may not exist or
be visible to the forking user's org — carrying it over verbatim would risk
linking to content the new user can't access. Re-matching by title against
the new org is the same trusted path generation already uses, just re-run
with a different scope.

### `func linkResources`

linkResources resolves each item against real MindForge content (courses,
labs, coding questions) when its item_type has a catalog to check and the
roadmap has an org context to scope visibility by. Items with no confident
match, or no org context, stay unlinked — the AI is never allowed to supply
a resource itself (see RoadmapSystemPrompt).

### `func matchOne`

project, reading, quiz — no catalog to match against.

### `func truncate`

truncate cuts s to at most max bytes without splitting a multibyte character.

## models.go

### `type Path`

Path is a curated problem list — either system-seeded (Striver's A2Z,
NeetCode 150, Blind 75, Grind 169) or created by a user.

ItemCount, SolvedCount and Topics are only populated by the listing queries and by GetPathItems
on a roadmap — zero-value elsewhere. SolvedCount is the caller's done items.

Status is one of the Status* constants. The goal fields below are set together on a path generated from a
goal (see Generated) and nil on a hand-made one. IsPublic opts any path into the Discover gallery.

allow-listed icon name; nil = the default for the path

DurationDays is how long the path takes; a roadmap without one reports timeframe_weeks * 7. Nil = open ended.

Schedule status, computed per response by applyPace (active roadmaps with a timeframe only).

StartedOn ("YYYY-MM-DD") is the caller's own start date for this path; due_on of each item counts from it.

CurrentDay (1-based) is the day the caller is on; day arrival is progress-based, see day.go. PausedSince
("YYYY-MM-DD") is set while that day is waiting on open items, DaysBehind counts calendar days elapsed
since started_on beyond it, PauseSummary is the history of waits. All unset for a path the caller doesn't track.

RemindTime ("HH:MM", the caller's local time) is their opt-in daily reminder for this path.

### `type GroupMeta`

GroupMeta describes one grouping level of a roadmap, keyed in Path.GroupMeta by the group path joined with "/".

phases (level 1)

milestones (level 2)

allow-listed icon name

### `func (Path) Generated`

Generated reports whether the path was built from a goal (by the AI or from a template), as opposed to hand-made.

### `type GenerateRequest`

GenerateRequest is the body for POST /api/paths/generate.

### `type UserPathSummary`

UserPathSummary is one row in the current user's path tab bar — a Path
plus the role that put it there and how many of its items the user has
marked done, for a per-path progress indicator.

"owner" | "subscriber"

### `type PathPreview`

PathPreview is the minimal metadata shown on the share/join page before a
user decides to subscribe — visible to any authenticated user regardless
of ownership, unlike GetPathItems which enforces real access.

### `type UpdatePathRequest`

UpdatePathRequest is the body for PATCH /api/paths/:id. Nil fields are
left unchanged. Status (active | archived) and IsPublic apply to roadmaps only.

Icon sets the path's icon ("" clears it). GroupIcons maps a group key (see GroupMeta) to an icon name
("" clears); groups not listed keep theirs.

DurationDays sets the duration in days (0 clears it).

TargetRole and SkillLevel describe who the path is for ("" clears).

### `type PathItem`

PathItem is one problem within a path, joined with the requesting user's
cross-path progress for its topic_tag.

free-form per-item JSON (e.g. {"day": 3}); only ListItemsWithProgress fills it

"todo" | "done" | "revisit"

revisions done since last freshly marked done (= len(Reviews))

date of each revision done, oldest first; only ListItemsWithProgress and the progress endpoints fill it

opaque TipTap JSON, same shape as wiki_pages.content

per-user bookmark, independent of status

the user opted this solved problem out of revising: it never comes due

done on another sheet the user tracks but not confirmed here: shown unticked until they mark it done here

Roadmap items (zero on a plain path). GroupPath is [] / [phase] / [phase, milestone]. ResourceTitle and
ResourceSlug are resolved from the catalog at read time, never persisted.

Schedule (user-authored lists): the item falls DayOffset days after the path's start date. DueOn
("YYYY-MM-DD") is that date for the requesting user, nil when either is unset.

### `type CreatePathRequest`

CreatePathRequest is the body for POST /api/paths.

DurationDays is optional; 0 or absent means open ended.

ForceNew creates the path even when one the caller owns has a near-identical title (see CreatePathUnique).

### `type CombinePathsRequest`

CombinePathsRequest is the body for POST /api/paths/combine. The new
path's items are the union of every listed path's items, deduped by
topic_tag (first occurrence, in PathIDs order, wins), minus anything in
ExcludeTopicTags. A single path ID is allowed — that clones one path
with specific problems left out.

### `type AddItemRequest`

AddItemRequest is the body for POST /api/paths/:id/items.

free text stored in metadata.skill; any language, never an enum

GroupPath is [], [phase] or [phase, milestone]; nil puts the item outside any group.

### `const MaxBatchItems`

MaxBatchItems caps how many items one bulk add, update or delete touches.

### `type ItemUpdate`

ItemUpdate is one entry of a bulk item update: the item and the fields to change.

### `type UpdateItemRequest`

UpdateItemRequest is the body for PATCH /api/paths/:id/items/:itemId.
Nil fields are left unchanged. DayOffset, CueText and EstimatedMinutes are Patches: an absent key
leaves the column alone, an explicit null clears it (ExternalURL and CueText "" clear too).

roadmap items only

GroupPath is [], [phase] or [phase, milestone]; nil leaves the item's group alone.

### `type SetStartRequest`

SetStartRequest is the body for PATCH /api/paths/:id/start.

YYYY-MM-DD

### `type ProgressPatchRequest`

ProgressPatchRequest is the body for PATCH /api/progress/{topic_tag}; every
field is optional. PathID picks the growth scheme when Status is "done".

true = no revision needed; false resumes the schedule (needs path_id)

### `type RecordReviewRequest`

RecordReviewRequest is the body for POST /api/progress/{topic_tag}/reviews —
"I revised this". PathID selects whose revision schedule applies;
ReviewedAt defaults to now and may be a past date.

### `type ReviewDateRequest`

ReviewDateRequest is the body for PATCH /api/progress/{topic_tag}/reviews/{review_no}.

### `const OpStatus, OpStarred, OpNoRevision, ...`

The change types of POST /api/progress/bulk; each is applied exactly like its single-change endpoint.

Status: todo | done | revisit

Starred

NoRevision: true = no revision needed, false resumes the schedule

RevisionAt: move the next due date

SolvedAt: change the day the problem was solved

ReviewedAt (optional, default now): one more revision done

ReviewNo + ReviewedAt: change the date of revision ReviewNo

remove the latest revision

remove every revision

### `type ProgressOp`

ProgressOp is one change to one problem's progress; only the fields its Type names are read.

### `type ProgressUpdate`

ProgressUpdate is an ordered list of changes to one problem.

### `type BulkProgressRequest`

BulkProgressRequest is the body for POST /api/progress/bulk: many changes to many problems, applied in
order in one transaction (all or nothing). PathID selects the revision schedule.

GuestID is the caller's old anonymous community-stats id when this request imports their guest progress;
the server drops that id's learner row so they are not counted twice.

### `type ResetProgressResponse`

ResetProgressResponse says how many of the sheet's problems are also on another sheet and stay solved there.

### `type BulkProgressResponse`

BulkProgressResponse carries the resulting progress of every problem the request touched.

### `type UserPathSettings`

UserPathSettings is the current user's revision schedule for one path:
the days to wait after the solve (then after each revision) before the next
revision — for example [1, 3, 5, 7].

### `type UpdatePathSettingsRequest`

UpdatePathSettingsRequest is the body for PUT /api/paths/settings.

### `type PathItemsResponse`

PathItemsResponse is the payload for GET /api/paths/:slug/items.

the caller's revision schedule for this path

### `var validPathViews, validIndexViews, validPathGroupBy`

Values of UserPathPreferences.View and .GroupBy; mirror the user_path_preferences CHECK constraints.

"none", "topic", "difficulty", or "meta:<key>" to group by a path-item metadata key.

### `type UserPathPreferences`

UserPathPreferences is how the user likes to see paths, kept on the account so it follows them across
browsers. A nil field means they never chose; the app's default applies.

"list" | "table"

"none" | "topic" | "difficulty" | "meta:<key>"

IndexView is the layout of the /paths index.

"cards" | "sheet"

ShowBuddies puts buddies' progress on the path page rows.

DismissedNotices are the path-page notices (PathNotices) the user closed.

### `var PathNotices`

PathNotices are the closable notices on path pages; DismissNotice must name one.

### `type UpdatePathPreferencesRequest`

UpdatePathPreferencesRequest is the body for PUT /api/paths/preferences; only the fields sent change.

DismissNotice adds one notice to the closed ones.

## pace.go

### `const BehindThresholdPct, DefaultItemMinutes, MinWeeklyMinutes, ...`

BehindThresholdPct: a roadmap is behind when completion trails the
elapsed share of its timeframe by more than this many percentage points.

DefaultItemMinutes is used for roadmap items without estimated_minutes.

MinWeeklyMinutes floors the observed pace so a stalled learner still
gets a finite plan.

MinTimeframeWeeks / MaxTimeframeWeeks mirror paths_timeframe_weeks_check.

### `var ErrNotBehind, ErrNotActive, ErrNotPaused`

ErrNotPaused: moving on needs a path that is waiting on a day.

### `type Pace`

Pace is the deterministic schedule status of a roadmap (no AI involved).

### `func ComputePace`

ComputePace compares completion with the elapsed share of the timeframe.
A roadmap with no items, no timeframe, or every item done is never behind.

### `func (Path) applyPace`

applyPace fills the schedule fields from ItemCount / SolvedCount; only active generated paths with a timeframe get them.

### `func ReplanWeeks`

ReplanWeeks returns the new total timeframe: weeks already elapsed (ceil,
at least 1) plus the weeks the remaining minutes need at the observed pace
(completed minutes per elapsed week, floored at MinWeeklyMinutes), clamped
to the DB range. It also returns the weeks left from now.

### `func distributeWeeks`

distributeWeeks splits weeks across phases proportionally to their remaining
minutes (nil for phases with no remaining work); each open phase gets >= 1.

## pace_test.go

### `func TestReplanWeeks`

120/wk -> 10 wks left

floor 120/wk -> 5

ceil(2.2)=3, pace 600/2.2=272 -> 3

## patch.go

### `type Patch`

Patch is a PATCH-body field that tells "key absent" (Set=false, leave unchanged) from
"explicit null" (Set=true, Value=nil, clear) and "value" (Set=true, Value!=nil).

### `func (Patch) UnmarshalJSON`

UnmarshalJSON runs only when the key is present, so Set is true for both null and a value.

### `func (Patch) Clear`

Clear reports whether the field was explicitly sent as null.

## presence.go

### `const PresenceKind`

PresenceKind is the presence kind name for paths; a subject's ref is the path slug.

### `type presenceKind`

presenceKind plugs public paths into presence: "public" is exactly what an anonymous reader can already
open (publicPathSQL), so stats and the public MCP never expose more than the page does.

### `func NewPresenceKind`

NewPresenceKind returns the presence.Kind for public paths.

### `const catalogLimit`

catalogLimit bounds the public catalog handed to an AI client.

### `func (presenceKind) Detail`

Detail returns a public path (roadmap or system list) with its items, text cleaned for use as model input: item text is
user-authored.

a list's section is its category; a roadmap's is its group path

### `func (presenceKind) UserProgress`

UserProgress counts, per signed-in user with at least one item of the path done, how many and when the
latest was finished.

### `func NewPresenceService`

NewPresenceService builds the presence service with the paths kind registered; the server's HTTP router and
its job runner each build one over the same pool and Redis.

## presence_db_test.go

### `func TestPresencePublicSystemLists`

The public predicate admits a published list, system or user-made, and not an unpublished one; a list's items come back in order with their category as the group.

## progress_db_test.go

### `func TestPatchProgressAppliesAllFields`

TestPatchProgressAppliesAllFields: one PATCH sets status, notes and the star
together; revision_at alone then reschedules the done item.

### `func TestPatchProgressBatchIsAtomic`

TestPatchProgressBatchIsAtomic: a bad entry (no-revision toggle on an untouched topic) rolls back
the entries before it.

### `func TestResetPathProgress`

TestResetPathProgress: a reset wipes status, revisions and stars on the sheet's own problems, only drops this
sheet's confirmation of the ones shared with another sheet (which keeps them and its own confirmation), keeps
notes, and refuses a sheet the user does not track.

confirming it again on the reset sheet shows it there

### `func TestPerSheetConfirmation`

TestPerSheetConfirmation: progress is shared, but a sheet counts a problem as done only once it was confirmed
there. A completion with no sheet shows as solved elsewhere, confirming it is idempotent and keeps the shared row,
and un-ticking removes only that sheet's confirmation.

confirming twice is a no-op the second time

### `func TestRestoreProgress`

TestRestoreProgress: a GetProgress snapshot taken before a status change puts status,
solve date and every dated revision back; a nil snapshot clears to "todo" but keeps notes.

### `func TestRestorePath`

TestRestorePath: a deleted plain path comes back from its snapshot with the same
item ids and every subscriber's custom revision schedule.

## reminders.go

### `const remindTimeLayout, NotifTypePathReminder, pathReminderTitleFmt, ...`

NotifTypePathReminder is the notifications.type of a daily path reminder.

pathReminderPausedTitleFmt replaces the title while the path waits on its day: no pressure, no count.

pathReminderPauseDays is how many paused days end the reminders; the path stays put until the user returns.

PrefPathReminder is the user_profiles.notifications key that switches path reminders (in-app and email) off.

### `type SetRemindRequest`

SetRemindRequest is the body for PATCH /api/paths/:id/remind; null clears the reminder.

HH:MM, the user's local time

### `func ValidRemindTime`

ValidRemindTime reports whether s is a zero-padded 24-hour HH:MM.

### `func (Repo) RemindTime`

RemindTime returns userID's reminder time ("HH:MM") for pathID, nil when unset or they don't track it.

### `func (Repo) SetRemindTime`

SetRemindTime sets (or, with nil, clears) userID's own reminder time for pathID; ErrNotFound when they don't track it.

### `func (Handler) SetRemind`

SetRemind handles PATCH /api/paths/:id/remind — the caller's own reminder time; 404 when they don't track the path.

### `type Reminders`

Reminders sends the daily path reminders.

unsubscribeLink returns the one-click opt-out URL for a user's path reminder emails.

### `func NewReminders`

NewReminders constructs Reminders; unsubscribeLink builds the signed opt-out URL put in the email's footer
and List-Unsubscribe headers.

### `func (Reminders) reminderCandidates`

reminderCandidates lists every tracked path with a start date and a reminder time whose owner has not
switched path reminders off (user_profiles.notifications.path_reminder = false; absent = on); the org is
the path's, else the user's first active one (notifications need an org).

### `func reminderBody`

reminderBody lists today's open item titles with their cues and, unless the path is paused, how many earlier ones carried over.

### `func (Reminders) Run`

Run sends one reminder per user path whose chosen hour is the current local hour and that still has open
due items. The unique (user, dedupe key) makes a repeated pass the same day a no-op.
ponytail: matched on the hour, so a 08:30 choice fires at the 08:00 tick; add a sub-hour cron if that matters.

### `func pauseTooLong`

pauseTooLong reports whether the path has waited on its day for pathReminderPauseDays or more by local.

## reminders_db_test.go

### `func TestPathReminders`

Only the chosen local hour fires; an unfinished day pauses the path with calm copy and no carried count; a second
pass the same day, a pass with everything done and a pause of pathReminderPauseDays send nothing more.

## replan.go

### `func (Repo) Replan`

Replan re-estimates a behind-schedule roadmap without any AI call: it sets
timeframe_weeks (see ReplanWeeks) and redistributes each unfinished phase's
estimated_weeks in group_meta, all in one transaction. Items and progress
are left untouched. A second call right after returns ErrNotBehind because
the new timeframe is on pace. ErrNotFound unless userID owns the roadmap,
ErrNotActive unless it is active.

in order of first appearance

## repo.go

### `var ErrNotFound, ErrGeneratedPath, ErrNotReady`

ErrNotFound is returned when a path or item does not exist, or the
requesting user does not have the access needed to see or modify it.

ErrGeneratedPath: the operation (combine) is not available for a path generated from a goal.

ErrNotReady: the path is still generating or failed, so it can't be archived or reactivated.

### `const pathColumnsTpl`

pathColumnsTpl lists every paths column Path carries; {a} is the table alias prefix.

### `func (Path) dest`

dest is the scan target list matching pathColumnsTpl.

### `func (Path) normalize`

normalize makes the JSON collections non-null.

### `const itemColumnsTpl`

itemColumnsTpl lists the path_items columns every PathItem read carries (progress joins add their own).

### `func (Repo) ListPublicPaths`

ListPublicPaths returns every system-seeded path, ordered by name — the
catalogue a user can "start with".

### `func (Repo) ListAnonymousPaths`

ListAnonymousPaths returns the system lists anyone may open without signing in (publicPathSQL), for the
signed-out /paths catalogue.

### `func (Repo) listSystemPaths`

listSystemPaths lists system lists matching where (a predicate on alias s, constant SQL), by name.

### `func (Repo) GetPathBySlug`

GetPathBySlug returns a path (or roadmap) by slug; a soft-deleted roadmap is ErrNotFound. It does
not check visibility — callers do.

### `func (Repo) GetPath`

GetPath returns a path by id with the caller's item and solved counts and, for an active roadmap, its
pace. It does not check visibility — callers do.

### `const doneOnSheetSQL, solvedElsewhereSQL`

Per-sheet confirmation: progress is shared by every sheet listing a problem (user_problem_progress, alias upp),
but a sheet counts it as done only once the user confirmed it there (path_item_acks, alias pia). Solved without
a confirmation is "solved elsewhere". Every query reading "done" for a sheet uses these three; they need the
aliases si (path_items) and upp.

doneOnSheetSQL is true when the problem is done and confirmed on the sheet; never NULL.

solvedElsewhereSQL is true when the problem is done but not confirmed on the sheet; never NULL.

### `func ackJoinSQL`

ackJoinSQL joins userArg's (a query placeholder such as "$1") confirmation of si's problem on its own sheet as pia.

### `func (Repo) fillProgress`

fillProgress sets ItemCount and SolvedCount (userID's done items; "" = nobody's) and the roadmap pace.

### `func (Repo) SetStartedOn`

SetStartedOn changes userID's own start date for pathID; ErrNotFound when they don't track it. Only
their user_paths row changes, so other members' due dates are unaffected.

### `func localToday`

localToday is userID's current date in their timezone ("YYYY-MM-DD"; UTC when none is saved).

### `func nullable`

nullable turns "" into SQL NULL, for an optional user id compared against a uuid column.

### `const publicPathSQL`

publicPathSQL is the single "anyone may read this, signed in or not" rule for a path aliased s: opted in
with is_public and finished generating. Presence (stats, guest pings, public MCP), the anonymous items
read, Discover and canViewSQL all use it.

### `const canViewSQL`

canViewSQL is the single visibility rule for a path aliased s, with the
viewer's user id at placeholder $%d: system paths are public; otherwise the
viewer must already own/subscribe, or share an active org with the path's
creator (org-scoped sharing), or the path is published. Everything else is treated as not found.

### `func (Repo) GetPathPreview`

GetPathPreview returns a path's shareable metadata by slug, plus whether
userID already has a user_paths row for it — visible regardless of
ownership so a recipient of a share link can see what they're about to
join before GetPathItems (which enforces real access) would let them in.

### `func (Repo) UpdatePath`

UpdatePath applies a partial update: name, description, Status (active | archived) and IsPublic
(ErrNotReady while the path is generating or failed). Reactivating a path whose items are all done
re-derives it as completed. Caller must verify ownership first. Nil fields are left unchanged.

"" clears the icon: NULLIF turns it back into NULL, COALESCE keeps it when the field is not sent.

An un-archived path is stored as active; syncPathStatus then derives completed from its items.

### `func (Repo) DeletePath`

DeletePath softly deletes a path the caller owns: hidden everywhere, rows kept. The is_system guard is
defense-in-depth: IsOwner should already have rejected system paths, since they have no owner row.

### `type PathSnapshot`

PathSnapshot is a path's own row plus every path_items and user_paths row under it, as jsonb —
enough for RestorePath to put a deleted path back with its ids, so progress keyed by topic_tag
and every subscriber's revision schedule line up again.

### `func (Repo) SnapshotPath`

SnapshotPath captures pathID for a later RestorePath. ErrNotFound for a missing or deleted path.

### `func (Repo) RestorePath`

RestorePath puts a SnapshotPath capture back in one transaction, replacing what DeletePath left
(the hidden row). user_paths rows of since-deleted users are skipped.

### `func (Repo) IsSubscribed`

IsSubscribed reports whether userID has a user_paths row (owner or subscriber) for pathID.

### `func (Repo) UserHasAccess`

UserHasAccess reports whether userID ("" = anonymous) may read a path's items: the path is
system-seeded (public preview), the user owns/subscribes to it, or it is a
path published to Discover (read-only).

### `func (Repo) IsOwner`

IsOwner reports whether userID owns pathID (a deleted path has no owner).

### `func (Repo) ListItemsWithProgress`

ListItemsWithProgress returns every item in a path, joined with userID's
progress for each item's topic_tag (defaulting to "todo" if never touched;
userID "" = anonymous, all todo). Roadmap items carry their linked
resource's current title/slug; a caller who doesn't own the path only sees
published catalog titles.

### `func (Repo) NextTasks`

NextTasks returns, across every path userID tracks, the items worth
surfacing in a revision digest: anything with a revision_at due within the
next day (the existing SM-2-like growth scheme already maintained by
the revision schedule in revision.go — see docs/paths.md), plus the next
lowest-order_index 'todo' item per path (an active roadmap counts as a path) so a student
always has a next concrete task even on a path with nothing due yet. No new
spaced-repetition math — this is a filtered read over the same join
ListItemsWithProgress already uses. Ordered soonest-due first, capped at
limit total across all paths.

### `func (Repo) CreatePath`

CreatePath inserts a new path and registers the creator as its owner in a
single transaction.

### `func (Repo) CombinePaths`

CombinePaths creates a new owned path whose items are the union of every
source path's items, deduped by topic_tag (first occurrence — in PathIDs
order, then by each source's own order_index — wins). Caller must verify
access to every source path first. Generated paths can't be combined (ErrGeneratedPath).
See docs/paths.md "Combine".

### `func (Repo) ForkList`

ForkList copies a list userID can view (canViewSQL) into a new list they own: same name, description,
category, icon, duration and items (title, category, difficulty, url, description, minutes, day offset, cue),
each item under a fresh id-as-topic_tag so no progress carries over. The copy starts today in the
caller's timezone. created is false when the caller already had a copy (returned as is). ErrNotFound when
the source is not a visible hand-made list. One transaction.

Serialise this user's forks of this list so the lookup below and the insert are one step: two parallel
forks cannot both miss and create two copies.

Idempotent: forking again returns the copy the caller already has, but only while the source is still
visible to them, and only a fork (forked_from) counts, never a combine of the one list.

### `func (Repo) AddItem`

AddItem inserts a new item into a path (a generated path flips to mode 'defined'). An empty topicTag makes the tag the item's own id, so the same title in two lists never
shares progress. Caller must verify ownership first.

### `func (Repo) AddItems`

AddItems inserts reqs at the end of the path in order, all or none (one transaction).

### `func (Repo) RestoreItems`

RestoreItems re-adds deleted items at the end of the path, in order and under their original topic_tag so tag-keyed
progress and notes reattach; all or none. ponytail: metadata.skill is not restored.

### `func (Repo) inItemTx`

inItemTx runs fn in a transaction that also flips the path to mode 'defined', then commits.

### `func markDefined`

markDefined flips a generated path to mode 'defined' once its owner edits it by hand (a no-op for a hand-made path).

### `func (Repo) UpdateItem`

UpdateItem applies a partial update to an item. Editing an item of a generated path
flips it to mode 'defined'. Caller must verify ownership first. Nil fields in req are left unchanged.

### `func (Repo) UpdateItems`

UpdateItems applies every update, all or none (one transaction); an unknown item id fails the whole batch.

### `func (Repo) DeleteItem`

DeleteItem removes an item from a path, drops its progress when the item's tag is its own, flips a generated
path to mode 'defined' and re-derives the path's completion. Caller must verify ownership first.

### `func (Repo) DeleteItems`

DeleteItems removes every item, all or none (one transaction); an unknown item id fails the whole batch.
Caller must verify ownership first.

### `func deleteItemTx`

deleteItemTx deletes one item and returns the path owner's id.

item ids are uuids; a malformed one is simply not found (and must not reach the uuid-typed comparison)

A generated item's topic_tag (rm:<id>) is unique to it, and so is an item authored here (tagged by its own id). Either way the
progress (and revisions, by cascade) of every user goes with it. A list item with a shared catalog tag
(combined or seeded) keeps its progress, which other lists still use.
The MCP delete_path_items revert re-adds the item under its old tag, so it comes back without that progress.

### `func (Repo) ListUserPaths`

ListUserPaths returns every path the user owns or subscribes to, in the order they were added.

### `var subscribeSQL`

subscribeSQL tracks a viewable path for $1 ($2 = path id, $3 = start date); shared with buddy accept.

### `func (Repo) Subscribe`

Subscribe pins a path (typically a system path) as one the user tracks.
Returns ErrNotFound when the path does not exist or is not visible to the
user (see canViewSQL), so a leaked id/slug grants nothing across orgs.

### `func (Repo) Unsubscribe`

Unsubscribe stops tracking a path the user subscribes to (does not affect
paths the user owns).

### `func (Repo) UpsertNotes`

UpsertNotes sets the free-form note for a topic_tag, independent of status —
autosaved from the path tracker's note editor without disturbing solved
state. Creates a "todo" progress row if the user has never touched status.

### `func (Repo) SetStarred`

SetStarred sets the per-user bookmark flag for a topic_tag, independent of
status — same shape as UpsertNotes. Creates a "todo" progress row if the
user has never touched status.

### `type rowQuerier`

rowQuerier is satisfied by both *pgxpool.Pool and pgx.Tx.

### `func (Repo) GetPathPreferences`

GetPathPreferences returns the user's saved path view preferences; both fields nil when never saved.

### `func (Repo) UpsertPathPreferences`

UpsertPathPreferences saves the fields that are non-nil and leaves the others as they were;
dismissNotice, when set, is added to the closed notices.

### `func mergeGroupIcons`

mergeGroupIcons returns meta with each group's icon set from icons ("" clears it); other fields and groups stay.

## repo_db_test.go

### `func TestPathVisibility`

TestPathVisibility pins TEN-17: a non-system path is subscribable and
previewable only by users sharing an active org with its creator.

## revision.go

### `var ErrScheduleComplete, ErrReviewDate, ErrNoRevision`

ErrScheduleComplete: every step of the path's revision schedule is already done.

ErrReviewDate: a revision date in the future, or out of order with its neighbours.

ErrNoRevision: the user marked this problem "no revision needed", so it can't be revised.

### `const progressSelect`

progressSelect loads one progress row with its dated revisions ($1 user, $2 topic_tag).

### `func loadSheetProgress`

loadSheetProgress is loadProgress as pathID's sheet shows it: a problem done but not confirmed there comes back
as solved elsewhere (see ListItemsWithProgress), so a write on one sheet never ticks it on another. Without a
sheet it is loadProgress.

### `func (Repo) GetProgress`

GetProgress returns userID's progress on topicTag with its revision dates; ErrNotFound when never touched.

### `func (Repo) RestoreProgress`

RestoreProgress puts topicTag's status and revision history back to a GetProgress snapshot
(before nil: never touched, so back to a cleared "todo"). Notes and the bookmark are left as
they are — they have their own setters.

### `func (Repo) GetPathSettings`

GetPathSettings returns the user's revision schedule for one path,
defaulting to DefaultRevisionIntervals when they never customised it.

no sheet (lab, lesson, import): the default schedule

### `func (Repo) UpsertPathSettings`

UpsertPathSettings sets the user's revision schedule for one path and
re-dates the next revision of every solved problem in it. The caller must
already track the path (owner or subscriber).

### `func recomputeDue`

recomputeDue re-dates the next revision of a solved problem from its latest
milestone (last revision, else the solve) and the schedule; a no-op for any
problem that is not "done". NULL once every step is done, or when the user marked it "no revision needed".

### `func applyStatus`

applyStatus moves a topic to status, keeping the revision history coherent:
  - "todo"    only drops the next due date: solved_at, the revisions and "no revision needed" are kept,
    so a mistaken un-check loses nothing (clear the history with the reset endpoints)
  - "done"    for a problem never solved starts a fresh schedule: solved_at = now,
    no revisions, due = the first step; otherwise (from "revisit", or from "todo" after an
    un-check) it resumes the schedule from the latest milestone. revisionAt, when set, overrides the due date.
  - "revisit" is due now and keeps the history

pathID, when set, is the sheet the change is made on, and the sheet's own confirmation moves with it
(path_item_acks, see doneOnSheetSQL): "done" and "revisit" confirm the problem there, and "todo" removes only
that sheet's confirmation. While another sheet still holds a confirmation the shared row stays as it is, so that
sheet keeps the problem done; once none does, "todo" is applied to the shared row as above. Confirming a problem
that is already "done" (solved elsewhere, or ticked again) only adds the confirmation. Without pathID no
confirmation is written, and "todo" clears all of them.

intervals is only read for "done" without a revisionAt override.

a problem solved before keeps its history through "todo"; only a never-solved one starts fresh

### `func confirm`

confirm marks the problem as done on pathID's sheet; a no-op without a sheet, when already confirmed, or when
the sheet does not list the problem.

### `func unconfirm`

unconfirm drops the confirmation of the problem on pathID's sheet, or on every sheet when there is no sheet.
keep is true when another sheet still holds one, so the shared progress must stay.

### `func (Repo) intervalsFor`

intervalsFor resolves the schedule a patch needs: a "done" transition without
a revisionAt override, or switching "no revision needed" back off. nil when
the patch does not use one.

### `func setNoRevision`

setNoRevision switches "no revision needed" on (no next due date, history kept) or
off (the schedule resumes from the latest milestone; a revisit item is due now).
ErrNotFound unless the problem is solved.

### `func setRevisionAt`

setRevisionAt moves the next due date of a solved (done or revisit) problem; ErrNotFound otherwise.

### `func (Repo) UpsertProgress`

UpsertProgress sets the status for a topic_tag (see applyStatus). pathID
picks the revision schedule that dates the first revision when status is
"done" and revisionAt is nil.

### `type ProgressPatch`

ProgressPatch is a partial update of the caller's progress on one topic.
RevisionAt with Status "done" overrides the computed first due date; without
a Status it reschedules an already-done/revisit item. PathID picks the
schedule when Status is "done" (RevisionAt nil) or NoRevision is false. It is also the sheet the status change is
confirmed on (see applyStatus); without it nothing is confirmed.

true = no revision needed; false resumes the schedule (needs PathID)

Review records one dated revision (ReviewedAt nil = now); needs PathID.

### `func (Repo) PatchProgress`

PatchProgress applies every field of p to userID's progress on topicTag in
one transaction and returns the resulting row.

### `type TopicPatch`

TopicPatch is one entry of a PatchProgressBatch.

### `func (Repo) PatchProgressBatch`

PatchProgressBatch applies every patch in one transaction (all or nothing)
and returns the resulting rows in input order.

### `type lockedProgress`

lockedProgress is a progress row held FOR UPDATE with its dated revisions.

### `func (lockedProgress) milestone`

milestone is the date the step after n revisions counts from: the latest
revision, else the solve.

### `func (Repo) inTx`

inTx runs one change inside a transaction with the path's schedule, then returns the problem's
reloaded progress. Every revision-history endpoint goes through it.

### `func (Repo) RecordReview`

RecordReview records one more revision ("I revised this"), dated reviewedAt
(default now), keeps the problem "done" and dates the next step. The date
can't be in the future or before the previous milestone. ErrNotFound for a
"todo" problem, ErrNoRevision when it is marked "no revision needed", ErrScheduleComplete once every step is done.

### `func (Repo) UpdateReviewDate`

UpdateReviewDate changes the date of revision number reviewNo (1-based). It
must stay between the previous milestone and the next revision (or today);
editing the latest revision re-dates the next step.

### `func setSolvedAtTx`

setSolvedAtTx changes the day a solved (done or revisit) problem was solved and re-dates the next revision from it.
The day can't be in the future or after the first revision. ErrNotFound for a problem not solved.

### `func (Repo) UndoLastReview`

UndoLastReview removes the most recent revision and re-dates the next step
from the milestone before it. ErrNotFound when there is none.

### `func (Repo) ResetReviews`

ResetReviews clears every revision of a problem and restarts its schedule
from the solve date. The problem stays solved.

### `type BulkError`

BulkError says which problem's change failed a bulk request; it unwraps to the cause.

### `func (Repo) BulkProgress`

BulkProgress applies every update, in order, in one transaction — all or nothing, so the client's queued
clicks either all land or none do. It returns the resulting progress of each distinct problem touched, in
the order first touched. pathID selects the revision schedule.

### `func applyOp`

applyOp runs one change inside the bulk transaction, exactly as its single-change endpoint would.

### `func (Repo) ResetPathProgress`

ResetPathProgress puts the path's problems back to untouched for userID in one transaction: status todo,
no solve date, revisions or due date, star off. Notes stay. Progress is per problem, not per sheet, so a problem
that is also on another sheet the user tracks keeps its row, and only this sheet's confirmations are removed
(path_item_acks), so other sheets stay as they are; the number of such problems is returned so the caller can
say so.

Restarts the day (logging a pause it abandons) before the wipe, so the pause is judged on the real progress.

Shared problems keep their row; this sheet just loses its confirmations (see doneOnSheetSQL).

## revision_db_test.go

### `func TestRevisionLifecycle`

TestRevisionLifecycle walks one problem through the whole revision feature:
solve → dated revisions → bounds → completion → undo → reset → new schedule → status changes.

no custom schedule yet: the 1, 3, 5, 7 default

solving dates the 1st revision one day out and starts with no revisions

1st revision today: counted, dated, next step is +3d from that date

dates must not be in the future or before the previous milestone

complete the schedule (4 steps); the last one leaves nothing due

undo the last revision: the 4th step (+7d) is due again, counted from revision 3

editing the latest revision re-dates the next step

reset: history cleared, schedule restarts from the solve

a new schedule re-dates the next step of solved problems in the path

only problems that appear in the path are re-dated, so put this one in it

revisit keeps the history and is due now; solving again resumes the schedule

todo (an un-check) keeps the history and only drops the due date; solving again resumes it

### `func TestNoRevision`

TestNoRevision: "no revision needed" keeps the history, removes the due date, blocks new revisions and
is undone by switching it off (the schedule resumes); marking the problem todo and done again keeps it.

a schedule change or an undo must not bring a due date back

switching it back on resumes the schedule from the solve (no revisions left)

todo keeps the flag with the rest of the history

### `func TestBulkProgress`

TestBulkProgress: a burst of changes to several problems lands in one transaction, in order, and a bad
change anywhere leaves nothing behind.

solve two problems, star one, revise the other twice then undo once, all in one request

ops apply in the order given: revisit then done resumes, done then revisit ends up revisit

all or nothing: the second problem's op is invalid (revising an unsolved problem), so the first one's
change must not be saved either

### `func TestPathPreferences`

TestPathPreferences: nothing saved reads as nil, saving one field keeps the other, and a user only sees their own.

A closed notice is added once, keeps the view, and never closes it for someone else.

### `func TestSetSolvedAt`

TestSetSolvedAt: the solve day can be moved to an earlier day, re-dates the next revision from it, can't be in
the future or after the first revision, and needs a solved problem.

## roadmap_db_test.go

### `func seedRoadmap`

seedRoadmap creates an active roadmap of three items (two in phase P1/M1, one in P2/M2) through the same
generate-persist path the job uses: CreateRoadmap shell -> ReplaceTree.

### `func TestRoadmapGeneratePersist`

A retry after the roadmap finished must not overwrite it.

Regenerate: 404 for a stranger, ok for the owner, 409 while generating; failure is recorded.

### `func TestRoadmapCompletionDerivation`

the bulk endpoint (what the UI sends) completes the roadmap...

...and un-doing one reopens it.

deleting the only open item completes it again, and the owner flips the roadmap to 'defined'.

an archived roadmap is left alone, and reactivating a fully done one re-derives completed.

progress is per-item: the stats count shows in the list.

### `func TestRoadmapPublicReadAndFork`

Private: invisible to everyone else, not in Discover, not forkable.

The owner's soft delete hides it everywhere.

### `func TestRoadmapKindGuards`

a generating roadmap can't be archived

a hand-made path is soft-deleted too

### `func TestRoadmapReplan`

4 weeks; a=120min, b=240min, c=60min (default)

2.5 weeks in (of 4) with 1 of 3 items done is behind.

2.5 weeks elapsed (ceil 3), 120 min done -> 120/wk pace floor; 300 min left -> 3 weeks: 6 in total, split 2:1 by remaining minutes.

### `func TestReplaceTreeNamesPath`

The AI names a path only while it still has the placeholder made from the goal; a title the owner typed stays.

## roadmap_repo.go

### `const roadmapTagPrefix`

roadmapTagPrefix starts the topic_tag of every roadmap item: "rm:<item id>", unique per item so a
fork never shares progress with its source.

### `type newRoadmap`

newRoadmap describes a roadmap row to insert (a fresh AI shell or a fork).

### `type execQuerier`

execQuerier is satisfied by pgx.Tx and *pgxpool.Pool.

### `func (Repo) CreateRoadmap`

CreateRoadmap inserts a roadmap, its owner row and, when tree is given (fork), its items and group
metadata — all in one transaction. A roadmap created with a tree is already generated.

### `func createRoadmapTx`

createRoadmapTx is CreateRoadmap's body on a caller-owned transaction (the caller commits).

### `func insertItems`

insertItems writes roadmap items in order; every item gets its own id and the matching rm:<id> topic_tag.

### `const liveGenerationJobSQL`

liveGenerationJobSQL is true for a roadmap aliased p that still has a generation job pending, queued or
running. A generating roadmap with such a job is in progress, not stuck, so nothing may fail it.

### `func CountRecentGenerations`

CountRecentGenerations counts the generation jobs (create + regenerate) the user enqueued in the last
day, on q so the caller can count inside its advisory-lock transaction. A roadmap already flipped to
generating whose job is not enqueued yet (the commit-then-enqueue window) counts as one too, so a
parallel request cannot slip under the cap in that window.

### `func (Repo) SetGenerating`

SetGenerating flips an owned roadmap back to status generating for a regenerate run and returns the
roadmap's own org_id (the job must be scoped to it, not to the caller's current org). ErrNotFound unless
userID owns it (404, never 403); ErrAlreadyGenerating if it is already generating.

### `func setGenerating`

setGenerating is SetGenerating on any querier, so a caller can run it inside its own transaction.

### `func (Repo) FailStaleGenerating`

FailStaleGenerating marks roadmaps stuck in generating since before cutoff as failed (a lost job or a
crashed worker never reports back) and returns how many it fixed. A roadmap whose job is still live is
skipped: a queued job can wait past the cutoff behind a backlog, and failing the roadmap would discard
the paid result. A running job that hangs is the orphan reaper's to kill, which fires the dead hook.

### `func (Repo) ReplaceTree`

ReplaceTree stores a generated tree: in one transaction it flips the roadmap generating -> active, sets
its group metadata and replaces every item (dropping the old items' progress). It reports false and
changes nothing when the roadmap is no longer generating (deleted, or the job already ran), so a job
retry never overwrites a finished roadmap.

The AI names the path only while it still carries the placeholder name made from the goal; a name the
owner typed or edited is never replaced, on regenerate either.

### `func (Repo) MarkFailed`

MarkFailed records a generation failure so the frontend can show it and offer a retry, instead of
leaving the roadmap stuck in 'generating'.

### `func (Repo) MarkFailedIfIdle`

MarkFailedIfIdle is MarkFailed for a dead job's hook: it does nothing while another generation job for the
roadmap is still live (the user regenerated after this one started), since that job owns the outcome.

### `func (Repo) loadPublicRoadmap`

loadPublicRoadmap fetches a published roadmap and its items (as drafts, without resource links) for the
fork flow. ErrNotFound unless the roadmap is public and finished generating.

### `func (Repo) ListDiscover`

ListDiscover returns the Discover gallery: published, finished roadmaps, newest first, one page at a
time. Owner-only fields are blanked.

### `func (Path) redactForReader`

redactForReader drops what only the owner needs, for a roadmap shown to someone else.

### `func syncPathStatus`

syncPathStatus re-derives completed <-> active for the paths (owned by ownerID) whose items match
itemFilter (a predicate on path_items alias si with one argument at $2): completed when every item is
done, active again when one is not. Archived, generating and failed paths are left alone.

### `func syncPathTags`

syncPathTags re-derives completion, and the day the user is on, of the paths that contain the given topic_tags.

### `func (Repo) resolveResources`

resolveResources fills ResourceTitle / ResourceSlug of linked items from the catalog tables, at read
time (never persisted, so they always match the resource's current title). Unless userID owns the
path only published, public catalog entries resolve, so a shared roadmap never reveals private or
draft course and lab titles.

## routes.go

### `const PermUse`

PermUse is the permission code gating the path tracker API and its MCP tools.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the paths API onto the given router, gated on
content.paths — the same permission code the frontend's nav entry and
<AccessGate> already check, enforced again here since UI gates are UX, not
security. The caller is responsible for applying RequireAuth + RequireCSRF
before this.

Generated paths: generation spends LLM quota, hence practice.use too, and is
idempotent so a double submit never burns a second generation. Re-planning is deterministic
(no AI call), so content.paths alone gates it.

### `func (Handler) RegisterOptionalAuthRoutes`

RegisterOptionalAuthRoutes mounts the path items read, which serves both signed-in and anonymous
callers — mw sets Claims in ctx when a valid session exists but never rejects the request otherwise
(see middleware.OptionalAuth). GetPathItems itself branches on whether Claims are present: an anonymous
caller only reads roadmaps published to Discover. A signed-in caller still needs content.paths.

### `func permissionIfSignedIn`

permissionIfSignedIn applies guard only to requests that carry Claims.

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the Discover gallery listing and the public system lists — no authentication, ever. An owner opts a
roadmap in via is_public (PATCH /api/paths/:id, under RegisterRoutes).

## schedule.go

### `const MaxRevisionSteps, MaxRevisionIntervalDays`

MaxRevisionSteps caps how many revisions one schedule can hold.

MaxRevisionIntervalDays caps a single step.

### `func DefaultRevisionIntervals`

DefaultRevisionIntervals is the schedule of a user who never customised a
path: revise 1, 3, 5 and 7 days after the previous milestone.

### `func ValidateIntervals`

ValidateIntervals checks a user-chosen schedule: 1..MaxRevisionSteps steps,
each 1..MaxRevisionIntervalDays days.

### `func NextDue`

NextDue is when the next revision is due: anchor (the solve date, or the date
of the latest revision) plus the length of the step after the reviewsDone
revisions already made. nil once every step is done.

### `func dayOf`

dayOf is the calendar day (UTC) of t, for comparing revision dates without
the time of day getting in the way.

### `func withinDays`

withinDays reports whether at falls on or after lower's day and on or before
upper's day; a nil lower means no lower bound.

## schedule_test.go

### `func TestNextDue`

a month boundary is crossed by calendar days, not by 24h blocks

## service.go

### `func Slugify`

Slugify produces a URL-safe, collision-resistant slug from arbitrary text —
used for both path slugs and item topic_tags created by users (system
seed data ships its own hand-picked topic_tags/slugs). Exported so
mcpconnect's path-tracker tools can mint the same slug shape the HTTP
handlers do instead of duplicating this.

### `func TopicTag`

TopicTag is the key an item's progress is stored under, shared by every path that holds the same problem:
the LeetCode slug when the URL is a LeetCode problem (what the system lists use), else the plain title slug.
Unlike Slugify it is deterministic, so a custom "Two Sum" lines up with Grind 169's "two-sum".

## similar.go

### `const similarTitleThreshold`

similarTitleThreshold is the pg_trgm title similarity at which a new path counts as a repeat of one the
caller already owns. Stricter than the 0.3 pg_trgm default (see matchThreshold): the AI re-creates the same
topic under slightly different wording, but unrelated lists that merely share a word must stay creatable.

### `const maxSimilarPaths`

maxSimilarPaths bounds how many look-alikes a blocked create reports.

### `type SimilarPath`

SimilarPath is an existing path whose title is close to a requested new name.

### `type CreateResult`

CreateResult is what CreatePathUnique returns. It flattens the path, so a fresh create serializes exactly
like a bare Path; Created=false means the path is the existing best match and nothing was written.

### `func (CreateResult) IsMatchedExisting`

IsMatchedExisting lets the MCP action log mark a blocked create as non-revertible: the row pre-existed.

### `func (Repo) FindSimilarPaths`

FindSimilarPaths lists the live paths userID owns whose title is at least similarTitleThreshold similar to
name, closest first. Scoped to the caller's own paths.

### `func (Repo) CreatePathUnique`

CreatePathUnique is the create entry point for the HTTP handler and the MCP tool. Unless req.ForceNew is
set, it first looks for one of the caller's own paths with a near-identical title; on a hit it creates
nothing and returns the closest one with Created=false plus the look-alikes, so the caller extends that
path instead of forking a duplicate topic. CreatePath stays the plain insert.

## similar_db_test.go

### `func TestCreatePathUniqueBlocksSimilarTitle`

A near-identical title returns the existing path and creates nothing; another user is unaffected.

### `func TestCreatePathUniqueForceNewBypasses`

force_new skips the check and creates a second path.

## today.go

### `type Querier`

Querier is the read surface TodayAndOverdue needs; *pgxpool.Pool and pgx.Tx both satisfy it.

### `type PlanItem`

PlanItem is one scheduled item of a tracked path as the user sees it today.

free text from item metadata; never an enum

the user's own item notes as plain text

### `type DayPlan`

DayPlan is one tracked path's plan for the user's local date: the items of the day they are on (done or
not) and items left open on days they moved on from ("carried over"). The day only advances as items are
finished, so Paused is set while that day is waiting; see day.go.

1-based day the user is on

"YYYY-MM-DD", set while Paused

calendar days elapsed since started_on beyond Day

### `func (DayPlan) Open`

Open counts the not-done items in today and carried-over.

### `func TodayAndOverdue`

TodayAndOverdue is the single source for "what is due now": for every path userID tracks with a start date
(system paths or paths of orgID; empty orgID means any org), the items of the day they are on for the user's
local date plus open ones from days they moved on from. Paths with nothing to show are omitted. Reminders,
the digest and MCP use it.

### `func dayPlansIn`

dayPlansIn is TodayAndOverdue for a time already in the user's timezone, optionally narrowed to one path.

### `func planItems`

planItems reads, per path, the items on its current day (curs[i] for ids[i]) and the open ones before it.

### `func tiptapText`

tiptapText flattens TipTap JSON (the item notes format) to its text, one line per block; "" when empty or
not TipTap.

## week.go

### `const weekDays`

weekDays is the recap window: today and the six local days before it.

### `type WeekNote`

WeekNote is the user's own note on an item they finished during the week.

### `type WeekSummary`

WeekSummary is one tracked path's last-7-days recap. Missed days never reset anything: DaysActive is a plain
count, PausedDays is the days of the window spent waiting on a day (logged pauses plus the current one), and
MostSlipped is the oldest item left behind by a move-on.

distinct local days in the window with at least one item done

### `func (Repo) WeekSummaries`

WeekSummaries recaps every path userID tracks with a start date over the 7 local days ending at now.

## dedupe_db_test.go

### `func (f dedupeFixture) legacy(pathID, title, desc string) PathItem {`

legacy inserts an item the way old writes did, with no duplicate check.

### `func TestDedupe_JWTSplitItemsMergeAndUndo(t *testing.T) {`

Reported: two JWT items with different titles, in different sections, each holding half the notes. Expected: suggested as one topic; merging gives one item, one revision schedule and both sets of notes, and undo puts both back exactly.

### `func TestDedupe_PathCountsDistinctTopicsAfterMerge(t *testing.T) {`

Reported: a path showing 147 items for 144 distinct topics. Scaled down: 10 rows, 7 topics.

### `func TestDedupe_AddResolvesRepeatsAndLinks(t *testing.T) {`

Writes never store the same topic twice: a repeat in the same path folds in, the same topic in another path links (one progress, one revision), and deleting one copy keeps the other's progress.

### `func TestDedupe_PossibleDuplicateIsQueuedNotMerged(t *testing.T) {`

A look-alike that is not certainly the same is added, never merged, and queued for the user.

## models.go

### `type PathRef struct {`

PathRef names another path, for "also in" links.

## resolve.go

### `func (r *Repo) AddItemsResolved(ctx context.Context, m *dedupe.Matcher, userID, pathID string, reqs []AddItemRequest, hi`

AddItemsResolved adds reqs to pathID, never storing the same topic twice: a certain match in this path absorbs the new item, a certain match in another path lends it its topic (so progress and revisions are shared), and a possible match is added but queued for the user to decide. hits may be precomputed (same order as reqs); nil runs the matcher.

### `func foldInto(ctx context.Context, tx pgx.Tx, itemID string, req AddItemRequest) (PathItem, error) {`

foldInto appends req's description to an existing item instead of adding a second copy.
