# backend/internal/captures

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## extract.go

### `const pdftotextTimeout`

pdftotextTimeout bounds a single pdftotext invocation — a pathological PDF
(huge page count, hostile embedded content) must not hang a job worker
slot forever.

### `const maxExtractBytes`

maxExtractBytes bounds how much of a source (linked page, pdftotext output)
is kept — a personal capture is one article/document, never a reason to
buffer an unbounded body. A small PDF can expand to far more text than this.

### `const maxPDFErrorBytes`

5 MB

maxPDFErrorBytes bounds the pdftotext stderr kept for the error message; a
malformed PDF can make poppler warn without end.

### `type cappedBuffer`

cappedBuffer keeps the first limit bytes written to it and discards the
rest. Write always reports success, so the child process is drained and
exits normally instead of hitting a broken pipe. buf is deliberately not
embedded: its ReadFrom would let io.Copy bypass Write and the cap.

### `func (cappedBuffer) String`

String returns the kept bytes as valid UTF-8: the cap can split a rune, and
Postgres rejects invalid UTF-8 in a text column.

### `func ExtractPDFText`

ExtractPDFText shells out to poppler-utils' pdftotext (already in the
backend image — see Dockerfile) to pull plain text out of a PDF. Reading
via stdin/stdout ("-" for both) avoids writing the upload to a temp file
just to hand pdftotext a path. Text past maxExtractBytes is dropped.

### `func FetchLinkText`

FetchLinkText validates rawURL, fetches it through the SSRF-guarded
client (internal/netguard — the same dial-time defense internal/gitlab
uses for admin-configured URLs), and extracts its title and visible text.

### `var skipTextTags`

skipTextTags are elements whose text content is never part of the actual
article — navigation chrome, scripts/styles, and embedded media metadata.

### `func extractHTML`

extractHTML walks the parsed DOM and returns the <title> plus the visible
text of the body, skipping chrome elements — a minimal, dependency-free
readability pass (golang.org/x/net/html is already an indirect dependency
via other packages; this just promotes it to direct rather than adding a
full readability library for what is, per element, a plain text-node walk).

## extract_test.go

### `func fakePDFToText`

fakePDFToText puts a shell script named pdftotext first on PATH, so the
output bounds can be tested without crafting a hostile PDF.

### `func TestExtractPDFTextBoundsOutput`

Three-byte runes, so the byte cap falls inside one. The script writes far
past the cap and must still exit cleanly (set -e fails it on a broken pipe).

## handler.go

### `const maxUploadBytes, maxHTMLChars, captureKeyPrefix, ...`

20 MB — covers both an image and a PDF, one limit

Job handler key — plain string literal, same reasoning as every other
job constant referenced from a domain package (internal/jobs/handlers
imports captures for CapturesProcessHandler, so captures cannot import
handlers back). MUST stay in sync with handlers.HandlerCapturesProcess
in internal/jobs/handlers/constants.go.

aiConsentMessage is the user-facing refusal for AI-backed captures when
the user has not opted in under Settings > Privacy.

### `type Handler`

Handler exposes the captures domain over HTTP.

quotaBytes caps one user's stored uploads.

### `func NewHandler`

NewHandler constructs the captures handler.

### `func (Handler) enqueueProcessing`

enqueueProcessing queues the captures.process job for a newly created
capture. On failure it marks the capture failed itself (rather than
leaving it stuck "pending" forever with no worker ever picking it up) and
returns the original enqueue error so the caller can log/respond.

### `func (Handler) Create`

Create handles POST /api/captures — the single entry point for all four
capture sources. A multipart request (Content-Type: multipart/form-data)
is a file upload (image or PDF — auto-detected from magic bytes, no
separate route per type needed); anything else is decoded as JSON
(CreateJSONRequest), where exactly one of url/html selects a link fetch or
a raw-HTML paste.

### `func (Handler) requireAIConsent`

requireAIConsent writes a 403 and returns false when the caller has not
opted in to AI processing: every capture is read by a vision/text model, so
nothing may be stored for processing without consent (DPDP s.6).

### `func (Handler) createUpload`

createUpload handles one or many files in a single request — the browser
sends repeated "file" fields (<input type="file" multiple>), each becomes
its own Capture row and its own job, so one bad file in the batch never
blocks the rest.

Read + validate every file up front — same "don't create a partial,
unreturned batch" reasoning as createFromJSON. Reading into memory
(bounded by maxUploadBytes each) IS the validation step here (mime
sniffing needs the bytes), so this pass costs nothing extra.

ponytail: read-then-insert, so concurrent uploads can overshoot by one request's worth; a per-user advisory lock if abuse shows up.

### `func (Handler) createFromJSON`

createFromJSON handles one or many urls/html items in a single request —
each becomes its own Capture row and its own job, same "one bad item never
blocks the rest" reasoning as createUpload.

Validate every item up front, before creating anything — one malformed
item in the batch must not leave a partial mix of created-but-
unreported rows behind (see extractedHTML below, computed here too so
the "no extractable text" check is also a pre-creation validation, not
a mid-batch failure).

All validated — now actually create + enqueue. A failure past this
point (DB error, enqueue error) is a genuine runtime fault, not
something the caller could have avoided by fixing their input.

### `func (Handler) ListCaptures`

ListCaptures handles GET /api/captures — the inbox, optionally filtered by ?status=.

### `func (Handler) GetCapture`

GetCapture handles GET /api/captures/:id — a ready capture's detail plus
its live-computed similar matches (see CaptureDetail).

### `func (Handler) Retry`

Retry handles POST /api/captures/:id/retry — re-queues a failed capture.

### `func (Handler) Dismiss`

Dismiss handles POST /api/captures/:id/dismiss.

Blob first: if the delete fails the capture stays as-is and the user
can retry; if the row update fails afterwards, the retry re-deletes the
(idempotent) missing key. Either way no blob outlives a dismissed row.

### `func (Handler) Promote`

Promote handles POST /api/captures/:id/promote — turns a "ready" capture
into a real journal entry (kind=note) or SRS card (kind=question). If
req.MergeIntoID names an existing journal entry, it's merged via
entries.Repo.MergeEntries instead of creating a new one (an existing SRS
card is only ever linked, never merged — the point of a question-kind
duplicate is "you already have this card," not two answers combined).

The card must belong to the caller before it can be linked.

KindNote

A capture isn't itself a journal row, so there's nothing for
entries.Repo.MergeEntries (which folds two existing entries
together) to operate on here — "merge into" just means
appending the capture's content onto the existing entry.

## isolation_db_test.go

### `func TestCaptures_OtherUserCannotReadOrModify`

captures has no org_id column (personal inbox, keyed by user_id), so the
isolation boundary is the owning user: another user — in any org — gets
ErrNotFound on read/dismiss and A's row stays untouched.

### `func TestCaptures_LinkPromotedToJournalEntry`

LinkPromoted writes a uuid into captures.journal_entry_id; this pins the
cast so the statement cannot regress to a text-typed parameter.

### `func TestCaptures_StoredBytesCountsLiveBlobsPerUser`

The quota counts only blobs still in storage: dismissing a capture clears its
storage_key and must release its bytes; other users' uploads never count.

## job.go

### `type JobPayload`

JobPayload is the JSON payload for captures.process jobs (see
internal/jobs/handlers/captures_process.go, the thin jobs.Handler that
unmarshals this and calls Processor.Process).

### `type Processor`

Processor turns a pending capture into a ready one: extract text (or
attach the image directly for vision), ask the AI to classify + structure
it, store the result. Never writes to entries or
srs_items itself — that only happens when the user reviews and promotes
(see Handler.Promote) — a capture landing in the inbox is never silently
turned into real data.

### `func NewProcessor`

NewProcessor constructs a Processor with all dependencies injected.

### `func (Processor) Process`

Process runs the full pipeline for one capture. Idempotent: a retried job
(or a duplicate enqueue) that lands on an already-processing/ready/failed
capture is a no-op via MarkProcessing's RowsAffected guard below.

Consent may have been withdrawn after the capture was queued; re-check
before any text or image reaches the model.

extraction failure is a terminal, non-retryable outcome for this capture

### `func (Processor) extract`

extract turns a capture's raw source into either extracted text (pdf/link)
or an attached image (image) for the AI call. The returned text is always
non-empty for pdf/link on success; image returns "" text and a non-nil
*ai.ImageInput instead.

Already extracted synchronously at creation (Repo.CreateHTMLCapture)
— no fetch, no re-parse needed here.

### `func buildCaptureUserPrompt`

buildCaptureUserPrompt mirrors journal.buildStructureUserPrompt: list the
user's existing category/subcategory pairs so the AI reuses one instead of
inventing a near-duplicate, then the extracted text (empty when an image
is attached instead — the prompt only needs one or the other).

## models.go

### `type Capture`

Capture is one ingested screenshot/PDF/link, moving through the
pending -> processing -> ready -> promoted|dismissed lifecycle (or
-> failed on any stage error). See docs/captures.md for the full pipeline.

image | pdf | link

pending | processing | ready | failed | promoted | dismissed

note | question, set once ready

### `const StatusPending, StatusProcessing, StatusReady, ...`

Status values. "promoted"/"dismissed" are terminal states the review step
moves a "ready" capture into; "failed" is retryable via RequeueCapture.

### `const TypeImage, TypePDF, TypeLink, ...`

Type values.

TypeHTML is raw HTML the caller pasted directly (e.g. copied page
source) — text is extracted synchronously at creation time (pure CPU,
no network fetch needed), unlike TypeLink which needs the async job to
fetch it first.

### `const KindNote, KindQuestion`

Kind values, set by the AI structuring step.

### `type ListFilter`

ListFilter narrows GET /api/captures — the inbox view.

exact match, "" = all

### `type CreateJSONRequest`

CreateJSONRequest is the JSON body for POST /api/captures when the request
isn't a multipart file upload — one request can capture several links
and/or several raw-HTML pastes at once (each becomes its own Capture row
and its own captures.process job, so one bad item never blocks the rest).

### `const MaxItemsPerRequest`

MaxItemsPerRequest bounds both a JSON request's combined urls+html count
and a multipart request's file count — a personal capture batch (e.g.
clearing out a camera roll of screenshots), not an unbounded bulk-import.

### `type StructuredSuggestion`

StructuredSuggestion is what the AI structuring step produced for a
capture, persisted by Repo.MarkReady.

### `type CaptureDetail`

CaptureDetail wraps a capture with its live-computed similar matches
(recomputed on every read, not stored — see journal.CreateEntryResponse
for why: a match found "now" can go stale the moment the user creates
another entry, so baking it in at MarkReady time would drift).

### `type SimilarMatch`

SimilarMatch is one existing journal entry or SRS card that cleared the
similarity threshold against this capture's title — surfaced so the
reviewer can merge into it instead of creating a near-duplicate.

journal_entry | srs_card

### `type PromoteRequest`

PromoteRequest is the body for POST /api/captures/{id}/promote. Fields
left empty fall back to the AI's own suggestion already stored on the
capture; MergeIntoID, if set, appends/links into that existing item
instead of creating a new journal entry / SRS card.

## repo.go

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `var ErrNotFound`

ErrNotFound is returned when a capture does not exist, or belongs to a
different user than the one asking.

### `const captureMatchThreshold`

captureMatchThreshold mirrors journal.journalMatchThreshold — the same
pg_trgm similarity bet, applied to the AI-generated question front instead
of a journal title.

### `func (Repo) CreateUploadCapture`

CreateUploadCapture inserts a pending image/pdf capture already stored at
storageKey (see storage.StorageClient.Upload — the handler uploads before
this is called, so a failed insert never orphans an object it can't clean
up here).

### `func (Repo) StoredBytes`

StoredBytes is the total size of the user's capture blobs still in storage
(dismissing a capture clears its storage_key, releasing its share).

### `func (Repo) CreateLinkCapture`

CreateLinkCapture inserts a pending link capture.

### `func (Repo) CreateHTMLCapture`

CreateHTMLCapture inserts a pending html capture with its text already
extracted (extractHTML is pure CPU — no network fetch needed at all, so
there's nothing left for the async job to do at the extract stage; see
Processor.extract's TypeHTML case).

### `func (Repo) GetCapture`

GetCapture returns one capture — ownership is baked into the WHERE clause,
same pattern as journal.Repo.GetEntry.

### `func (Repo) GetCaptureByID`

GetCaptureByID returns one capture regardless of owner — used by the async
job, which runs with no authenticated caller and must still know who to
scope the AI structuring/dedup step to.

### `func (Repo) ListCaptures`

ListCaptures returns userID's captures, newest first, optionally narrowed
to one status — the inbox view.

### `func (Repo) MarkProcessing`

MarkProcessing flips a pending (or previously failed, on retry) capture to
processing right before the job starts extraction — so a concurrent
duplicate job run (two workers claiming the same retried job) can tell via
RowsAffected == 0 that another worker already picked it up.

### `func (Repo) MarkReady`

MarkReady stores the extracted text and the AI's structuring output,
flipping the capture to ready for review.

### `func (Repo) MarkFailed`

MarkFailed records why extraction/structuring failed, so the inbox can
show a retryable error instead of leaving the capture silently stuck in
"processing" forever.

### `func (Repo) LinkPromoted`

LinkPromoted records which journal entry or SRS card this capture was
promoted into (exactly one of the two IDs is non-empty) and moves it to
the promoted terminal state.

### `func (Repo) Dismiss`

Dismiss marks a capture as reviewed-and-skipped — it stays visible in the
inbox under the dismissed filter rather than being deleted, so nothing a
user captured just disappears without a trace.

### `func (Repo) FindSimilarQuestionCards`

FindSimilarQuestionCards returns userID's own capture-sourced SRS cards
whose front clears captureMatchThreshold against front, closest match
first — the "question" branch's equivalent of
journal.Repo.FindSimilarEntries.

## routes.go

### `func New`

New builds the fully-wired captures handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the captures API onto the given router, gated on
content.captures. The caller is responsible for applying RequireAuth +
RequireCSRF before this (see internal/api/router.go).
