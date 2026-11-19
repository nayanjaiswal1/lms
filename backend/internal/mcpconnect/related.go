package mcpconnect

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/entries"
)

// Content the AI writes (path items, journal entries) is often already in the student's enrolled courses, their
// other path items or their journal under a different surface. relatedContent finds those look-alikes across all
// three so the writer tools can report them instead of silently duplicating.

const (
	relatedPathItem     = "path_item"
	relatedCourseModule = "course_module"
	relatedJournalEntry = "journal_entry"

	// relatedThreshold is the pg_trgm score the journal, captures and the path matcher already trust.
	relatedThreshold = 0.3
	// relatedPerTitle caps the hits returned for one title.
	relatedPerTitle = 3

	matchDuplicate = "duplicate"
	matchRelated   = "related"
	// duplicateTrigram is the title similarity that, together with a related-level cosine, means the same thing.
	duplicateTrigram = 0.6
	// Embedding path bounds, see semanticRelated.
	relatedCandidateCap = 2000
	relatedEmbedBatch   = 100
	relatedBodyChars    = 500
)

// relatedHit is one existing item that resembles a title the AI is about to write.
type relatedHit struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Title string `json:"title"`
	In    string `json:"in"` // path name, course title, or journal "category / subcategory"
	// Score is the strongest similarity signal, 0..1: the trigram score, or the embedding cosine when higher.
	Score float64 `json:"score"`
	// Match is matchDuplicate (the same content under other words) or matchRelated (a look-alike).
	Match string `json:"match"`
}

// relatedSources returns one SELECT (kind, id, title, "in", body, ts) per source the connection may read,
// each scoped to the caller ($1 = user id). A source is included only when the connection holds its scope,
// so a paths-only token never learns course or journal titles; skipKind drops one source.
func relatedSources(id mcpIdentity, skipKind string) []string {
	var parts []string
	if skipKind != relatedPathItem && id.hasScope(ScopePaths) {
		parts = append(parts, `SELECT 'path_item' AS kind, pi.id, pi.title, p.name AS "in", coalesce(pi.description, '') AS body, pi.created_at AS ts
			FROM user_paths up
			JOIN path_items pi ON pi.path_id = up.path_id
			JOIN paths p ON p.id = up.path_id
			WHERE up.user_id = $1`)
	}
	if skipKind != relatedCourseModule && id.hasScope(ScopeCoursesRead) {
		parts = append(parts, `SELECT 'course_module', m.id, m.title, c.title, coalesce(m.content_body, ''), m.created_at
			FROM enrollments e
			JOIN courses c ON c.id = e.course_id
			JOIN course_modules m ON m.course_id = c.id AND m.deleted_at IS NULL
			WHERE e.user_id = $1`)
	}
	if skipKind != relatedJournalEntry && id.hasScope(ScopeJournal) {
		parts = append(parts, `SELECT 'journal_entry', en.id, en.title, concat_ws(' / ', en.category, en.subcategory), coalesce(en.content, ''), en.created_at
			FROM entries en
			WHERE en.entry_type = 'journal' AND en.user_id = $1`)
	}
	return parts
}

// relatedContent returns, for each title, the caller's closest existing path items, enrolled-course lessons and
// journal entries (duplicates first, then best first). bodies, when given, is parallel to titles and sharpens the
// embedding match. excludeIDs omits rows the caller just created; skipKind and scopes gate sources as in
// relatedSources. Trigram matching always runs; with an embedder configured the hits are refined by meaning, and
// any embedding failure falls back to the trigram hits, so the embedder can never fail a tool.
func relatedContent(ctx context.Context, rt *Router, id mcpIdentity, titles, bodies, excludeIDs []string, skipKind string) ([][]relatedHit, error) {
	out := make([][]relatedHit, len(titles))
	for i := range out {
		out[i] = []relatedHit{}
	}
	parts := relatedSources(id, skipKind)
	if len(parts) == 0 || len(titles) == 0 {
		return out, nil
	}
	if excludeIDs == nil {
		excludeIDs = []string{}
	}
	sources := strings.Join(parts, " UNION ALL ")
	rows, err := rt.pool.Query(ctx, `SELECT t.ord::int - 1, h.kind, h.id::text, h.title, h."in", h.score
		FROM unnest($3::text[]) WITH ORDINALITY AS t(title, ord)
		CROSS JOIN LATERAL (
			SELECT u.kind, u.id, u.title, u."in", similarity(u.title, t.title) AS score
			FROM (`+sources+`) u
			WHERE u.id::text <> ALL($2::text[]) AND similarity(u.title, t.title) > $4
			ORDER BY score DESC LIMIT `+fmt.Sprint(relatedPerTitle)+`
		) h
		ORDER BY t.ord, h.score DESC`, id.UserID, excludeIDs, titles, relatedThreshold)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.relatedContent: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		h := relatedHit{Match: matchRelated}
		if err := rows.Scan(&i, &h.Kind, &h.ID, &h.Title, &h.In, &h.Score); err != nil {
			return nil, fmt.Errorf("mcpconnect.relatedContent: scan: %w", err)
		}
		out[i] = append(out[i], h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("mcpconnect.relatedContent: %w", err)
	}
	if rt.embedder == nil {
		return out, nil
	}
	semantic, err := semanticRelated(ctx, rt, id.UserID, sources, titles, bodies, excludeIDs, out)
	if err != nil {
		slog.WarnContext(ctx, "mcpconnect.relatedContent: embeddings unavailable, using trigram matches", "error", err)
		return out, nil
	}
	return semantic, nil
}

// relatedCandidate is one of the caller's existing rows with its cached embedding.
type relatedCandidate struct {
	relatedHit
	text       string    // what gets embedded: title plus the start of the body
	hash       string    // contentHash of text now
	storedHash string    // hash the cached vec was made from; "" when none is cached
	vec        []float32 // nil until embedded
}

// embedText is the text embedded for a title and its optional body.
func embedText(title, body string) string {
	if r := []rune(body); len(r) > relatedBodyChars {
		body = string(r[:relatedBodyChars])
	}
	return strings.TrimSpace(title + "\n" + body)
}

// contentHash changes whenever the embedded text, the model or the requested vector size does.
func contentHash(model string, dims int, text string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", model, dims, text))))
}

// staleCandidates drops cached vectors made from other content and returns the indexes (at most limit) of
// candidates that need embedding.
func staleCandidates(cands []relatedCandidate, limit int) []int {
	var stale []int
	for i := range cands {
		if cands[i].vec != nil && cands[i].storedHash == cands[i].hash {
			continue
		}
		cands[i].vec = nil
		if len(stale) < limit {
			stale = append(stale, i)
		}
	}
	return stale
}

// semanticRelated re-ranks the trigram hits by embedding similarity against the caller's rows (sources is the
// scope-gated, user-scoped UNION from relatedSources).
//
// ponytail: looks at the caller's newest relatedCandidateCap rows, embeds at most relatedEmbedBatch uncached ones
// per call (a large library becomes fully semantic over a few calls; rows still uncached match by trigram only)
// and scans cosine in Go, titles x candidates. Add a backfill job and pgvector (ANN index) when one user's
// content outgrows that.
func semanticRelated(ctx context.Context, rt *Router, userID, sources string, titles, bodies, excludeIDs []string, trigram [][]relatedHit) ([][]relatedHit, error) {
	model, dims := rt.cfg.EmbedModel, rt.cfg.EmbedDims
	rows, err := rt.pool.Query(ctx, `SELECT u.kind, u.id::text, u.title, u."in", left(u.body, `+fmt.Sprint(relatedBodyChars)+`), coalesce(ce.content_hash, ''), ce.embedding
		FROM (`+sources+`) u
		LEFT JOIN content_embeddings ce ON ce.source_type = u.kind AND ce.source_id = u.id AND ce.model = $3
		WHERE u.id::text <> ALL($2::text[])
		ORDER BY u.ts DESC NULLS LAST LIMIT `+fmt.Sprint(relatedCandidateCap), userID, excludeIDs, model)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.semanticRelated: candidates: %w", err)
	}
	defer rows.Close()
	var cands []relatedCandidate
	for rows.Next() {
		var c relatedCandidate
		var body string
		if err := rows.Scan(&c.Kind, &c.ID, &c.Title, &c.In, &body, &c.storedHash, &c.vec); err != nil {
			return nil, fmt.Errorf("mcpconnect.semanticRelated: scan: %w", err)
		}
		c.text = embedText(c.Title, body)
		c.hash = contentHash(model, dims, c.text)
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("mcpconnect.semanticRelated: candidates: %w", err)
	}

	stale := staleCandidates(cands, relatedEmbedBatch)
	texts := make([]string, 0, len(titles)+len(stale))
	for i, t := range titles {
		body := ""
		if i < len(bodies) {
			body = bodies[i]
		}
		texts = append(texts, embedText(t, body))
	}
	for _, n := range stale {
		texts = append(texts, cands[n].text)
	}
	vecs, err := rt.embedder.Embed(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.semanticRelated: %w", err)
	}
	if len(vecs) != len(texts) {
		return nil, fmt.Errorf("mcpconnect.semanticRelated: embedder returned %d vectors for %d texts", len(vecs), len(texts))
	}
	if len(stale) > 0 {
		batch := &pgx.Batch{}
		for k, n := range stale {
			cands[n].vec = vecs[len(titles)+k]
			batch.Queue(`INSERT INTO content_embeddings (source_type, source_id, model, content_hash, embedding)
				VALUES ($1, $2::uuid, $3, $4, $5)
				ON CONFLICT (source_type, source_id, model) DO UPDATE
				SET content_hash = EXCLUDED.content_hash, embedding = EXCLUDED.embedding, updated_at = now()`,
				cands[n].Kind, cands[n].ID, model, cands[n].hash, cands[n].vec)
		}
		// The vectors are already in hand, so a failed cache write only costs a re-embed next call.
		if err := rt.pool.SendBatch(ctx, batch).Close(); err != nil {
			slog.WarnContext(ctx, "mcpconnect.semanticRelated: cache embeddings failed", "error", err)
		}
	}
	out := make([][]relatedHit, len(titles))
	for i := range titles {
		out[i] = rankRelated(vecs[i], cands, trigram[i], rt.cfg.EmbedDupThreshold, rt.cfg.EmbedRelThreshold)
	}
	return out, nil
}

// classifyRelated names how an existing item relates to a new title given its trigram and cosine scores:
// matchDuplicate, matchRelated, or "" for unrelated.
func classifyRelated(trigram, cosine, dupThreshold, relThreshold float64) string {
	switch {
	case cosine >= dupThreshold, trigram >= duplicateTrigram && cosine >= relThreshold:
		return matchDuplicate
	case cosine >= relThreshold, trigram > relatedThreshold:
		return matchRelated
	}
	return ""
}

// rankRelated classifies every candidate against one new title (query vector q, trigram hits trig) and returns
// the top relatedPerTitle, duplicates first.
func rankRelated(q []float32, cands []relatedCandidate, trig []relatedHit, dupThreshold, relThreshold float64) []relatedHit {
	trigram := make(map[string]float64, len(trig))
	for _, h := range trig {
		trigram[h.ID] = h.Score
	}
	out := []relatedHit{}
	seen := map[string]bool{}
	for _, c := range cands {
		cos, tg := cosine(q, c.vec), trigram[c.ID]
		match := classifyRelated(tg, cos, dupThreshold, relThreshold)
		if match == "" {
			continue
		}
		h := c.relatedHit
		h.Match, h.Score = match, max(cos, tg)
		out = append(out, h)
		seen[c.ID] = true
	}
	for _, h := range trig { // trigram hits older than the candidate cap
		if !seen[h.ID] {
			out = append(out, h)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		if da, db := out[a].Match == matchDuplicate, out[b].Match == matchDuplicate; da != db {
			return da
		}
		return out[a].Score > out[b].Score
	})
	return out[:min(len(out), relatedPerTitle)]
}

// cosine is 0 for a missing vector or one of another size (never a match).
func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot, na, nb = dot+x*y, na+x*x, nb+y*y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}

// journalCreateResult is save_journal_entry's create reply: the entry, its journal look-alikes, and look-alikes elsewhere.
type journalCreateResult struct {
	entries.CreateEntryResponse
	Related []relatedHit `json:"related"`
}

// describeHits lists hits for a message to the AI.
func describeHits(hs []relatedHit) string {
	labels := map[string]string{relatedPathItem: "an item in their path", relatedCourseModule: "a lesson in their course", relatedJournalEntry: "their journal entry"}
	seen := make([]string, len(hs))
	for n, h := range hs {
		seen[n] = fmt.Sprintf("%s %q (%s, id %s)", labels[h.Kind], h.Title, h.In, h.ID)
	}
	return strings.Join(seen, "; ")
}

// relatedWarnings words each title's hits as one warning for the AI to relay to the student.
func relatedWarnings(titles []string, hits [][]relatedHit) []string {
	out := []string{}
	for i, hs := range hits {
		if len(hs) > 0 {
			out = append(out, fmt.Sprintf("%q resembles %s. Tell the student; if it is the same thing, remove the new one (delete_path_items / delete_journal_entry) or point to the existing one instead of copying it.", titles[i], describeHits(hs)))
		}
	}
	return out
}

// duplicateError is non-nil when any entry of a batch (argument key) has a matchDuplicate hit; it names each.
func duplicateError(key string, hits [][]relatedHit) error {
	var errs []error
	for i, hs := range hits {
		var dups []relatedHit
		for _, h := range hs {
			if h.Match == matchDuplicate {
				dups = append(dups, h)
			}
		}
		if len(dups) > 0 {
			errs = append(errs, batchErrors(key, i, map[string]string{"title": "the student already has " + describeHits(dups)}))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("nothing was added: some entries duplicate existing content. Point the student to the existing content, or pass allow_duplicate=true only if they confirm they want a second copy.\n%w", errors.Join(errs...))
}
