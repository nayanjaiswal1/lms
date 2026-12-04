# backend/internal/highlights

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

Handler exposes the highlights domain over HTTP.

### `var domainErrors`

─── shared helpers ───────────────────────────────────────────────────────────

### `func (Handler) Create`

─── Handlers ─────────────────────────────────────────────────────────────────

Create handles POST /api/highlights
Saves a text selection without explaining it — used when the user clicks
"Save for revision" without wanting an AI explanation.

### `func (Handler) Explain`

Explain handles POST /api/highlights/explain
Creates a highlight record and returns a cached or freshly generated AI
explanation for the selected text. from_cache in the response indicates
whether an LLM call was made.

### `func (Handler) ToggleRevision`

ToggleRevision handles PATCH /api/highlights/{highlightID}/revision
Marks or unmarks a highlight as saved for spaced-repetition review.

### `func (Handler) List`

List handles GET /api/highlights?source_type=&source_id=&saved_only=&limit=&cursor=
— the caller's own highlights, newest first, explanations joined in. Every
filter is optional; one content resource's highlights pass both source
params, the revision list passes saved_only=true.

### `func (Handler) Analytics`

Analytics handles GET /api/admin/highlights/analytics
Returns the most-served cached explanations as a proxy for "most confusing concepts".
Query param: ?limit=50 (default 50, capped at 100).

## models.go

### `type SourceType`

SourceType constrains which content types a highlight can anchor to.
Assessments are intentionally excluded — AI assist during a live exam is cheating.

### `type ListFilter`

Highlight is a text selection anchored to a content resource by one user,
stored in learning_annotations with annotation_type='highlight'.
ListFilter narrows GET /api/highlights; nil fields don't filter.

### `type Explanation`

Explanation is the shared cached AI response for a (text, source_type, source_id)
combination — scoped to the specific lesson/page/problem so the same word
highlighted in different content doesn't share one generic explanation.
FromCache indicates whether this was retrieved from the cache or freshly generated.

### `type CreateRequest`

─── Request / Response ───────────────────────────────────────────────────────

### `type ToggleRevisionRequest`

ToggleRevisionRequest updates a highlight's revision flag and, optionally, its note.
Note is a pointer so "omit" (no change) is distinguishable from "" (clear the note).

## repo.go

### `const cardSourceType, cardFrontPassageRunes`

cardSourceType is the srs_items.source_type of a highlight's revision card.

cardFrontPassageRunes caps how much of the passage the templated card
front quotes.

### `func highlightCardFront`

highlightCardFront is the templated front of a highlight's card, shown until
the annotation_card_generate job replaces it with an AI-written question.

### `func ensureCardTx`

ensureCardTx creates the highlight's revision card unless one already exists.
It reports whether a card was created.

### `func (Repo) Create`

Create inserts the highlight; when it is saved for revision, its card is
created in the same transaction.

The unique index (idx_learning_annotations_highlight_unique) makes the same
passage in the same source one highlight; a repeat returns the existing row.

### `func (Repo) GetExplanationByHash`

GetExplanationByHash looks up the shared explanation cache for the given hash.
Returns (explanation, true, nil) on hit, (zero, false, nil) on miss.

### `func (Repo) IncrementServeCount`

IncrementServeCount bumps the serve_count for a cache hit — this is the
token-savings counter used by the analytics endpoint.

### `func (Repo) InsertExplanation`

InsertExplanation stores a freshly generated explanation. diagram is nil when
the AI decided a flowchart wouldn't add anything for this particular text.
ON CONFLICT handles the race where two simultaneous cache misses both call the LLM;
the loser's INSERT updates serve_count instead of creating a duplicate row.

### `func (Repo) ToggleRevision`

ToggleRevision updates the saved_for_revision flag on a user-owned highlight
and, in the same transaction, creates its revision card when turned on or
deletes the card (if never reviewed) when turned off. When note is non-nil it
replaces the note in the meta jsonb (nil leaves the note unchanged; a pointer
to an empty string clears it). Reports whether a card was newly created.
Returns ErrNotFound when the highlight does not exist or belongs to another user.

Extract note from meta

Note: text_hash is computed from selected_text, not stored in learning_annotations

### `func (Repo) List`

List returns the caller's highlights, newest first, filtered by f, with the
cached explanation LEFT JOINed in where available. The join key mirrors
computeHash in service.go (lowercased trimmed text | source type | source id).

### `func scanHighlightRow`

scanHighlightRow scans one List row: the annotation plus its optional cached explanation.

### `func (Repo) TopExplanations`

TopExplanations returns the most-served cached explanations for the analytics dashboard.

## revision_card_db_test.go

### `func TestToggleRevision_CreatesAndRemovesCard`

Saving a highlight for revision creates exactly one card; un-saving removes
the never-reviewed card again, and saving twice never duplicates it.

### `func TestCreate_SamePassageIsIdempotent`

Re-highlighting the same passage (any case/whitespace) returns the stored
highlight instead of adding a second one, and a repeat that asks for revision
upgrades it with exactly one card.

## routes.go

### `type Router`

Router wires the highlights domain into the main chi router.

### `func New`

New builds the highlights Router with its full dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts highlight endpoints under the caller's authenticated group.
The caller must have already applied requireAuth + requireCSRF middleware.

Learner tools — practice.use (Explain spends LLM quota).

Analytics — platform staff only (platform-level role, requires a DB lookup).

## service.go

### `func (Service) queueCardPolish`

queueCardPolish asks the job worker to rewrite the highlight's templated
card with AI. The save already committed and the templated card works on its
own, so an enqueue failure is logged rather than failing the request.

### `func (Service) Create`

Create saves a user's text selection without generating an explanation.
Used when the user clicks "Save for revision" before or instead of "Explain now".

### `func (Service) Explain`

Explain creates a highlight record and returns an AI explanation for the selected text.
The explanation is served from cache when the same (text, source_type, source_id) has
been explained before; otherwise the LLM is called and the result is cached.

### `func (Service) ToggleRevision`

GetForSource returns a user's highlights for a specific content resource,
with cached explanations joined in. Used by the "see all highlights" panel.
ToggleRevision flips the saved_for_revision flag on a user-owned highlight,
creating or removing its revision card, and updates its note when one is
supplied.

### `func (Service) List`

List returns one page of the caller's highlights matching f.

### `func (Service) TopExplanations`

TopExplanations returns the most-served cached explanations for analytics.

### `func computeHash`

─── helpers ─────────────────────────────────────────────────────────────────

computeHash produces a stable cache key from the normalized text, source type,
and source_id. Scoping by source_id (the specific lesson/page/problem) means
"index" highlighted in a Docker lesson and "index" highlighted in a SQL lesson
get independent, context-appropriate explanations instead of sharing whichever
one was generated first. source_type alone is too coarse — two different lessons
share that value but not their surrounding content.

### `func buildExplainUserPrompt`

buildExplainUserPrompt assembles the LLM user prompt for a highlight explanation.

## service_test.go

### `func TestComputeHash_ScopedBySourceID`

Same text and source_type but different source_id (two different lessons)
must not collide — otherwise the second lesson's "explain" would silently
reuse the first lesson's cached, out-of-context answer.

Same (text, source_type, source_id) must be stable so repeat selections hit cache.
