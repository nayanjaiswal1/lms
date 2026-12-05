# backend/internal/dedupe

## candidates.go

### `CandEntry    = "entry"`

Candidate kinds: two journal entries, two path items, or two category names.

### `ReasonSameTitle      = "same_title"`

Reasons a pair was suggested, strongest first.

### `func Record(ctx context.Context, db DB, userID, kind, a, b string, score float64, reason, detail string) error {`

Record notes that a and b may be one thing. A pair the user already dismissed or merged stays as decided; a pending pair keeps its strongest reason.

### `const liveSQL = `(dc.kind = 'category'`

liveSQL keeps candidates whose two sides still exist and are not already one topic. dc is the candidate row.

### `type Side struct {`

Side is one half of a candidate pair, with enough content to compare the two.

### `type Candidate struct {`

Candidate is a pair waiting for the user to decide.

### `func List(ctx context.Context, db DB, userID string, kinds []string, offset int) ([]Candidate, bool, error) {`

List returns pending candidates of the given kinds, strongest first, with both sides filled in.

### `const notesTextSQL = `left(coalesce((SELECT string_agg(t #>> '{}', ' ') FROM jsonb_path_query(upp.notes, 'strict $.**.te`

notesTextSQL flattens a TipTap notes document to its text.

### `func Count(ctx context.Context, db DB, userID string, kinds []string) (int, error) {`

Count is the number of live pending candidates of the given kinds, for the nav badge.

### `func Dismiss(ctx context.Context, db DB, userID, id string) error {`

Dismiss records that the two are different things, so the pair is never suggested again.

## categories.go

### `const categoriesSQL = `SELECT category, count(*)::int FROM (`

categoriesSQL lists a user's categories with how often each is used: journal entries plus items of the paths they own. $1 is the user.

### `func CanonicalCategory(ctx context.Context, db DB, userID, raw string) (string, error) {`

CanonicalCategory returns the spelling to store for a category the user (or an AI) typed: the name a merged variant now maps to, else the most-used existing category with the same key ("projects" -> "Project"), else raw itself. Empty stays empty.

### `type categorySnapshot struct {`

categorySnapshot is what a category merge changed, so undo can put every row back.

### `func mergeCategories(ctx context.Context, tx pgx.Tx, userID, batch, to string, from []string) error {`

mergeCategories renames every use of from to to (journal entries and items of owned paths) and remembers the variants as aliases so later writes snap to to.

### `if _, err := tx.Exec(ctx, `DELETE FROM category_aliases WHERE user_id = $1 AND alias_norm = ANY($2)`,`

Drop the aliases the merge wrote; the loop below puts back any it overwrote or repointed.

## handler.go

### `permEntries = "content.entries"`

Permissions that own each kind; kept as strings so this package does not import paths or entries.

## merge.go

### `func checkNoLaterMerge(ctx context.Context, tx pgx.Tx, userID, batch string) error {`

checkNoLaterMerge refuses to undo a merge whose result was merged again since: that later merge's snapshot was taken on top of this one, so it has to be undone first.

### `const maxEntryChars = 20000`

maxEntryChars matches entries_content_len_check.

### `type Service struct {`

Service merges what the user confirmed is one thing and undoes merges.

### `type MergeResult struct {`

MergeResult names the merge so the client can offer undo.

### `func (s *Service) Merge(ctx context.Context, userID, candidateID, keep string) (MergeResult, error) {`

Merge combines the two sides of a pending candidate, keeping side keep ("a" or "b"): its title and place stay, the other side's content is appended, and for path items progress, reviews and notes become one topic.

### `func (s *Service) MergeEntries(ctx context.Context, userID, keepID, otherID string) (MergeResult, error) {`

MergeEntries combines two journal entries directly (the journal's own merge action), keeping keepID.

### `func MergeText(keep, other, title, date string) string {`

MergeText appends other to keep under a note of where it came from, unless keep already contains it.

### `type entryRow struct {`

---- journal entries ----

### `for _, want := range []string{"kept", "removed"} {`

The kept entry goes back first so the re-inserted one cannot collide with it.

### `type itemRow struct {`

---- path items ----

### `func localTag(ctx context.Context, tx pgx.Tx, userID, tag string) (bool, error) {`

localTag is true when every item carrying tag is in a path the user owns, so retiring the tag changes no one else's list (a LeetCode slug shared with a public sheet is not local).

### `func pickSurvivor(ctx context.Context, tx pgx.Tx, userID string, keep, other itemRow, sameRow bool) (survivor, retired s`

pickSurvivor chooses which topic tag lives on: the one being retired must be local, and a roadmap tag (unique across all items) may not end up on two rows.

### `if _, err := tx.Exec(ctx, `UPDATE path_items SET description = NULLIF($2, '') WHERE id = $1`, other.id, desc); err != ni`

The other copy stays in its own path as a second place for the same topic; it shows the same text.

### `func mergeTopics(ctx context.Context, tx pgx.Tx, batch, otherTitle, survivor, retired string) error {`

mergeTopics folds every user's progress on retired into survivor: the furthest status, the earliest solve, both notes, both review logs (renumbered by date), the sooner next revision, and both sheets' confirmations.

### `func renumberReviews(ctx context.Context, tx pgx.Tx, users []string, tag string) error {`

renumberReviews rewrites the review sequence of tag (for the given users, or everyone) in date order.

### `func undoItems(ctx context.Context, tx pgx.Tx, batch string, s itemSnap) error {`

undoItems puts both items, their tags and every user's progress on the retired topic back as they were. Reviews logged on the kept topic after the merge stay there.

### `if err := exec("move progress back", `UPDATE user_problem_progress SET topic_tag = $3 WHERE user_id = $1 AND topic_tag =`

The survivor row is this user's retired progress moved over (plus anything since): move it back.

### `func (s *Service) Undo(ctx context.Context, userID, batch string) error {`

Undo reverses one merge.

## norm_test.go

### `func TestSameName_ReportedCategoryVariants(t *testing.T) {`

The category variants from the report: each pair is one category.

### `func TestTermPairs_JWTSplitAcrossSections(t *testing.T) {`

The two JWT items from the report: different titles, one topic. Only the shared rare term ties them.

### `for i := range 40 {`

A path of ~45 items, like the reported one; idf is only meaningful against a real-sized list.

### `if s := trigramSimilarity(trigrams("word"), trigrams("Word")); s != 1 {`

pg_trgm: similarity('word', 'word') = 1, similarity('abc', 'xyz') = 0.

## scan.go

### `maxNewPerScan = 300`

Each scan records at most this many new suggestions, strongest first, so a messy account is not buried in hundreds at once; the next scan picks up the rest.

### `func (m *Matcher) Scan(ctx context.Context, userID string) (int, error) {`

Scan compares a user's journal entries with each other and the items of the paths they own with each other, and records every pair that may be one thing, plus category names that look like one category. It returns the number of suggestions now pending.

### `func skipPair(a, b scanDoc) bool {`

skipPair is true for pairs that are not two copies: path items already sharing one topic in different paths, and numbered series.

### `func textPairs(kind string, docs []scanDoc, termOverlap float64, pairs pairSet) {`

textPairs finds pairs by title alone: the same key, trigram similarity, or shared rare words.

### `func termPairs(kind string, docs []scanDoc, threshold float64, pairs pairSet) {`

termPairs pairs titles that share a word few other titles use ("JWT"), weighted by how distinctive the shared words are against everything else in each title.

### `func (m *Matcher) meaningPairs(ctx context.Context, userID, kind, candKind string, docs []scanDoc, pairs pairSet) error `

meaningPairs pairs docs whose cached embeddings are at or over the related threshold.

### `func trigrams(s string) map[string]bool {`

trigrams follows pg_trgm: each lower-cased word padded with two leading and one trailing space.

### `func StaleUsers(ctx context.Context, db DB, limit int) ([]string, error) {`

StaleUsers returns users whose journal or owned paths changed since their last scan (or who were never scanned), at most limit, for the nightly job.

## matcher.go

### `type Hit struct {`

Certain is set when the hit is the same thing beyond doubt (the same title key, or a cosine at or over EMBED_AUTO_THRESHOLD), so a write may reuse it without asking. It is never serialised.

### `func sources(kinds []string) []string {`

Every source aliases its columns (kind, in, body, ts): the UNION takes its names from whichever source comes first, and the journal can be the only one. The path_item source covers every path the user is on, owned or followed.

### `func TopDuplicate(hits []Hit, kind string) *Hit {`

The first hit of that kind whose match is duplicate; hits are already sorted strongest first.

## norm.go

### `func Norm(s string) string {`

The title key: lower case, punctuation dropped, & read as and, trailing plural s removed. Two titles with the same key are the same knowledge.

### `func numbersDiffer(a, b string) bool {`

Day 1 / Day 2 and Problem 3 / Problem 4 are a series, not duplicates, however similar the rest of the title is.

## versions.go

### `func SaveEditVersion(ctx context.Context, db DB, userID, refType, refID string, snapshot any) error {`

Skips the write when the same source saved a version of the item within editCoalesce; restores always call SaveVersion so they can be undone.

## Deliberate simplifications

### job.go: `const scanUsersPerRun = 200`

ponytail: 200 accounts a night, oldest scan first; raise it or fan out per user when the backlog grows.

### norm.go: `func singular(w string) string {`

ponytail: a trailing-s rule, not a stemmer; both sides go through it, so it only has to be consistent.

### scan.go: `scanCap       = 3000`

ponytail: pairs are compared in memory, O(n^2) in the user's own entries or items. 3000 of each is far past today's heaviest account; past that, move the trigram pass to pg_trgm and embeddings to pgvector.

### versions.go: `const editCoalesce = 10 * time.Minute`

ponytail: one edit version per 10 minutes per item; autosave and a burst of AI edits keep the state from before the burst rather than one version per keystroke.
