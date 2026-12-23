# backend/internal/mistakes

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) HandleList`

HandleList handles GET /api/mistakes?category=&context_tag=&path_id=&topic_tag=&from=&to=
(from/to are RFC3339 timestamps).

### `func (Handler) HandleCreate`

HandleCreate handles POST /api/mistakes.

### `func (Handler) HandleSummary`

HandleSummary handles GET /api/mistakes/summary.

## models.go

### `package`

Package mistakes implements the Mistake & Progress Ledger: a first-class,
timestamped event log for student mistakes (tense, articles, spelling,
etc.), separate from course modules (static content) and from
courses.LessonReflection (free-text understanding notes). Trend,
recurrence, and per-category counts are derived at read time from this one
table — a single learner's ledger is a few hundred to a few thousand rows,
not an analytics-at-scale dataset, so a materialized snapshot would cost
more in staleness than it saves in query time. Spaced revision reuses
internal/srs's existing SM-2 engine (source_type="mistake") rather than a
second scheduler.

### `const MaxCategoryLen`

MaxCategoryLen bounds a free-text mistake category (the learner's own
subject decides the vocabulary: "tense", "off-by-one", "sandhi", ...).

### `var SuggestedCategories`

SuggestedCategories are the English-practice seed values offered as
defaults; they are suggestions only, any trimmed 1..MaxCategoryLen text is
accepted.

### `func NormalizeCategory`

NormalizeCategory trims s and checks its length (in runes), so a bad value
surfaces as a clean 422/tool-error before any DB call.

### `const StatusNew, StatusRecurring, StatusImproving, ...`

Status is derived at read time, never stored (see Repo.List): "new" is the
first-ever row for a (category, sub_topic) pair, "recurring"/"improving"
compare the gap before the latest occurrence against the gap before that,
and "resolved" means the mistake's SRS card is mastered (interval >=
MasteredIntervalDays); Entry.ResolvedAt is that card's last review.

### `type LogRequest`

LogRequest is the input for logging a new mistake.

PathID and Subject optionally scope the mistake to one path / free-text subject.

TopicTag links the mistake to a path item (problem/lesson) by its topic_tag.

ErrType optionally classifies the miss for the knowledge ledger (knowledge.Err*).

### `type ListFilter`

ListFilter narrows GET /api/mistakes / get_mistake_history.

PointRef narrows to the mistakes behind one knowledge point (user_concept_state.ref).

Limit caps the returned rows; zero means DefaultListLimit.

### `const DefaultListLimit`

DefaultListLimit and MaxListLimit bound Repo.List — a years-old account
can accumulate thousands of mistake entries, and this has no page UI, just
a most-recent-first feed, so a fixed cap (not offset pagination) is enough.

### `type CategorySummary`

CategorySummary is one row of the per-category dashboard/chart data.

Trend compares occurrence counts in the last 7 days against the 7 days
before that — "worsening", "stable", or "improving".

## repo.go

### `const createSQL`

createSQL inserts one mistake event into learning_annotations (annotation_type='mistake').

### `func (Repo) CreateManyTx`

CreateManyTx inserts every mistake inside the caller's transaction with one
pipelined round trip, returning the entries in request order.

### `const MasteredIntervalDays`

MasteredIntervalDays is the SM-2 interval at which a mistake's revision card
counts as mastered, which is what "resolved" means.

### `var statusDerivationCTE`

statusDerivationCTE computes each entry's status without a stored,
recompute-on-write column: "resolved" when the mistake's linked SRS card has
reached MasteredIntervalDays (resolved_at is that card's last review) or its
knowledge point (the ledger's "m:<id>" attempt) is fixed, mastered or known and
knowledge_memory is on for the user (the ledger is written regardless); the
first-ever occurrence of a category is "new"; the second is "recurring";
from the third occurrence on, "recurring" if the newest gap is <= the one
before it else "improving"..

### `func categoryKeySQL`

categoryKeySQL is the SQL for a category's identity: "Off-by-one", "off by one"
and "OFF_BY_ONE" are one weak spot. col is a text expression.

### `func (Repo) List`

List returns the user's mistake timeline, newest first, optionally
filtered by category/date range.

outerHasWhere tracks the outer SELECT ... FROM ordered clause only — the
CTE it's built on top of already contains its own "WHERE user_id = $1",
so scanning the accumulated query string for "WHERE" would find that one
and wrongly conclude the outer query already has a filter.

A mistake reaches the ledger as an attempt keyed "m:<mistake id>" (knowledge.IdemMistake).

### `func (Repo) Summary`

Summary aggregates per-category counts and a trailing-window trend in one
round trip — cheap enough to call on every dashboard load.

### `func (Repo) Delete`

Delete removes a mistake annotation. Used by the log_mistake MCP tool's Revert.

### `const maxSnapLabels`

maxSnapLabels bounds the labels one snap considers (the most used first).

### `type Queryer`

Queryer is what Categories needs: a pool, or a transaction so the labels are
read in the same snapshot they are written in.

### `func (Repo) Categories`

Categories lists the user's distinct mistake categories with their counts,
most used first. Exact labels, so "Grammar" and "grammar" are separate rows.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the mistakes API, gated on practice.use — logging a
mistake enqueues an LLM job, the same quota the practice domain spends.
The caller is responsible for applying RequireAuth + RequireCSRF before this.

## service.go

### `type Service`

Service is the one place mistake-logging spans two packages: writing the
event, and auto-creating the SRS revision card for it. Every other
operation (list, summary, delete) is a single repo call and goes straight
through the handler/MCP tool with no service wrapper.

### `func (Service) LogMistake`

LogMistake records the mistake and creates its spaced-revision card in one
transaction, so a mistake never exists without its card. Each mistake gets
its own card, linked by annotation_id. The card starts with a naive
templated front/back so it is servable right away; an async
annotation_card_generate job (internal/jobs/handlers/llm.go) then rewrites
it into an AI-authored card. The job is queued after the commit and carries
the request's org, so it counts against that org's job quota; if queueing
fails (quota full, DB error) the failure is logged and the mistake still
succeeds with its templated card, as for highlights. Returning the error
would report a failure for mistakes that were already saved and invite a
duplicate retry.

### `const MaxBatch`

MaxBatch bounds one LogMistakes call.

### `func (Service) LogMistakes`

LogMistakes records every mistake and its card in ONE transaction: all are
logged or none. Inputs are validated before the transaction opens.

later items of this call snap to it too

### `func (Service) noteMistakes`

noteMistakes writes each logged mistake into the knowledge ledger as a miss
on its point; the entry id is the idempotency key, so a replay is a no-op.

## snap.go

### `const snapSimilarity`

snapSimilarity is the knowledge layer's snap threshold, so a label snaps the
way a concept does.

### `type CategoryCount`

CategoryCount is one existing category label and how many mistakes carry it.

### `func sameCategory`

sameCategory says two labels name one kind of mistake: equal ignoring case and
punctuation, or trigram-similar. A label that merely contains another's word
("SQL injection" / "SQL") is a distinct topic and never merges.

### `func SnapCategory`

SnapCategory returns the existing label that category collapses into (the most
used, then the shortest), or category itself when none matches.

### `func better`

better orders candidates: higher count, then shorter label, then alphabetical.

### `func CanonicalMap`

CanonicalMap clusters a user's labels and maps every label that is not its
cluster's canonical one to it. Labels are taken most used first, each joining
the first canonical it matches, so the result is stable across runs.

## snap_test.go

### `func TestSnapCategory`

distinct topics are not swallowed by a one-word label

## weakspots.go

### `type WeakSpot`

WeakSpot is one recurring kind of mistake, however many times and wherever
(path, lesson, free chat) it was logged. Grouping is by category identity
(categoryKeySQL), so the learner sees one row, not one per phrasing.

### `type WeakSpotFilter`

WeakSpotFilter narrows Repo.WeakSpots. Statuses empty means all.

### `var weakSpotViews`

Group views, matching the page tabs.

### `func (Repo) WeakSpots`

WeakSpots groups the user's mistakes by category identity. A group is
resolved only when every entry is; otherwise its status is the newest
unresolved entry's, so one mastered card never hides a live problem.
It returns up to Limit+1 rows; the extra one is the caller's has-more signal.

### `func (Handler) HandleWeakSpots`

HandleWeakSpots handles GET /api/mistakes/weak-spots?view=open|improving|resolved&subject=&limit=&offset=.

## weakspots_test.go

### `func TestWeakSpotsGroupsPhrasingsAndIsolatesUsers`

Different phrasings of one category are one weak spot, the status rolls up
across them, and another user's mistakes never show.

Gaps must differ (2 days, then 1): with equal gaps the status depends on microseconds between inserts.

### `func TestStatusFollowsKnowledgePoint`

A mistake whose knowledge point is fixed is resolved in every view; a point
that is still a gap leaves it open.
