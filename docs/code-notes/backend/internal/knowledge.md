# backend/internal/knowledge

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## batch.go

### `const MaxBatchItems, MaxNewPointsPerDay, MaxSigRunes, ...`

MaxBatchItems is the most items one record_knowledge call may carry.

MaxNewPointsPerDay bounds how many new points one user can create in a day.

MaxSigRunes bounds an error signature.

MaxBatchLabelRunes bounds a label sent by an AI client.

leaves room for the per-item suffix under maxIdemRunes

### `type BatchItem`

BatchItem is one learning event of a record_knowledge call.

0-100, optional

the question text; only its fingerprint is stored

### `type BatchResult`

BatchResult is the state of one point after its item was recorded.

### `func itemQuality`

itemQuality maps an item onto SM-2 quality: the score when given, else the outcome.

### `func (Service) RecordBatch`

RecordBatch records up to MaxBatchItems events of one AI session. Retrying the
same idemKey is a no-op per item. Input is validated before anything is written; if a
later write still fails, the items already recorded under idemKey are voided, so an
error means nothing was saved.

### `func (Service) UndoKey`

UndoKey voids every attempt a RecordBatch call wrote under idemKey and returns how many.

### `func (Repo) newPointsToday`

newPointsToday counts the points whose first attempt landed since UTC midnight.

### `func (Repo) attemptIDsByKey`

attemptIDsByKey lists the live attempts recorded under a batch's idem key.

## channels.go

### `const fixedWindow`

fixedWindow is how far back "fixed this week" looks.

### `func (Service) DueLabels`

DueLabels is the point list a channel outside the AI client (revision mail,
digest) may remind about: the same ranked, capped selection as the session plan.

### `func (Service) FixedLabels`

FixedLabels lists up to limit points the learner got wrong and then fixed in the
last week, newest first. Read from the cache; no AI call.

## concepts.go

### `var ErrDuplicate`

ErrDuplicate means an edit would make a section repeat another one of its concept.

### `const MaxSectionOps, recentAttemptLimit, mistakeLimit, ...`

MaxSectionOps bounds the edits, deletes and order ids of one batch.

Bounds of the concept page's right rail.

### `const ViewEdit, ViewRead, GroupSubject, ...`

Notebook preference values (stored in user_profiles.learning).

### `const TrendWorsening, TrendStable, TrendImproving`

Trend values of a mistake group.

### `var statusUrgency`

statusUrgency orders statuses from most to least urgent; a concept shows its
most urgent point's status. The same order feeds the SQL aggregate.

### `type SubjectSummary`

SubjectSummary is one subject (cluster) of the notebook index.

### `type ConceptSummary`

ConceptSummary is one concept row of the sidebar tree.

### `type ConceptPage`

ConceptPage is one cursor page; NextCursor is empty on the last page.

### `type SectionView`

SectionView is one stored section as the page shows it.

### `type ClientStats`

ClientStats sums the attempts one AI client (conn_id, else the source) made.

### `type AttemptView`

AttemptView is one recent live attempt.

### `type MistakeGroup`

MistakeGroup is the live misses of one point and error signature, with the
last-7-days against previous-7-days trend.

### `type ConceptDetail`

ConceptDetail is everything the concept page shows.

### `const conceptsCTE`

conceptsCTE builds one row per concept from points and sections (its subject is
the cluster of its first point, as conceptSubject picks)
($1 user, $2 now, $3 status urgency order).

### `func finishPage`

finishPage trims the extra look-ahead row and sets the cursor of the last kept one.


### `func (Service) Concepts`

Concepts lists concepts by (subject, concept) after cursor, optionally one
subject and a case-insensitive search over the concept key.

### `func (Service) Concept`

Concept assembles the page of one concept; ErrNotFound when the learner has
neither points nor sections under the key.

### `type SectionPatch`

SectionPatch changes the set fields of one section.

### `type SectionsEdit`

SectionsEdit is one batch of manual edits to a concept page, applied in one
transaction: deletes first, then edits, then the order.

### `func runesBetween`

runesBetween reports whether the trimmed text is 1..hi characters long.

### `func (Service) EditSections`

EditSections applies a batch of manual edits to a concept page and returns the
page's sections in their new order. A body identical to another section of the
concept (same fingerprint) fails the whole batch with ErrDuplicate, nothing saved; an id outside the concept fails it with ErrNotFound.

### `func (Service) DeleteSection`

DeleteSection removes one section; ErrNotFound when it is not the learner's.

### `func (Repo) patchSection`

patchSection updates the set fields of one section. Owner edits skip the
near-duplicate check inserts apply; only an exact body collision with a
sibling (the fingerprint unique index) is refused, as ErrDuplicate.

### `func (Repo) orderSections`

orderSections puts the listed sections first in the given order; the rest keep
their relative order after them. Positions are renumbered 0..n-1.

### `func lockConcept`

lockConcept serializes writers of one concept's sections until commit; the
same lock AddSections takes.

### `type NotebookPrefs`

NotebookPrefs are the notebook page's remembered choices.

### `func (Service) SaveNotebookPrefs`

SaveNotebookPrefs stores the learner's notebook view and grouping in
user_profiles.learning, leaving the other preferences untouched.

## concepts_db_test.go

### `func TestEditSections_CollisionRollsBackAndTenantScoped`

Reorder plus an edit that copies the other section's body: the whole batch rolls back.

A valid reorder sticks.

Another learner cannot edit or delete this learner's section.

### `func TestRecordBatch_FailureLeavesNothingSaved`

no letters or digits: rejected mid-batch

## context.go

### `const MaxContextTokens, bytesPerToken, maxCandidates, ...`

MaxContextTokens is the hard cap of one session-plan response.

maxCandidates bounds the ranking input; the query returns due and open points only.

ModeNormal and ModeReturning are the two plan shapes.

### `type Target`

Target is one point of the session plan. R..M is the cheap tier every target
carries; E, S and Ru are the error detail, kept only for the targets.

### `type Cluster`

Cluster summarises one cluster for a returning learner.

### `type TopicInfo`

TopicInfo is what the learner already has under the requested topic: the
canonical concept, the titles of its sections (so the AI sends only the delta)
and the latest live miss.

### `type Vet`

Vet flags one planned question the learner has already been asked.

index into the vet_questions the caller sent

### `type Context`

Context is the session plan an AI client gets: a few targets, never the history.

1: nothing changed since the caller's etag

Pat is the weekly snapshot cut to contextPatternCap per list; omitted when empty.

Empty: the learner has no points at all (not serialized; the caller may fall back).

### `type ContextRequest`

ContextRequest is get_learning_context's input.

concept key or prefix

etag of the caller's last plan

offset into the ranked list

question texts the AI plans to ask

### `func EstimateTokens`

EstimateTokens approximates the tokens of v's JSON (bytes / 3.5).

### `func (Context) fit`

fit drops detail in a fixed order until the plan is within MaxContextTokens:
rollups, then error detail from the lowest-ranked target up, then clusters
beyond keepClusters, and last the lowest-ranked targets themselves.

### `func (Service) Context`

Context builds the session plan: due and open points ranked by the pure rules,
at most Room of them, plus a repeat check of the questions the AI plans to ask.

ponytail: importance and goal date are not wired (a point has no path), so rank is overdueness plus gap bonus.

### `func (Service) vet`

vet reports which of the planned questions were asked before. Only repeats are
returned: it warns, it never rejects.

### `func (Repo) prefs`

prefs reads the learner's review preferences (user_profiles.learning), defaults when unset.

### `func (Repo) summary`

summary is the learner's point count and the last time any point was seen.

### `var likeEscaper`

likeEscaper makes a user string literal inside a LIKE pattern.

### `func (Repo) dueCandidates`

dueCandidates returns the points that are due or open (gap, stuck), most overdue
first, optionally under one concept (or its sub-concepts). Bounded by maxCandidates.

### `func (Repo) reviewedToday`

reviewedToday counts the distinct points answered since UTC midnight, in any channel.

### `func (Repo) clusters`

clusters is the top limit clusters, open gaps first then most recent.

### `func (Repo) lastAsked`

lastAsked maps a question fingerprint to the most recent live attempt at it.

### `func (Service) topicInfo`

topicInfo snaps the topic to the learner's concept and reads its sections and
last miss; nil when the learner has nothing under it (the topic stays a plain
prefix filter).

## context_test.go

### `func TestContextFitHoldsTokenCapWith500Points`

A learner with 500 points still gets a plan under the token cap, shed in the
documented order: rollups, error detail, clusters, then the lowest-ranked targets.

## edit.go

### `const MaxEdits`

MaxEdits bounds one batch edit.

### `type EditOp`

EditOp is what a learner can do to one point from the knowledge page.

### `const EditReset, EditKnown, EditSuppress, ...`

forget the history, start again

"I already know this"

never ask about this again

rename the point

fold this point into Into

### `type Edit`

Edit is one change to one of the user's points.

relabel

merge: point key that survives

### `func (Service) Edit`

Edit applies every edit in one transaction: all of them or none. Points are
locked up front in a fixed order so two concurrent batches cannot deadlock.
It returns the final state of each surviving point the batch touched.

## knowledge_db_test.go

### `func TestEdit_AllOrNothingAndUserScoped`

The second edit names a point that does not exist: the first must roll back.

Another user's point is invisible to the edit.

## links.go

### `const MaxLinks`

MaxLinks bounds one LinksFor page.

### `var LinkRefTypes`

LinkRefTypes are the content kinds a concept can be linked to; it mirrors the
concept_links_ref_type_check constraint.

### `type Link`

Link ties a learner's concept to a piece of course content, so progress and
revision recorded on the concept follow it into every course that teaches it.

### `type LinkRequest`

LinkRequest creates one link; Source defaults to "mcp".

### `func (Service) LinkConcept`

LinkConcept links content to the learner's concept, snapping the name onto an
existing concept first so a re-worded name does not fork a second one. Linking
twice is a no-op; the returned Link carries the canonical concept key.

### `func (Service) LinksFor`

LinksFor lists the learner's links for one concept, oldest first; never nil.

## note.go

### `const GeneralConcept, IdemMistake, IdemCard`

GeneralConcept holds mistakes that name no topic.

IdemPrefixes make a retried source write a no-op; the suffix is the source row id.

### `func Fingerprint`

Fingerprint matches the SQL content_fingerprint(): case and whitespace insensitive md5.

### `func MistakePoint`

MistakePoint names the concept and point a logged mistake belongs to; the
backfill, the live mistake writer and card reviews all agree through it.

### `func (Service) Note`

Note records an event from a source write that has already committed. The
ledger is derived knowledge, so a failure is logged and never fails the user's
own action; a nil Service is a no-op.

### `func (Service) RecordCardReview`

RecordCardReview writes the revision outcome of a mistake-linked card (srs
reports every review here). Cards without a mistake behind them name no point.

## patterns.go

### `const patternWindowDays, idleDays, idleMaxDays, ...`

patternWindowDays is how far back misses count towards recurring errors and repeat misses.

idleDays is the silence after which a subject is idle; idleMaxDays stops ancient subjects listing forever.

repeatSessions is the number of distinct sessions (conn_id) a concept must be missed in.

patternCap bounds every list of the stored snapshot; contextPatternCap bounds what get_learning_context returns.

### `type RecurringError`

RecurringError is the most repeated error signature of one concept.

### `type RepeatMiss`

RepeatMiss is a concept missed in several distinct sessions.

### `type IdleSubject`

IdleSubject is a subject (cluster) with no activity for over a week.

### `type Patterns`

Patterns is the weekly snapshot: what keeps going wrong and what went quiet.

### `func (Patterns) IsEmpty`

IsEmpty reports whether the snapshot holds nothing.

### `func (Patterns) capped`

capped returns a copy with every list cut to n.

### `func (Service) Patterns`

Patterns reads the learner's snapshot; empty lists when none was computed yet.

### `func (Service) RefreshPatterns`

RefreshPatterns recomputes one learner's snapshot as of now and stores it. A
rerun with the same data writes the same snapshot.

### `func (Service) PatternUsers`

PatternUsers lists who needs a refresh: learners with a miss in the pattern
window or an existing snapshot (so a stale one is cleared).

## patterns_db_test.go

### `func TestRefreshPatterns_DerivesSignalsAndIsIdempotent`

go/chan: sig "deadlock" twice (top), "leak" once; missed in 3 distinct sessions.

A voided miss and an old miss must not count towards sessions; go/sql stays at 2 sessions.

Another learner's misses never leak in.

## repo.go

### `var ErrNotFound, ErrInvalid`

Errors returned by the service.

### `const snapSimilarity`

snapSimilarity is the pg_trgm similarity at which a new label counts as an
existing point of the same concept.

### `const srsSubjectPoint`

SRS subject type and source type of a point's review schedule in srs_items.

### `type Repo`

Repo owns every SQL statement of the knowledge tables. Methods that take a
pgx.Tx run inside the caller's transaction.

### `type PointState`

PointState is one user_concept_state row.

### `func (PointState) MarshalJSON`

MarshalJSON sends due_at and last_seen_at as null, not 0001-01-01, when unset.

### `func lockPoint`

lockPoint serializes writers of one (user, concept, point) until commit.

### `func (Repo) snap`

snap returns the key of the existing point of concept whose label is most
similar to label, or "" when none reaches snapSimilarity.

### `func (Repo) ensurePoint`

ensurePoint creates the state row when missing and assigns the user's next ref.

The per-user lock keeps two new points from taking the same ref.

### `type newAttempt`

Attempt row to append.

### `func (Repo) insertAttempt`

insertAttempt appends a row; id is "" when the idempotency key was seen before.

### `func (Repo) loadAttempts`

loadAttempts reads a point's whole ledger, voided rows included (the fold skips them).

### `func (Repo) saveState`

saveState writes the folded state to the cache row and syncs the point's
srs_items schedule (removed when nothing is scheduled).

### `func (Repo) voidAttempt`

voidAttempt marks one live attempt of the user voided and returns where it was.

### `func (Repo) attemptPoint`

attemptPoint finds where an attempt lives (for locking before a void).

### `func (Repo) mergePoints`

mergePoints moves every attempt of from onto into and drops from's cache and schedule.
Rows whose idempotency key already exists on into are dropped as duplicates.

### `func (Repo) pointExists`

pointExists reports whether the state row exists.

### `func (Repo) getPoint`

getPoint reads one cached point.

### `type PointFilter`

PointFilter narrows a points listing; empty fields match everything.

### `func (Repo) ListPoints`

ListPoints pages a user's cached points, oldest ref first.

## routes.go

### `func (Service) RegisterRoutes`

RegisterRoutes mounts the knowledge page endpoints under the caller's
authenticated group, guarded by perm (the caller passes practice.PermUse;
practice imports this package, so it cannot be named here) and applies the
knowledge_memory feature gate.

### `func writeNotFound`

writeNotFound answers ErrNotFound with the missing resource's name, else defers
to writeDomainError.

### `func conceptKey`

conceptKey reads the {key} path segment. Concept keys contain "/" and "%", so
clients percent-encode them once and chi then routes on RawPath and leaves
the param encoded; decode exactly once. Without RawPath chi already decoded
it, and decoding again would corrupt keys such as "100% coverage".

## routes_test.go

### `func TestConceptKeyDecodesOnce`

A key is percent-encoded once by the client and decoded once here: "%" and
"/" inside a key must survive.

## rules.go

### `package`

Package knowledge remembers what a learner knows, per key point under a
concept, across every channel (in-app practice, MCP, revision cards).

concept_attempts is the append-only ledger and the only source of truth;
user_concept_state is a cache that Service.Recompute rebuilds by folding the
ledger with the pure rules in this file.

### `type Outcome`

Outcome is what one ledger row records.

### `const OutcomeHit, OutcomeMiss, OutcomeTaught, ...`

explained to the learner; never counts toward mastery

"I already know this"; re-checked after KnownRecheckDays

forget everything before this row

"don't ask again"

### `type Status`

Status is the derived state of one point.

### `const SourceMCP, SourcePractice, SourceRound, ...`

Source says which channel produced a ledger row.

### `const ErrMisconception, ErrForgot, ErrConfused, ...`

Err types an AI client may attach to a miss.

### `const LevelMax, StuckStreak, MasteryIntervalDays, ...`

LevelMax is the top of the ladder: recall(0) explain(1) apply(2) debug(3) tradeoff(4).

StuckStreak consecutive misses make a point stuck.

MasteryIntervalDays is the SM-2 interval a point needs to count as mastered.
Same threshold as mistakes.MasteredIntervalDays (asserted in rules_ext_test.go);
mistakes cannot be imported here because it sits above packages that will call Record.

MasterySessions is how many distinct sessions the passes behind a mastery must span.

MasteryMinWeight is the summed source weight of the passes since the last miss
(one per ladder rung, so at least 4): trusted passes clear it, self-reports (0.5 each) cannot.

KnownRecheckDays is when "I already know this" is asked once more.

TaughtRecheckDays is when a freshly taught point gets its recall check.

RollupEvery folds the error signatures into one rollup every this many attempts.

ClockSkew is how far before recorded_at a client-supplied occurred_at may be.

CanaryPassDays is the cluster interval floor after a passed canary.

CanaryDrillPoints is how many points of a cluster are drilled after a failed canary.

### `const scoreBandMiss, scoreBandOK, scoreBandGood`

Quality bands of a grader score, matching the 70% bar in interviewprep/report.go.

### `func QualityFromScore`

QualityFromScore maps a 0-100 score onto SM-2's 0-3 quality.

### `func SourceWeight`

SourceWeight is how far a channel's judgement is trusted: in-app graded 1.0,
MCP 0.8, everything self-reported 0.5.

### `func ClampOccurred`

ClampOccurred keeps a client clock inside [recorded-24h, recorded]; zero means now.

### `type Attempt`

Attempt is one ledger row as the fold sees it.

ladder level the question was asked at

conn_id; rows without one are grouped by UTC day

### `type State`

State is the fold of a point's ledger plus its spaced-repetition schedule.

live (non-voided) rows since the last reset

zero: nothing scheduled (new, suppressed)

### `type acc`

acc is the running fold.

### `func Fold`

Fold rebuilds a point's state from its ledger rows. Order of the input does
not matter (rows are sorted by OccurredAt, ties keep input order), voided rows
are skipped, and now only decides whether a mastery has decayed.

### `func (acc) applyHit`

A weak hit: a guess or a stumble. It never raises the level or resets a miss streak.

### `func (acc) finish`

finish derives status and rollup once every row is applied.

### `func (acc) mastered`

mastered: top level, passes from at least two sessions with enough trusted
weight, a long interval, and not overdue for a whole interval divided by lapses.
Decay drops the status only; the level is kept.

### `func (acc) rollup`

rollup folds the error signatures into one short line: every attempt when
full, otherwise up to the last RollupEvery checkpoint. Newest first, deduped.

### `type Prefs`

Prefs are a learner's review preferences, stored in user_profiles.learning.

### `func DefaultPrefs`

DefaultPrefs are used for every field a learner has not set.

### `const maxDailyReviewCap, maxSessionTargets, maxConsecutiveFails, ...`

Bounds of each preference.

### `func (Prefs) WithDefaults`

WithDefaults fills every unset (zero) field from DefaultPrefs.

### `func (Prefs) Validate`

Validate checks the bounds of every set field; zero means "use the default".

### `func (Prefs) validateNotebook`

validateNotebook is the one notebook-preference check, shared by the profile
learning blob and SaveNotebookPrefs; empty means "use the default".

### `type Candidate`

Candidate is one point as the ranking sees it.

user_paths.importance 1-3, 0 counts as the default 2

user_paths.goal_date

### `func Rank`

Rank is overdueness x goal weight + a bonus for gap and stuck points. Overdueness
is days late over the interval (capped); the goal weight grows from importance
to 4 x importance as goal_date nears. Higher asks first.

### `func Ranked`

Ranked returns the non-suppressed candidates, best first.

### `func Room`

Room is how many points may still be asked now: SessionTargets, never beyond
what is left of the daily cap.

### `func Select`

Select returns the points to review now, best first: ranked, never suppressed,
at most Room.

### `func NextIndex`

NextIndex picks which of the still-unasked, rank-ordered candidates to ask
next. After MaxConsecutiveFails misses in a row the next one is an easy win:
the lowest-level point that is not already failing. Otherwise the best-ranked.
-1 when nothing is left.

### `func IsReturning`

IsReturning is true when the learner has been away for ReturningAfterDays or longer.

### `func CanaryInterval`

CanaryInterval is a cluster's review interval after its canary question: a
pass lifts it to at least CanaryPassDays and skips the rest of the cluster; a
fail keeps it and drills CanaryDrillPoints now.

## rules_ext_test.go

### `func TestMasteryIntervalMatchesMistakes`

knowledge cannot import mistakes outside tests (import cycle once practice
calls knowledge), so its copy of the mastery interval is pinned here.

## sections.go

### `const MaxSections, MaxSectionTitleRunes, MaxSectionBodyRunes, ...`

MaxSections is the most sections one record_knowledge call may carry.

MaxSectionTitleRunes and MaxSectionBodyRunes bound one section's text.

coveredLimit bounds the titles returned for a concept (newest first).

MaxSubjectRunes bounds a subject label.

### `var SectionKinds`

SectionKinds are the allowed concept_sections.kind values.

### `type Section`

Section is one piece of knowledge about a concept.

### `type SectionsRequest`

SectionsRequest writes sections under one concept. Subject is optional: it
defaults to the concept's existing cluster, else the concept itself.

Exact stores under Concept as given; unset, the concept snaps to the
learner's most similar existing one (agent-written keys drift).

### `type SectionsResult`

SectionsResult says what the concept page now holds, so the caller sends only
the delta next time.

### `func (Service) AddSections`

AddSections snaps the concept to the learner's existing one (trigram, same
threshold as points; skipped when req.Exact) and inserts the sections that are new, in one transaction.
A section whose body repeats or nearly repeats a stored one is skipped.

### `type querier`

querier is what pgxpool.Pool and pgx.Tx share.

### `func (Repo) snapConcept`

snapConcept returns the learner's existing concept key (from points or
sections) equal to concept ignoring case, else the most similar one at
snapSimilarity or above; "" when there is none.

### `func (Repo) conceptSubject`

conceptSubject is the cluster the concept's points already sit in, else the concept itself.

### `func (Repo) insertSection`

insertSection stores one section unless the concept already has the same or a
near-identical body (similarity at snapSimilarity or above); ok says it was stored.

### `func (Repo) sectionTitles`

sectionTitles lists the newest coveredLimit titles of a concept; withChildren
also takes its sub-concepts (concept/...), for a topic prefix. Never nil.

### `type LastMistake`

LastMistake is the learner's latest live miss under a concept.

### `func (Repo) lastMistake`

lastMistake reads the newest live miss of a concept or its sub-concepts; nil when none.

## sections_db_test.go

### `func TestAddSections_SnapsAndSkipsRepeats`

Same concept in other case, a re-worded copy of the body, plus one new section.

Another learner starts empty: sections are tenant-scoped.

## service.go

### `const FeatureKey`

FeatureKey is the feature flag that gates every user-facing knowledge surface.

### `type Service`

Service records learning events and keeps the per-point cache in step with them.

gate reports whether FeatureKey is on for a user; replaced in tests.

### `func (Service) Enabled`

Enabled reports whether the knowledge memory feature is on for the user.

### `type RecordInput`

RecordInput is one learning event. Point is a free-text label; it is snapped
onto an existing similar point of the same Concept or becomes a new point.

optional

concept key, e.g. "go/concurrency"

human label of the key point

optional; defaults to Concept

ladder level asked at, 0-4

0-3, see QualityFromScore

session id from the client, optional

makes retries a no-op, optional

fingerprint of the question, never its text

zero means now; clamped to the last 24h (not for SourceBackfill)

### `type RecordResult`

RecordResult is the state after the event. Duplicate is true when IdemKey was
already recorded, in which case nothing changed.

### `func pointKey`

pointKey turns a label into a stable key.

### `func (Service) Record`

Record appends one event to the ledger and refreshes the point's cached state
and review schedule, all in one transaction.

A repeat is the same question asked again; sameLevel tells a stale ladder from a deliberate step up.

### `func occurredAt`

occurredAt clamps a client clock to the last 24h; a backfill keeps the
original event time, which can be months old, and is only held back from the future.

### `func (Service) recompute`

recompute folds a point's ledger into its cache row and schedule. The caller
holds the point lock.

### `func (Service) Recompute`

Recompute rebuilds one point's cached state from its ledger, under the
point's advisory lock. Safe to call at any time and from any number of workers.

### `func (Service) Undo`

Undo voids one attempt of the user (the ledger row stays) and rebuilds the
point it belonged to. ErrNotFound when it is not theirs or already voided.

ponytail: the point is read before it is locked; an attempt moved by a concurrent Merge
in between is voided and recomputed under the old key, and the next Recompute repairs it.

### `func (Service) Merge`

Merge folds point from into point into of the same concept (two labels that
turned out to be the same idea): attempts move over, from disappears.

fixed order so two opposite merges cannot deadlock

### `func (Service) mergeTx`

mergeTx folds from into into inside tx. The caller holds both point locks.


### `func ValidErrType`

ValidErrType reports whether t is "" or one of the Err* classes.


## questions.go

### `func (*Service) LinkPoint`

LinkPoint finds or creates the point a saved question belongs to, inside the caller's transaction: the concept is snapped like record_knowledge does, the label is snapped onto an existing point of that concept, else a new point is created. qbank stores the question text; knowledge never does.

## service.go (questions)

### `func (*Service) RecordTx`

RecordTx is Record inside a caller's transaction, so a question attempt and its knowledge attempt commit together. RecordInput.PointKey, when set, skips label snapping.

## repo.go (questions)

### `func mergePoints` (move questions)

Questions on the merged-away point move to the kept one before its state row is dropped.

### `PointState.QuestionID`

The oldest saved question on the point, so the knowledge list and get_learning_context targets (`q`) can link to it.

## twins.go

### `func canonLabel`

canonLabel is the label a point is matched by: its slug with a trailing copy
suffix such as "(2)" removed. Two labels with the same canonLabel in one concept
are the same point: snap reuses the existing point on write, so a model that
appends "(2)" cannot make a copy, and Organize merges a point into its twin when
a move or relabel makes them equal. Only one- or two-digit suffixes count, so a
year in brackets stays part of the label.

### `func notebookDupes`, `func similarSubjects`

The notebook read lists points of one subject whose canonLabels are equal, and
subjects whose words match with one a 4+ letter prefix of the other
("Interview prep" and "Interview preparation"), so the organiser sees copies
that trigram snapping and the model missed.

## sig.go

### `func CleanSig`

CleanSig keeps an error signature short and drops what is not one: text over
12 words, more than one sentence, several lines, a request opener ("please",
"update", "can you") or a mention of the assistant. It runs on write, when the
ledger is folded and on read, so an instruction the student typed never shows
as a recurring error. MistakeSig derives a logged mistake's sig from its
sub-topic (or a non-generic category) instead of its corrected text, which is
the student's own text.

### `func (Service) Days` (days.go)

One read feed backs both notebook views: Days (`/learning/subjects?view=days`, default types note/path/course) and Timeline (`?view=timeline`, `types=note,task` plus subject/concept/q filters). Each UNION branch is switched on by `'<type>' = ANY($5)`, so a view pays only for the sources it shows. Items carry the full `body` (Timeline renders and merges it) and `editable` (true only for `source='journal'` notes; other notes and done tasks are read-only, so the card hides Edit/Delete). Paging is by day: `before` is exclusive, `next_before` is the oldest day returned when one more day exists. The Timeline view sits behind the `notebook_timeline` feature (default off, `features.defaultOffKeys`): the switcher hides it and `?view=timeline` redirects to By day until an org admin turns it on. This replaced `GET /api/entries` and the completed-task projection in `entries`; the MCP `list_journal_entries` tool still uses `entries.Repo.ListEntries`.

## days.go

### `SELECT COALESCE(q.id::text, ...), 'question', ...`

Knowledge points (with their saved question, when there is one) join the By-day feed (default types), dated the way the questions list dates them (`qbank.createdAt`: the question's creation, else the point's last change, capped by when it was last seen), grouped under their subject and concept like notes. Without them a batch of questions saved today did not show on today's card at all. Items are ordered newest first inside a day, so the latest batch is on top.

The question's full answer is returned as `body` so the By-day row expands to the whole answer, not the 800-character preview in `detail`. A point with no saved question has neither, and the row is a plain link with an open icon instead of a collapsible.
