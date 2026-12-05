# backend/internal/entries

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## diary_handler.go

### `func (Handler) GetDiaryToday`

GetDiaryToday handles GET /api/entries/diary/today — gets or creates the caller's
entry for the current server date.

### `func (Handler) GetDiaryDay`

GetDiaryDay handles GET /api/entries/diary/{date}.

### `func (Handler) withGoals`

withGoals joins entry with the writer's full goal structure — every habit,
grouped by cadence, with whether it's done for the period covering entry's
date — a read-only display projection (see DiaryDayResponse) reused by
GetToday and GetByDate so the diary page can show daily/weekly/monthly
goal planning without a separate trip to the habit tracker.

### `func (Handler) ListDiary`

ListDiary handles GET /api/entries/diary?from=&to=&cursor=&limit=.

### `func (Handler) UpdateDiaryDay`

UpdateDiaryDay handles PATCH /api/entries/diary/{date} — upserts the day's entry
content. Analysis is triggered separately by the writer via AnalyzePreview/
AnalyzeApply below, not automatically on every save.

### `func (Handler) AnalyzePreview`

AnalyzePreview handles POST /api/entries/diary/{date}/analyze/preview — a
synchronous, unpersisted habit/task detection pass over the posted
content (the writer's current text, which may not be saved yet — same
convention as FixEnglish). Nothing is written to the habit/task domains
here; the caller reviews the returned highlights, edits or drops any of
them, and POSTs the result to AnalyzeApply below.

### `func (Handler) AnalyzeApply`

AnalyzeApply handles POST /api/entries/diary/{date}/analyze/apply — commits the
writer-reviewed highlight list from a prior AnalyzePreview: applies each
kept span's mutation (habit completion + any extracted metadata, task
completion, new task capture) and persists the resolved list on the day's
saved entry.

Re-fetch rather than patching entry in place — Apply's SaveAnalysis
also stamps analyzed_at/analyzed_hash in the DB, and the response
should reflect exactly what's now stored.

### `func (Handler) FixEnglish`

FixEnglish handles POST /api/entries/diary/{date}/fix-english — a synchronous,
unpersisted grammar/spelling diff of the posted content. Nothing is saved
here; the caller PATCHes the resolved text back through UpdateContent.

## diary_models.go

### `type HighlightKind`

HighlightKind classifies one detected span in an entry's content, and what
it resolved to in the habit/task domains (see Service.Preview/Apply).

### `const HighlightHabit, HighlightTaskDone, HighlightTaskNew, ...`

HighlightHabit marks a sentence describing an existing tracked habit
being done today — RefID is that habit's id.

HighlightTaskDone marks a sentence describing an existing open What
Now? task being completed — RefID is that task's id.

HighlightTaskNew marks a sentence describing a new to-do with no
matching existing task — RefID is the newly captured task's id.

HighlightBuyNew is HighlightTaskNew for a shopping/errand item —
captured as a diary Task with Kind=TaskKindBuy.

HighlightGoal marks a sentence describing a NEW recurring intention
that doesn't match an existing habit — a habit is created for it.
RefID is the newly created (or matched, if the writer actually meant
an existing habit) habit's id.

HighlightLearned marks a sentence describing something the writer
learned — filed as a learning journal entry dated the diary day.
RefID is that journal entry's id. Only detected for writers who also
hold the journal permission (see Handler.canJournal).

### `type Highlight`

Highlight is one AI-detected span of an entry's content.

RefID is the habit id (kind=habit) or task id (kind=task_done/
task_new/buy_new) this span resolved to. Empty only if resolution
failed and the span was dropped before storage.

Metadata is set only for kind=habit, when the habit's type has a
structured entry form (gym/sleep/reading/custom) and the AI extracted
values for one or more of its fields from this span's text (e.g. a
sleep habit's slept_at/woke_up times). Keys are validated against the
habit's own field schema before being written — see
Service.applyHighlights.

Title is set only for kind=goal (the new habit's name) and
kind=learned (the journal entry's title) — see Service.applyHighlights.

Category/Subcategory are set only for kind=learned: the journal path
the entry is filed under.

Cadence is set only for kind=goal: "daily", "weekly", or "monthly",
matching habit.Cadence's wire values — see Service.applyHighlights.

### `type aiAnalysis`

aiAnalysis is the shape stored in entries.ai_analysis.

### `const previewLength`

previewLength bounds EntryPreview.Preview — long enough to recognize the
day at a glance in a history list, short enough to keep the list payload
small.

### `type EntryPreview`

EntryPreview is one row of GET /api/entries/diary history list.

### `type ListEntriesResponse`

ListEntriesResponse is the body of GET /api/entries/diary.

### `type UpdateContentRequest`

UpdateContentRequest is the body of PATCH /api/entries/diary/{date}.

### `type AnalyzePreviewRequest`

AnalyzePreviewRequest is the body of POST /api/entries/diary/{date}/analyze/preview.

### `type AnalyzePreviewResponse`

AnalyzePreviewResponse is the body of POST /api/entries/diary/{date}/analyze/preview
— detected spans the writer reviews (and may edit or drop) before anything
is written to the habit/task domains.

### `type ApplyAnalysisRequest`

ApplyAnalysisRequest is the body of POST /api/entries/diary/{date}/analyze/apply —
the reviewer's edited/filtered copy of a prior preview's highlights, e.g.
with a habit's extracted metadata corrected or an unwanted span removed.

### `type FixEnglishRequest`

FixEnglishRequest is the body of POST /api/entries/diary/{date}/fix-english.

### `type FixEnglishSegmentKind`

FixEnglishSegmentKind is one segment's role in the same/del/add diff.

### `type FixEnglishSegment`

FixEnglishSegment is one piece of the ordered same/del/add diff covering
the whole reviewed text — see FixEnglishResponse.

### `type FixEnglishResponse`

FixEnglishResponse is the body of POST /api/entries/diary/{date}/fix-english. A
"del" segment is always immediately followed by its "add" replacement, so
the frontend renders adjacent pairs as strikethrough(red)/insert(green)
and reconstructs the accepted text by keeping "same" as-is and, per pair,
either "add" (accepted) or "del" (rejected).

### `type GoalStatus`

GoalStatus is a minimal habit projection for the diary page's "Goals"
section — every habit (not just completed ones), grouped by cadence, so
the writer can see their daily/weekly/monthly goal structure without
leaving the diary page. Deliberately not habit.Habit itself: the diary
page only needs id/name/cadence/done to render a goal row, not the
tracker's full appearance/schedule fields. Period is the completion
period this Done reflects (a day/ISO-week-Monday/month-1st per Cadence,
same alignment habit.Service uses) so the frontend can call
PUT/DELETE /api/habits/{id}/completions/{period} directly to toggle a
goal from the diary page without recomputing that alignment client-side.

### `type DiaryDayResponse`

DiaryDayResponse wraps a diary Entry with the writer's current goal structure — a
read-only display join computed at request time from
habit.Service.MonthView, never stored on the entry itself and never
written back into it (see the package doc in service.go on why this
direction of habit<->diary sync is display-only, not a content mutation).

## diary_repo.go

### `func (Repo) WithTx`

WithTx runs fn inside a transaction, rolling back on error.

### `func ContentHash`

ContentHash is the dedup key used to skip re-analysis of unchanged
content — sha256 is overkill for collision resistance here, but it's
already an import-free stdlib call and the exact same "did this content
change" hash used elsewhere in the codebase (e.g. idempotency keys).

### `func (Repo) GetOrCreateDiaryDay`

GetOrCreateDiaryDay returns userID's entry for entryDate, creating an empty
one if it doesn't exist yet. entryDate must already be "2006-01-02".

The row already existed (ON CONFLICT DO NOTHING returned no row) — fetch it.

### `func (Repo) GetDiaryDay`

GetDiaryDay returns userID's entry for entryDate, or ErrNotFound.

### `func (Repo) UpdateDiaryContent`

UpdateDiaryContent overwrites id's content. Ownership is enforced by the WHERE
clause.

### `func (Repo) SaveAnalysisTx`

SaveAnalysisTx is SaveAnalysis inside the caller's transaction.

### `func (Repo) ListDiaryPreviews`

ListDiaryPreviews returns a page of userID's entry previews, newest day first,
optionally narrowed to [from, to] and paginated by an entry_date cursor
(the last page's oldest entry_date — strictly less-than, so a day with
exactly one entry per user never repeats across pages).

### `func previewOf`

previewOf truncates content to previewLength runes for the history list,
so a long entry doesn't bloat the list payload.

## diary_repo_db_test.go

### `func TestGetOrCreateDiaryDay_Idempotent`

TestGetOrCreateDiaryDay_Idempotent exercises the ON CONFLICT upsert: calling
it twice for the same user+date must return the same row, never a
duplicate — the exact behavior UpdateContent's handler relies on to
upsert-then-patch without a separate "does today's entry exist" check.

### `func TestServiceApplyHighlights_HabitAndDedup`

TestServiceApplyHighlights_HabitAndDedup exercises Service.applyHighlights
(the core of Service.Apply) against a real database: a "habit"
span resolves against the caller's own habit and marks it complete for the
entry's day, and re-running the same detected span a second time (as a
later analysis pass on an edited entry would) must NOT create a second
diary-owned task for a "task_new" sentence the writer only lightly reworded.

Second pass: the task sentence was reworded, and entry.Highlights now
carries the first pass's resolved output — the dedup path a real
re-analysis after a content edit would take.

### `func TestServicePreview_AIUnavailable`

TestServicePreview_AIUnavailable covers Preview's guard clause: with no AI
provider configured (NoopProvider, the same "LLM_PROVIDER=disabled"
fallback production uses), Preview must fail fast with ErrAIUnavailable
rather than touching the DB or the frontend showing a stuck loading state.

### `func TestServiceApply_HabitWithMetadata`

TestServiceApply_HabitWithMetadata exercises the public Apply entry point
end to end (vocabulary load + applyHighlights + SaveAnalysis): a "habit"
span for a Sleep-type habit carrying extracted metadata must both mark the
day's completion AND write the metadata onto that same completion, with an
unknown/hallucinated field key silently dropped rather than failing the
whole apply.

### `func TestServiceApplyHighlights_GoalCreatesHabit`

TestServiceApplyHighlights_GoalCreatesHabit exercises the "goal" highlight
path: a stated new recurring intention with no matching existing habit
creates one with the detected cadence, and a second detection whose title
closely matches an existing habit name is a no-op (the cheap
substring-match safety net in matchExistingHabit) rather than a duplicate.

A second detection whose title closely matches the habit just created
must not create a duplicate.

### `func TestServiceApplyHighlights_LearnedFilesJournalEntry`

A "learned" span files one journal entry dated the diary day; re-analysing
the same sentence links the existing entry instead of adding another, and a
writer without the journal permission gets no entry at all.

### `type availableProvider`

availableProvider is an LLMProvider that reports available but must never be
called: the consent gate has to refuse before any text reaches a model.

### `func TestServiceAI_RefusesWithoutConsent`

Without per-user AI consent, Preview and FixEnglish refuse and send nothing
to the provider.

### `func applyInTx`

applyInTx runs Service.applyHighlights inside a committed transaction, the
way Service.Apply does.

## handler.go

### `type Handler`

Handler exposes the entries domain (learning journal + diary) over HTTP.

### `func NewHandler`

NewHandler constructs the entries handler from a connection pool and the
shared LLM provider. It stands up stateless tasks.Repo and habit.Service
wrappers over the same pool: tasks feed the day-timeline merge in
ListEntries, habits the diary goals section and AI analysis.

### `var ErrAIUnavailable`

ErrAIUnavailable is returned by StructureEntry, Preview and FixEnglish when no LLM provider is configured.

### `func normalizeEntryDate`

normalizeEntryDate turns an empty pointer into nil (create: the user's today;
update: the column is left unchanged) and validates a
non-empty one parses as entryDateFormat, returning a field error otherwise.

### `func (Handler) ListEntries`

ListEntries handles GET /api/entries. The response merges in the caller's
completed What Now? tasks, each projected as a read-only entry on the day
it was finished (see completedTaskEntries) — one unified day timeline,
no separate "task view" round trip needed.

### `func completedTaskEntries`

completedTaskEntries projects each done What Now? task into a read-only
Entry on the day its CompletedAt falls, applying the same list filters the
real entries got — a task has no real subcategory, so any Subcategory
filter excludes tasks entirely (no match is possible), and a Category
filter only keeps tasks when it's exactly "Task".

### `func (Handler) ListCategories`

ListCategories handles GET /api/journal/categories.

### `func (Handler) GetEntry`

GetEntry handles GET /api/journal/:id.

### `func (Handler) CreateEntry`

CreateEntry handles POST /api/journal. The response includes any of the
caller's own past entries with a closely-matching title (see
Repo.FindSimilarEntries), so the client can surface "you've learned
something like this before" right when it's actionable.

### `func (Handler) UpdateEntry`

UpdateEntry handles PATCH /api/journal/:id.

### `func (Handler) MergeEntries`

MergeEntries handles POST /api/journal/:id/merge — {id} is kept and has
req.OtherID's content appended onto it; req.OtherID is deleted. Both must
belong to the caller and share the same entry_date (merging across days
isn't what "merge cards for a day" means).

### `func (Handler) DeleteEntry`

DeleteEntry handles DELETE /api/journal/:id.

### `func (Handler) StructureEntry`

StructureEntry handles POST /api/journal/structure. Given raw pasted
text, it asks the LLM to suggest a category/subcategory/title and a
cleaned-up rewrite of the text — nothing is written to the database
here; the caller reviews the suggestion (and can still edit it) before
creating the entry via the normal POST /api/journal.

A blank rewrite (AI omitted it, or clamping emptied whitespace-only
output) falls back to the original pasted text rather than handing
the caller an entry with no content.

### `func buildStructureUserPrompt`

buildStructureUserPrompt lists the caller's existing category/subcategory
pairs (so the AI can reuse one instead of inventing a near-duplicate),
then the pasted text itself — the full validated text (already capped at
structureTextMaxLength), not further truncated, since the AI needs the
whole thing to rewrite it faithfully rather than just enough to classify
it. It arrived as clipboard text/plain on the frontend, so no HTML can be
embedded in it.

### `func WriteCategoryPairs`

WriteCategoryPairs lists categories as "- Category / Subcategory" lines,
the shape every AI prompt that files into the journal shows the model so
it reuses an existing path instead of inventing a near-duplicate.

### `func ClampField`

ClampField trims whitespace and caps length so a slightly-over-limit AI
response degrades to a truncated value instead of failing CreateEntry's
own length validation later.

## handler_test.go

### `func TestCompletedTaskEntries`

TestCompletedTaskEntries exercises the pure projection/filter logic behind
ListEntries' day-timeline merge (see handler.go) without a database — the
filter rules (no real subcategory on a task, category must be exactly
"Task", search matches title) are easy to get backwards, and a bad
CompletedAt should degrade to "skip that task" rather than crash the
whole /api/journal response.

A task with no category falls back to "Completed" as its subcategory.

## models.go

### `const TypeJournal, TypeDiary`

Entry kinds: a journal entry is a titled, categorised log of learning (many
per day); a diary entry is one free-form page per day.

### `type Entry`

Entry is one row of the generic entries store. A journal entry carries a
free-typed category -> subcategory path (e.g. Backend / Redis) and a title;
a diary entry only has the day's prose plus its AI analysis.

"2006-01-02"

PathID links the entry to a learning path it logs study for; nil for a plain entry.

Highlights and AnalyzedAt are the diary AI analysis; empty/nil for journal entries.

AnalyzedHash is the sha256(content) as of the last completed analysis
pass — internal bookkeeping only, never serialized to the API.

Source distinguishes a real entry row ("entry") from a completed
What Now? task projected onto the day it was finished ("task") — see
Handler.ListEntries. Always "entry" for anything read via the repo.

SourceTaskID is the originating tasks.id when Source == "task",
empty otherwise.

### `type CreateEntryRequest`

CreateEntryRequest is the body for POST /api/entries. EntryDate nil/empty
defaults to today.

PathID must be a path the caller tracks; omitted for a plain entry.

### `type UpdateEntryRequest`

UpdateEntryRequest is the body for PATCH /api/entries/:id. Nil fields are
left unchanged.

### `type ListEntriesFilter`

ListEntriesFilter narrows GET /api/entries / list_journal_entries.

exact match, "" = all

exact match, "" = all; only meaningful alongside Category

ILIKE over title+content, "" = no filter

Limit caps the returned rows; zero means DefaultListLimit.

### `const MaxContentLength`

DefaultListLimit and MaxListLimit bound Repo.ListEntries — a daily journal
kept for years has no natural ceiling, and this is a most-recent-first
feed with no page UI, so a fixed cap is enough (not offset pagination).
MaxContentLength bounds an entry body, in bytes.

### `const MaxCategoryLength, MaxTitleLength`

MaxCategoryLength (category and subcategory) and MaxTitleLength are the
entry field limits CreateEntry/UpdateEntry enforce and AI-filled fields
clamp to.

### `type CategoryNode`

CategoryNode is one entry in the caller's category -> subcategories tree,
backing GET /api/entries/categories and the frontend's nested filter chips.

### `type CreateEntryResponse`

CreateEntryResponse wraps a newly created entry with any similarly-titled
entries already in the journal (see Repo.FindSimilarEntries), so the
caller can surface "you've learned something like this before" without a
second round trip.

### `type MergeEntriesRequest`

MergeEntriesRequest is the body for POST /api/entries/{id}/merge — {id} is
the entry kept (and appended to), OtherID is the entry removed.

### `type MergeEntriesResponse`

MergeEntriesResponse returns both the kept (updated) entry and the full
removed entry, so the caller can hold the removed row for a Ctrl+Z undo
without a second round trip.

### `type StructureRequest`

StructureRequest is the body for POST /api/entries/structure — raw text
the caller pasted, not yet a journal entry.

### `type StructureResponse`

StructureResponse is the AI's suggested category/subcategory/title, plus
a cleaned-up/restructured rewrite of the pasted text, for
StructureRequest.Text — a suggestion only, nothing is saved. The caller
reviews/edits it and creates the entry via the normal POST /api/entries.

## repo.go

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `var ErrNotFound`

ErrNotFound is returned when an entry does not exist, or belongs to a
different user than the one asking.

### `var ErrDuplicate`

ErrDuplicate means an edit would make the entry identical (same day, category, title and text) to another one.

### `const journalMatchThreshold`

journalMatchThreshold — the minimum pg_trgm similarity score trusted
before surfacing two entry titles as "about the same thing," mirroring
courses.selfContentMatchThreshold (internal/courses/repo.go).

### `type dbtx`

dbtx is the query surface shared by the pool and an in-flight transaction.

### `type scanner`

scanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query), so
scanEntry works for either without duplicating the Scan call shape.

### `func (Repo) ListEntries`

ListEntries returns userID's entries, newest day first, optionally
narrowed by exact category match and/or a title/content substring search.

### `func (Repo) ListCategories`

ListCategories returns the distinct category -> subcategories tree userID
has used, backing the frontend's nested filter chips. Rows come back
ordered by category then subcategory, so a single pass groups them without
a second query.

### `func (Repo) GetEntry`

GetEntry returns one entry — ownership is baked into the WHERE clause
itself, since every row has exactly one owner via its own user_id column
(unlike paths, which needs a separate join-table ownership check).

### `func (Repo) FindSimilarEntries`

FindSimilarEntries returns userID's own entries whose title clears
journalMatchThreshold against title, closest match first — cross-category
on purpose, since the same topic can resurface under a differently-typed
tag. excludeID, if non-empty, omits that entry (its own row, right after
creating it). Purely informational: never merges or blocks a create,
since journal entries are dated log rows, not course content to fold
together.

ponytail: title-only trigram match, the same mechanism courses already
trusts for this; upgrade to pgvector/embedding similarity over content
only if trigram misses too many semantically-similar-but-differently-
worded entries in practice. The AI connector already does that on top of this
query for its own writes (mcpconnect/related.go, content_embeddings).

### `const similarPairsLimit`

similarPairsLimit bounds the self-join below — personal-journal scale
doesn't need real pagination, but an unbounded self-join deserves a floor.

### `func (Repo) CreateEntry`

CreateEntry inserts a new entry. req.EntryDate nil defaults to today via
the SQL COALESCE — the handler is responsible for turning an empty string
into nil before this is called.

### `func (Repo) CreateEntryTx`

CreateEntryTx is CreateEntry inside a caller-owned transaction — the
diary review files "learned" spans as journal entries in the same
transaction as its habit/task writes.

### `func createEntry`

No row: either the path is not the caller's (ErrNotFound) or the unique
index swallowed a repeat (return the entry already stored).

### `func (Repo) FindPathDayEntry`

FindPathDayEntry returns the caller's study-log entry for a path on a date (the newest if several), or
ErrNotFound.

### `const StudyLogCategory`

StudyLogCategory is the journal category of path-linked study logs; the path title is the subcategory.

### `func (Repo) UpsertPathDayEntry`

UpsertPathDayEntry writes the caller's study log for a path on a date: replaces the content (and title, when
given) of the day's entry, or creates it. One log per path per day. pathTitle must come from a path the
caller tracks.

### `func (Repo) UpdateEntry`

UpdateEntry applies a partial update. Nil fields are left unchanged.

### `func (Repo) MergeEntries`

MergeEntries combines otherID's content onto keepID and deletes otherID,
atomically — both rows are locked first so a concurrent edit/delete can't
interleave. Returns the updated kept entry and the full pre-delete
snapshot of the removed entry (the caller holds it for a Ctrl+Z undo).

### `func (Repo) DeleteEntry`

DeleteEntry permanently deletes an entry the caller owns.

## repo_db_test.go

### `func seedUser`

seedUser inserts the minimum users row entries.user_id's
FK requires.

### `func TestMergeEntries`

TestMergeEntries exercises Repo.MergeEntries against a real database: the
kept entry's content gains the merged-away entry's content, the
merged-away row is actually deleted, and the returned "removed" snapshot
still carries its original (pre-merge) content — the exact data the
frontend's Ctrl+Z undo relies on to recreate it.

### `func TestMergeEntriesCrossUserRejected`

TestMergeEntriesCrossUserRejected ensures a caller can't merge in another
user's entry by ID — both rows are looked up scoped to userID, so this
should behave like the entry never existed.

The victim's entry must survive untouched.

### `func TestCreateEntryIdempotentAndEditCollision`

The same journal text on the same day is one entry; creating it again returns
the stored one, and an edit that would collide with another entry is refused.

## routes.go

### `const PermUse`

PermUse is the permission code gating the entries API (learning journal and
diary) and its MCP tools.

### `func New`

New builds the fully-wired entries handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the entries API onto the given router, gated on
content.entries, enforced server-side regardless of what the frontend
nav/UI already checks. The caller is responsible for applying
RequireAuth + RequireCSRF before this. Static segments (categories,
structure, diary) take priority over {id} in chi.

## service.go

### `type Service`

Service holds the diary domain's AI-backed behavior: the on-demand Fix
English review, and the Preview/Apply pair that detects, then (once the
writer has reviewed/edited the result) resolves, habit/task mentions
against the writer's real habit records and the shared task store.

### `func NewService`

NewService constructs a Service. habits is the same stateless wrapper over
the shared pool that habit.New constructs.

### `func (Service) FixEnglish`

FixEnglish asks the LLM for a grammar/spelling diff of content, as an
ordered same/del/add segment list the caller reviews and accepts/rejects
span by span. Synchronous and unpersisted — nothing is saved here; the
caller PATCHes the resolved content back through the normal entry update.

### `func (Service) Preview`

Preview runs the habit/task detection pass over content — the writer's
current, possibly-unsaved text — and returns the detected spans WITHOUT
applying anything, so the frontend can render them for review (toggle a
span off, correct an extracted metadata value) before Apply commits them.
Synchronous and unpersisted, same as FixEnglish. withLearned enables the
"learned" kind, which files into the learning journal.

### `func (Service) Apply`

Apply commits a writer-reviewed highlight list (a Preview result, with any
spans the writer unchecked already removed by the caller and any metadata
values already corrected) against entry: applies each mutation against the
CURRENT habit/open-task vocabulary — which may have moved since Preview
ran — and persists the resolved list.

One transaction across the habit completions, captured tasks and the
saved analysis: any failure rolls the whole batch back, so a retry
never has to rely on dedup to avoid double-applying.

### `func (Service) vocabulary`

vocabulary loads the CLOSED habit/open-task lists a detection or apply
pass resolves ref_ids against. Preview and Apply each call this fresh
(rather than sharing one snapshot) since real time passes between a
writer reviewing and confirming. Open tasks come from the shared task store.

### `var validGoalCadences`

validGoalCadences are the only cadence values a "goal" highlight may carry
— the exact wire values habit.Cadence uses.

### `func cleanHighlights`

cleanHighlights trims and validates a raw AI response for Preview's
display — the same span/ref checks applyHighlights enforces before
mutating anything, so the review UI never shows a span Apply would
silently drop.

ref_id is only assigned once Apply actually captures the task.

### `func (Service) applyHighlights`

applyHighlights resolves each AI-detected span against the closed
habit/task vocabulary, applies the corresponding mutation, and returns the
full highlight list to persist.

Dedup against re-analysis (an edit that re-triggers analysis shouldn't
recreate a task/habit-completion for a sentence already processed) matches
each detected span against the PRIOR analysis' highlights of the same kind
by trigram similarity (see priorHighlight), so a lightly reworded sentence
still counts as the one already applied.

task_new/buy_new additionally dedup by title against ALL open tasks
(openTaskByTitle, not scoped to this entry) regardless of kind — a
mention re-analyzed on a later day, or one the model files as the other
kind, links to the existing open todo/buy row instead of creating a
second one for the same errand.

model referenced an id outside the given vocabulary

Metadata is applied every pass, not just !alreadyApplied — an
upsert is idempotent (unlike SetCompletion/CreateTask, which
would create a duplicate), so a re-analysis with more detail in
the same sentence keeps refining the stored fields.

The writer actually meant an existing habit — the model
should have used kind:"habit", but this is a cheap
server-side safety net against creating a duplicate.

### `func clampLearned`

clampLearned trims a "learned" highlight's journal path and title to the
journal's own column limits, reporting false when any ends up empty.

### `const sameTextThreshold`

sameTextThreshold is the trigram similarity (textsim.Similarity) above
which two diary phrases count as the same one. Stricter than pg_trgm's 0.3
default: one-word differences like "buy milk" / "buy silk" score 0.5 and
must stay distinct.

### `func priorHighlight`

priorHighlight finds the previous analysis' highlight that h repeats: same
kind, the same referenced row for kinds that point at one chosen by the
model (habit, task_done), and the most similar text above sameTextThreshold.

### `func matchExistingHabit`

matchExistingHabit finds the habit a new goal's title already names — see
HighlightGoal in applyHighlights: a name contained in the title (or the
reverse), else the most similar name above sameTextThreshold.

### `func allowedHabitMetadata`

allowedHabitMetadata filters the AI-extracted metadata down to keys that
are actually part of hab's field schema — SetCompletionMetadata rejects
the whole call on an unknown key, and the model is only ever shown the
schema as guidance, not a hard constraint it's guaranteed to respect.

### `func normalizeTaskText`

normalizeTaskText is the case-insensitive comparison key used to match a
newly detected task_new/buy_new mention against an already-open task's
title, regardless of kind — see applyHighlights' openTaskByTitle.

### `func entryDate`

entryDate re-parses entry.EntryDate — cheap enough not to thread the
already-parsed time.Time through applyHighlights' signature.

### `func alignPeriod`

alignPeriod maps entryDate onto the period_start a habit of the given
cadence tracks completions under — daily habits track the day itself;
weekly/monthly mirror the exact Monday-of-week / first-of-month alignment
habit.Service.MonthView already uses internally, so a diary-driven
completion lands in the same period the habit grid would show for today.

days since Monday; Sunday=0 -> 6

### `func buildAnalyzePrompt`

buildAnalyzePrompt lists the closed habit/task vocabulary the model must
resolve against, then the entry content verbatim — content is NOT
sanitized/transformed here (unlike most other AI prompts in this
codebase) because the model's returned start/end offsets must index into
exactly this same string on the way back out.

## dedupe_db_test.go

### `func TestDedupe_InterviewReviewRewrite(t *testing.T) {`

Reported: the 12 Nov interview review was rewritten on 23 Nov and saved as a second entry. Expected: the rewrite is caught as a duplicate before it is stored; rewriting the entry keeps the old text recoverable; and a legacy pair already stored can be merged and the merge undone.

### `hits, err := svc.M.Find(ctx, userID, []string{dedupe.KindJournalEntry}, []string{"Razorpay Interview Review"}, []string{`

The rewrite on 23 Nov is caught before insert (this is what the API and MCP check).

### `rewrite := "Asked about idempotency keys and retries. Should have mentioned outbox."`

The right move is to rewrite the entry; the 12 Nov text stays recoverable.

### `legacy, err := repo.CreateEntry(ctx, userID, CreateEntryRequest{EntryDate: &nov23, Category: "Interview Prep", Subcatego`

A legacy duplicate already stored on 23 Nov: suggested, merged, undone.

### `func TestDedupe_CategoryVariants(t *testing.T) {`

Reported: "Interview Prep" vs "Interview Preparation", "Project" vs "Projects", "Finance" vs "Personal Finance".

### `if e := create("projects", "LMS refactor"); e.Category != "Project" {`

Written as a variant of an existing name: snapped on write.

### `if e := create("interview preparation", "Behavioural round"); e.Category != "Interview Prep" {`

The merged spelling now snaps to the kept one.

## handler.go

### `func (h *Handler) SetDedupe(svc *dedupe.Service) { h.dedupe = svc }`

SetDedupe turns on duplicate checks on create and server-side merges with undo.

### `func (h *Handler) duplicateOf(r *http.Request, userID string, req CreateEntryRequest) (*dedupe.Hit, error) {`

duplicateOf returns the journal entry req repeats, or nil. allow_duplicate skips the check.

## models.go

### `AllowDuplicate bool `json:"allow_duplicate,omitempty"``

AllowDuplicate saves the entry even when it looks like one already in the journal.

## versions.go

### `type entrySnapshot struct {`

entrySnapshot is what an entry looked like before an edit; restoring it puts these fields back.

### `func (r *Repo) updateEntry(ctx context.Context, userID, id string, req UpdateEntryRequest, action string) (Entry, error)`

updateEntry keeps the state it replaces as a version: "edit" versions coalesce while someone keeps typing, "restore" always keeps the replaced state so a restore can itself be undone.

### `func (r *Repo) ListVersions(ctx context.Context, userID, id string) ([]dedupe.Version, error) {`

ListVersions returns an entry's earlier states, newest first.

### `func (r *Repo) RestoreVersion(ctx context.Context, userID, id, versionID string) (Entry, error) {`

RestoreVersion puts an entry back to an earlier state; the state it replaces becomes a version too.
