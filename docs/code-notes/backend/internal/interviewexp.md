# backend/internal/interviewexp

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) ListPosts`

─── Posts ────────────────────────────────────────────────────────────────────

### `func (Handler) CreateEntry`

─── Entries ──────────────────────────────────────────────────────────────────

### `func (Handler) CreateStandaloneQna`

─── Qna ──────────────────────────────────────────────────────────────────────

### `func (Handler) UpdateQna`

Cross-org content: only platform super_admins may moderate others' posts.

### `func (Handler) DeleteQna`

Cross-org content: only platform super_admins may moderate others' posts.

### `func (Handler) CreateComment`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Handler) DeleteComment`

Cross-org content: only platform super_admins may moderate others' posts.

### `func (Handler) Vote`

─── Votes ────────────────────────────────────────────────────────────────────

### `func (Handler) GetFaq`

─── FAQ ──────────────────────────────────────────────────────────────────────

## models.go

### `type Post`

Post is a company/position-tagged interview experience thread. Unlike
every other domain table, this carries no org_id — content is
platform-wide (see docs/interview-experiences.md); reads are never
filtered by tenant, only writes require an authenticated member.

### `type Entry`

Entry is one round/continuation added to a post — by the original author
or anyone else who interviewed for the same role. Optional: a post can
carry zero entries and just have standalone Q&A (see Qna.EntryID).

### `type Qna`

Qna is one question (+ optional answer). EntryID nil means it's a
standalone question on the post, not tied to a specific round.

-1, 0, or 1

### `type Comment`

Comment is one node of a qna's discussion thread. Nesting is unlimited
depth via ParentID self-reference (unlike wiki_comments, which caps at
one level — this feature was explicitly asked to nest further).

### `type QnaWithComments`

QnaWithComments is one question thread as returned in a post detail.

### `type EntryWithQna`

EntryWithQna is one round with the Q&A pairs scoped to it.

### `type PostDetail`

PostDetail is what GET /api/interview-exp/posts/:id returns.

### `type CreatePostRequest`

─── Request bodies ─────────────────────────────────────────────────────────

### `type VoteRequest`

"qna" | "comment"

-1, 0 (clear), or 1

### `type ListFilter`

ListFilter narrows GET /api/interview-exp/posts.

Limit/Offset page the feed; Limit<=0 means DefaultListLimit.

### `type FaqItem`

FaqItem is one row of the cross-post /api/interview-exp/faq aggregate —
a qna joined with its parent post's company/position/tags, its vote score
(the "frequency" signal), and the calling user's own progress. Mirrors
paths' ProgressStatus (todo/done/revisit) + is_starred, not its SRS
revision-date fields — see docs/interview-experiences.md.

"todo" | "done" | "revisit"

### `type FaqFilter`

FaqFilter narrows GET /api/interview-exp/faq.

## repo.go

### `const postCols`

─── Posts ────────────────────────────────────────────────────────────────────

### `func (Repo) ListPosts`

ListPosts is unscoped by org — this content is platform-wide (see
docs/interview-experiences.md). company/position match case-insensitively
on substring; tag matches an exact element of the tags array; q free-texts
the title.

### `const entryCols`

─── Entries ──────────────────────────────────────────────────────────────────

### `const qnaCols`

─── Qna ──────────────────────────────────────────────────────────────────────

### `func (Repo) ListQnaByPost`

ListQnaByPost returns every Q&A on a post — both entry-scoped and
standalone — for the detail view, which splits them by EntryID itself.

### `func (Repo) CreateQna`

CreateQna's entryID may be nil (standalone question directly on the post).

### `func scanComment`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Repo) ListCommentsByQnaIDs`

ListCommentsByQnaIDs returns every (non-deleted-forever, soft-deleted ones
still render as "[deleted]") comment across the given qna IDs flat — the
service builds the nested tree per qna from this.

### `func (Repo) VoteScores`

─── Votes ────────────────────────────────────────────────────────────────────

VoteScores returns, for every targetID, its aggregate score and the
calling user's own vote (0 if none) in a single query.

### `func (Repo) Vote`

Vote upserts the caller's vote, or clears it when value is 0.

### `func (Repo) ListFaq`

─── FAQ ──────────────────────────────────────────────────────────────────────

ListFaq is the cross-post aggregate for /api/interview-exp/faq: every
non-deleted qna joined with its post's company/position/tags, its vote
score (the "frequency" signal), and the caller's own progress/star —
all in one query, no N+1 regardless of how many questions exist.

## routes.go

### `type Router`

Router wires the interview-experiences domain into the main chi router.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts interview-experiences endpoints under the caller's
authenticated group, gated on content.interview_exp — same permission
code the frontend nav entry checks. Unlike every other domain, reads here
are never org-scoped (see docs/interview-experiences.md); the permission
gate just requires the caller to be an authenticated member of some org.

## service.go

### `func (Service) ListPosts`

─── Posts ────────────────────────────────────────────────────────────────────

### `func (Service) GetPostDetail`

GetPostDetail assembles the full thread: entries with their Q&A, standalone
Q&A, each Q&A's nested comment tree, and vote scores — in a fixed number
of queries regardless of thread size (no N+1).

### `func buildCommentTree`

buildCommentTree groups a flat, already-scored list of one qna's comments
into a reply tree of unlimited depth.

### `func (Service) CreateEntry`

─── Entries ──────────────────────────────────────────────────────────────────

CreateEntry lets any authenticated member continue a post with another
round — not just the original author (docs/interview-experiences.md
"continue add exp").

### `func (Service) CreateStandaloneQna`

─── Qna ──────────────────────────────────────────────────────────────────────

### `func (Service) CreateComment`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Service) Vote`

─── Votes ────────────────────────────────────────────────────────────────────

### `var validFaqStatuses`

─── FAQ ──────────────────────────────────────────────────────────────────────

### `func normalizeTags`

─── helpers ─────────────────────────────────────────────────────────────────

normalizeTags trims, lowercases, and drops blanks so tag filtering
(exact array membership) matches consistently regardless of input casing.
