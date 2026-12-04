# backend/internal/digest

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## cadence.go

### `func DueCadences`

DueCadences reports which periodic cadences (d3/weekly/monthly — "daily"
is decided separately by MergeCadences) close on today, given anchorDate —
the user's very first digest_date. Anchoring per-user rather than to a
fixed calendar epoch means cohorts who join on different days don't all
receive their weekly/monthly digest on the same night, spreading the AI
call volume out instead of spiking it once a week. anchorDate.IsZero()
(no prior digest at all) always returns no periodic cadence — a student's
first-ever digest is daily-only by construction, since day 0 divides
evenly by everything and would otherwise wrongly fire every cadence at
once.

### `func MergeCadences`

MergeCadences decides tonight's full cadence list. hasActivityToday gates
"daily" specifically — a nightly recap of a day with nothing recorded is
noise a student will learn to ignore. The periodic cadences in due apply
regardless of today's activity: a weekly digest still covers a genuine
7-day window even when today itself was quiet. Combined with due cadences
from DueCadences, this is also where the "multiple cadences due the same
night merge into one email" rule actually happens — the caller sends
however many cadences come back from here as exactly one digest, never one
per cadence.

### `func ShouldSend`

ShouldSend reports whether tonight's merged cadence list is worth sending
— false means "no activity today and nothing periodic due", the one case
where no digest (not even a fallback one) goes out.

### `func LocalMidnight`

LocalMidnight returns the start of t's calendar day in loc.

### `func WindowFor`

WindowFor returns the [start, end) range covering every cadence in
cadences — end is always now, start is local midnight of the earliest
calendar day among them: the daily cadence is today since local midnight,
and a periodic cadence of N days reaches back N-1 more local days, so each
covers N whole local days including today. The daily window is always a
subset of any periodic one, so one GatherSources call satisfies every
cadence due the same night instead of one query per cadence.

## cadence_test.go

### `func TestDueCadences_FirstDigestIsAnchorOnly`

No prior digest at all (zero anchor) — always no periodic cadence,
even though 0 % anything == 0 would otherwise wrongly fire every one.

### `func TestDueCadences_Merge`

Day 21 is a multiple of both 3 and 7 — d3 and weekly must both fire,
merged into one slice (never two separate sends).

### `func TestDueCadences_Monthly`

Day 30 is also a multiple of 3 (every multiple of 30 is), so d3
legitimately fires alongside monthly — both belong in the merge.

### `func TestMergeCadences_QuietNightButWeeklyDue`

No activity today, but a periodic cadence still closes — the digest
still sends, since a weekly window covers real history even when
today itself was quiet.

### `func TestWindowFor_LocalMidnight`

21:00 IST on Jan 10 is 15:30 UTC the same day; local midnight is the
previous 18:30 UTC, not UTC midnight.

Weekly is the widest: 7 local days including today.

## mistakes.go

### `func groupMistakes`

groupMistakes turns the 30-day mistake timeline (newest first, as
mistakes.Repo.List returns it) into at most maxMistakePatterns patterns:
resolved entries are ignored, a category is kept when it has an entry today
or is recurring, and the most frequent come first.

### `func (Repo) gatherMistakes`

gatherMistakes fetches the student's recurring mistake patterns and attaches
the lesson slug and flashcard of each pattern's newest example.

### `func (Repo) attachMistakeLinks`

attachMistakeLinks sets CardID (a flashcard made from one of the pattern's
examples) and CourseSlug (the course of its module) in one query.

### `func ParseAISections`

ParseAISections parses the AI's JSON reply and grounds it in the gathered
patterns: mistake_fix survives only for a supplied category, and text is
trimmed to the length the email layout expects. An error means the reply
was unusable and the caller should use the deterministic fallback.

### `func truncateRunes`

truncateRunes trims s and cuts it to max runes, ending in an ellipsis.

## mistakes_test.go

### `func TestGroupMistakes`

Newest first, like mistakes.Repo.List.

old and not recurring: dropped

## models.go

### `package`

Package digest builds the nightly AI revision-digest email: one plain-text
(optionally AI-narrated) recap per student per night, combining that
night's learning activity, any 3-day/weekly/monthly spaced-repetition
windows that close the same night, and any due SRS flashcards, capped at
one email per user per calendar day (see revision_digests' UNIQUE(user_id,
digest_date) in migration 002_revision_digest.sql). It reads from — and
never duplicates — internal/activity (notes, reflections, mistakes,
completions), internal/paths (spaced-repetition problem tracker), and
internal/srs (spaced-repetition flashcards; folded in here so a student gets one nightly
email, not two) rather than owning its own copy of that data.

### `type Cadence`

Cadence identifies which revision window a digest is covering. A single
digest can carry more than one — see MergeCadences — since the 1-email/day
cap means a night where both "daily" and "weekly" close must produce one
merged email, never two.

### `func (Cadence) PeriodDays`

PeriodDays is how many days of history this cadence covers, used by
WindowFor to size the lookback query.

CadenceDaily and any unrecognized value

### `const AIStatusGenerated, AIStatusSkippedBudget, AIStatusSkippedUnavailable, ...`

AI generation status recorded on every revision_digests row — never just
"sent" vs "not sent", since a budget cap or provider outage still sends
the deterministic fallback content (see render.go).

### `type Digest`

Digest is one user's one-per-night revision digest — the in-memory shape
that repo.InsertDigest persists as one revision_digests row.

YYYY-MM-DD, the user's local calendar date

RecallCardID is the card quoted in the recall section, nil when none.

### `type HabitDay`

HabitDay is one of the user's habits plus whether it has a completion
recorded for the digest's local day.

### `type Sources`

Sources bundles everything gathered for one digest — the only data the AI
prompt (PromptContext) and the deterministic fallback (Render) are allowed
to draw from, mirroring internal/revisionplan's CourseSignals rule that
the generator never reasons beyond what was actually gathered.

DuePoints are the knowledge points due for review (same list and cap as the MCP session plan).

FixedPoints are points the student got wrong and fixed in the last week.

RecallCard is the one due card quoted (Front only) in the recall
section; nil when nothing is due.

PathDays is one block per followed learning path with a plan for today.

Mistakes are the student's top recurring mistake patterns (see
groupMistakes); the only categories the AI may build mistake_fix on.

Loc is the user's timezone; "today" and "tomorrow" are its calendar days.

### `type PathDay`

PathDay is one followed path's day in the digest: what was planned and done today, the student's own notes and
today's path-linked study log, revisions due, and a preview of tomorrow (empty while the path is paused). Carried-over items stay in Plan.CarriedOver;
nothing resets when a day is missed.

### `type MistakeExample`

MistakeExample is one logged mistake: what the student wrote and the fix.
Corrected is prompt-only context; Render never prints it.

### `type MistakePattern`

MistakePattern is one mistake category worth a student's attention tonight.

mistakes.Trend*

newest first, at most maxMistakeExamples

CourseSlug is the slug of ModuleID's course, for the lesson deep link.

the flashcard made from the newest example, if any

annotation ids of Examples, used to attach CardID

### `type MistakeFix`

MistakeFix is the AI's suggested fix for one of Sources.Mistakes.

### `type AISections`

AISections is the structured reply of the AI recap call, already grounded
against the gathered sources (see ParseAISections). The zero value means
"no AI": Render then falls back to deterministic copy.

## render.go

### `const headingRecall, headingDone, headingLearned, ...`

Section headings ("## " is rendered as a heading by the email's HTML body).

### `const subjectFormat, recallCheckLine, recallLinkFormat, ...`

User-visible copy.

### `const kindAnnotationNote, kindAnnotationError`

Annotation kinds (activity feed "annotation:<type>") grouped under Notes.

### `const areaCourses, areaPaths, areaLabs, ...`

Areas a finished activity entry is grouped under in "Done today", in
display order.

### `func (Sources) location`

location is the user's timezone, UTC when none was gathered.

### `func (Sources) todayStart`

todayStart is local midnight of the digest's day (WindowEnd is "now").

### `func (Sources) todayActivity`

todayActivity is the activity entries that happened today (the window can
reach further back for periodic cadences).

### `func PromptContext`

PromptContext renders sources into the plain-text context handed to the AI
provider as ai.CompletionRequest.UserPrompt — mirrors internal/revisionplan's
rule that the generator only ever reasons from data actually gathered
here, never invents activity.

### `func Render`

Render builds the final email subject/body as a daily learning recap.
ai is the grounded AI output (see ParseAISections) — its zero value
whenever ai_status isn't "generated" (budget cap, provider outage, or an
unusable reply). Every section is deterministic without it and always
renders: dropping the email on an AI failure would break a student's streak
habit at the worst possible moment (see internal/digest package doc), so
Render always produces a sendable body. appURL, when set, adds deep links;
empty sections are omitted. The corrected text of a mistake and a flashcard's
Back are never printed: they would spoil the recall the email asks for.

Front (the question) only — Back is the answer.

### `func mistakeSection`

mistakeSection builds "Fix your recurring mistake" and returns the drill
that leads tomorrow's plan. The pattern is the one the AI picked, else the
most frequent; without an AI drill the drill is "practice this card" /
"review this lesson", whichever the pattern can link to.

### `func doneToday`

doneToday lists today's finished work by area (≤ maxDoneLines lines), naming
the items (≤ maxDoneTitles each, then "+N more"), and returns the total
number of things done. Card reviews collapse into one "N cards" line (their
titles would spoil the recall); habits come from today's completions.

### `func countCards`

countCards formats n as "1 card" / "N cards".

### `func todayNotes`

todayNotes are today's notes and reflections (not logged mistakes).

### `func learnedFallback`

learnedFallback is the "What you learned" body without AI: the titles of
today's notes and reflections (≤ maxLearnedLines).

### `func dueHabits`

dueHabits are the habits expected on a day with weekday wd: every daily
habit, and weekly habits pinned to specific weekdays that include wd.
"Any N times a week" and monthly habits have no fixed day, so never appear.

### `func buildTomorrow`

buildTomorrow lists tomorrow's plan (≤ maxTomorrowItems), in priority
order: timed calendar events, due path revisions, "N cards due", scheduled
tasks, habits due, then the next to-do of each path in turn.

### `func interleaveByPath`

interleaveByPath orders items round-robin across their paths (paths in
first-seen order, items in given order within each), so a cap keeps one
item from each path before a second from any.

### `func streakLine`

streakLine is the gentle streak footer: a plain acknowledgement when
something was done today, otherwise the smallest action that keeps it
going. Empty when there is no streak to speak of.

### `func pathDayLines`

pathDayLines renders one path's block: planned vs done today, the student's notes, today's study log, items
carried over (never a reset or a broken streak), revisions due and tomorrow's preview.

## render_test.go

### `func TestRenderRecap`

Tuesday

Wednesday

## repo.go

### `const emailSendHandler`

emailSendHandler is jobs/handlers' HandlerEmailSend ("email.send"),
duplicated here as a plain string literal for the same import-cycle
reason as internal/notifications' own emailSendHandler const
(internal/notifications/service.go): jobs/handlers imports domain
packages — including, transitively, this one, since
handlers/digest_user.go calls into it — so this package must never import
jobs/handlers back. MUST stay in sync with handlers.HandlerEmailSend.

### `const nextTasksLimit`

nextTasksLimit caps the path items fetched for the recap: enough for one
next to-do per path plus due revisions, well above the 5 shown.

### `type Repo`

Repo is the data-access layer for the revision digest domain, composing
the per-domain repos rather than duplicating their queries.

### `func (Repo) AnchorDate`

AnchorDate returns userID's first-ever digest_date, or the zero Time if
they have none yet — see DueCadences for how that zero value is
interpreted (first digest is always daily-only).

### `func (Repo) AlreadySent`

AlreadySent reports whether userID already has a revision_digests row for
digestDate — the daily-cap check the nightly fan-out handler makes before
even bothering to gather sources or spend an AI call.

### `func (Repo) MonthlyCostUSD`

MonthlyCostUSD sums cost_usd for the current calendar month — for userID
when non-nil (the per-user budget check), across every user when nil (the
global budget check).

### `func (Repo) HasActivity`

HasActivity reports whether userID has any activity entry in [from, to) —
the nightly handler's cheap existence check for gating the "daily"
cadence (see MergeCadences), without pulling the full entry list
GatherSources fetches once, later, inside digest.user.

### `func (Repo) GatherSources`

GatherSources pulls everything one digest needs: activity in the window
covering every cadence being merged tonight (local midnight based, see
WindowFor), the student's next path-tracker tasks, their due SRS
flashcards, tomorrow's calendar/planned tasks, today's habit completions
and their streak. Only the activity is window-bound — the rest is always
"what's next"/"what's due"/"how am I doing now", not historical.

### `func (Repo) tomorrowPlan`

tomorrowPlan fetches what is scheduled for the user's next local day, plus
their habits with today's completions — shared by GatherSources and
HasPlanTomorrow so both read the same data the same way.

completions.occurred_on is a DATE, so the range is the local
calendar dates today..tomorrow expressed as UTC midnights.

### `func occurrencesIn`

occurrencesIn keeps the events starting in [from, to), expanding recurring
ones into their concrete occurrence in that range (ListRange returns the
recurring base row with its original start).

### `func dateOnly`

dateOnly is t's calendar date as a UTC midnight, the form DATE columns take.

### `const recallRepeatDays`

recallRepeatDays is how long a card quoted in the recall section stays out
of it, so the email does not ask the same question day after day.

### `func (Repo) recentRecallIDs`

recentRecallIDs are the cards quoted in the user's last recallRepeatDays digests.

### `func pickRecallCard`

pickRecallCard chooses the card to quote from the already-fetched due
cards, skipping those in recent: the newest ai_daily card created since
todayStart, else the first remaining due card; nil when none qualify (the
section is then omitted rather than repeating a question).

### `func (Repo) HasPlanTomorrow`

HasPlanTomorrow reports whether anything is planned for the user's next
local day — a calendar event, scheduled task, habit due, or a path task —
the nightly handler's cheap gate for sending on a day with no activity.

### `func (Repo) HasDueCards`

HasDueCards reports whether userID has any SRS flashcard or knowledge point due today or
earlier — the nightly handler's cheap gating check, mirroring HasActivity,
for the same reason: folding the former standalone "Cards due for review"
email (handlers/srs.go) into this one means due cards must also be able to
trigger tonight's send on their own, not just ride along when activity or
a periodic cadence already earned one.

### `func (Repo) InsertDigest`

InsertDigest persists d and enqueues its delivery email. jobs.Enqueue only
ever accepts a *pgxpool.Pool, never a caller's tx (see jobs/store.go's
Enqueue) — internal/notifications' own enqueueEmail documents exactly why
a queued job row is always its own independent write, and this mirrors
that precedent rather than fighting it. The 1-email/day cap is actually
enforced by revision_digests' UNIQUE(user_id, digest_date) constraint, not
by application logic: ON CONFLICT DO NOTHING here makes a racing retry
(two digest.user jobs for the same user+night) a safe no-op instead of a
constraint-violation error bubbling up as a job failure.

another run already sent today's digest for this user

The stored body stays link-free; only the emailed copy carries the
unsubscribe footer and headers.

### `func (Repo) gatherPathDays`

gatherPathDays builds one PathDay per followed path that has items today or carried over, reusing the shared
paths.TodayAndOverdue so the digest, reminders and MCP agree on what is due.

A paused path has no tomorrow of its own: its pending day would only repeat the block above.

## unsubscribe.go

### `const UnsubscribePath`

UnsubscribePath is the public one-click unsubscribe endpoint (POST for mail
clients' List-Unsubscribe-Post, GET for the footer link). Under /api/public/
so the public rate limit applies; no auth, since the signed token is the proof.

### `const KeyRevisionDigest, KeyPathReminder, unsubscribeKeyArg, ...`

Preference keys under user_profiles.notifications that an unsubscribe link
can switch off. KeyRevisionDigest is the default for links with no key.

### `func Token`

Token returns the digest unsubscribe token for userID.

### `func TokenFor`

TokenFor returns the unsubscribe token for one preference key: base64url(userID
"." hex HMAC-SHA256 over key:userID). No expiry and no table: it can only
switch that one email off, and the secret is the only thing that can mint one.
The digest key signs "revision_digest:<id>", so links already sent stay valid.

### `func Verify`

Verify returns the user a digest token was minted for, or ok=false.

### `func VerifyFor`

VerifyFor returns the user a token for key was minted for, or ok=false if it
is malformed or its signature does not match.

### `func UnsubscribeURL`

UnsubscribeURL is the absolute digest link for userID.

### `func UnsubscribeURLFor`

UnsubscribeURLFor is the absolute link that switches key off for userID,
built on the backend's public base URL (the endpoint is served by the backend).

### `type UnsubscribeHandler`

UnsubscribeHandler serves UnsubscribePath.

### `func (UnsubscribeHandler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the endpoint outside auth and CSRF.

### `func (UnsubscribeHandler) handle`

handle verifies the token before touching the DB. GET (a person clicking the
footer link) answers with a page; POST (a mail client's one-click) with an
empty 200. Both perform the same idempotent write.

### `func (UnsubscribeHandler) optOut`

optOut flips notifications.<key> off, creating the profile row if the user
never had one. A token for a deleted user inserts nothing. key is one of
unsubscribableKeys, never caller text, but it is still bound as a parameter.

## unsubscribe_test.go

### `func TestTokenVerify`

Built at run time so the scanner never sees a key-shaped literal.

Same signature re-labelled for another user, a different secret, and junk.
