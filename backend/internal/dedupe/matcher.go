package dedupe

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/llm"

	"github.com/mindforge/backend/internal/config"
)

const (
	KindPathItem     = "path_item"
	KindCourseModule = "course_module"
	KindJournalEntry = "journal_entry"
)

const (
	MatchDuplicate = "duplicate"
	MatchRelated   = "related"
)

const (
	relatedThreshold = 0.3
	duplicateTrigram = 0.6
	relatedPerTitle  = 3

	relatedCandidateCap = 2000
	relatedEmbedBatch   = 100
	relatedBodyChars    = 500
)

type Hit struct {
	Kind  string  `json:"kind"`
	ID    string  `json:"id"`
	Title string  `json:"title"`
	In    string  `json:"in"`
	Score float64 `json:"score"`
	Match string  `json:"match"`

	Certain bool `json:"-"`
	cosine  float64
}

type Config struct {
	Model string
	Dims  int

	DupThreshold, RelThreshold float64
	AutoThreshold              float64
	AutoLink                   bool
	TermOverlap                float64
}

func ConfigFrom(c *config.Config) Config {
	if c == nil {
		return Config{}
	}
	return Config{Model: c.EmbedModel, Dims: c.EmbedDims, DupThreshold: c.EmbedDupThreshold,
		RelThreshold: c.EmbedRelThreshold, AutoThreshold: c.EmbedAutoThreshold,
		AutoLink: c.DedupeAutoLink, TermOverlap: c.DedupeTermOverlap}
}

func (m *Matcher) Config() Config { return m.cfg }

type Matcher struct {
	pool *pgxpool.Pool
	emb  llm.Embedder
	cfg  Config
}

func NewMatcher(pool *pgxpool.Pool, emb llm.Embedder, cfg Config) *Matcher {
	return &Matcher{pool: pool, emb: emb, cfg: cfg}
}

func sources(kinds []string) []string {
	var parts []string
	for _, k := range kinds {
		switch k {
		case KindPathItem:
			parts = append(parts, `SELECT 'path_item' AS kind, pi.id, pi.title, p.name AS "in", coalesce(pi.description, '') AS body, pi.created_at AS ts
			FROM user_paths up
			JOIN path_items pi ON pi.path_id = up.path_id
			JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
			WHERE up.user_id = $1`)
		case KindCourseModule:
			parts = append(parts, `SELECT 'course_module' AS kind, m.id, m.title, c.title AS "in", coalesce(m.content_body, '') AS body, m.created_at AS ts
			FROM enrollments e
			JOIN courses c ON c.id = e.course_id
			JOIN course_modules m ON m.course_id = c.id AND m.deleted_at IS NULL
			WHERE e.user_id = $1`)
		case KindJournalEntry:
			parts = append(parts, `SELECT 'journal_entry' AS kind, en.id, en.title, concat_ws(' / ', en.category, en.subcategory) AS "in", coalesce(en.content, '') AS body, en.created_at AS ts
			FROM entries en
			WHERE en.entry_type = 'journal' AND en.user_id = $1`)
		}
	}
	return parts
}

func (m *Matcher) Find(ctx context.Context, userID string, kinds, titles, bodies, excludeIDs []string) ([][]Hit, error) {
	out := make([][]Hit, len(titles))
	for i := range out {
		out[i] = []Hit{}
	}
	parts := sources(kinds)
	if len(parts) == 0 || len(titles) == 0 {
		return out, nil
	}
	if excludeIDs == nil {
		excludeIDs = []string{}
	}
	src := strings.Join(parts, " UNION ALL ")
	rows, err := m.pool.Query(ctx, `SELECT t.ord::int - 1, h.kind, h.id::text, h.title, h."in", h.score
		FROM unnest($3::text[]) WITH ORDINALITY AS t(title, ord)
		CROSS JOIN LATERAL (
			SELECT u.kind, u.id, u.title, u."in", similarity(u.title, t.title) AS score
			FROM (`+src+`) u
			WHERE u.id::text <> ALL($2::text[]) AND (similarity(u.title, t.title) > $4 OR lower(u.title) = lower(t.title))
			ORDER BY score DESC LIMIT `+fmt.Sprint(relatedPerTitle)+`
		) h
		ORDER BY t.ord, h.score DESC`, userID, excludeIDs, titles, relatedThreshold)
	if err != nil {
		return nil, fmt.Errorf("dedupe.Find: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		h := Hit{Match: MatchRelated}
		if err := rows.Scan(&i, &h.Kind, &h.ID, &h.Title, &h.In, &h.Score); err != nil {
			return nil, fmt.Errorf("dedupe.Find: scan: %w", err)
		}
		out[i] = append(out[i], h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("dedupe.Find: %w", err)
	}
	semantic := false
	if m.emb != nil {
		hits, err := m.semantic(ctx, userID, src, titles, bodies, excludeIDs, out)
		if err != nil {
			slog.WarnContext(ctx, "dedupe.Find: embeddings unavailable, using trigram matches", "error", err)
		} else {
			out, semantic = hits, true
		}
	}
	if !semantic {
		for i := range out {
			for j := range out[i] {
				if out[i][j].Score >= duplicateTrigram {
					out[i][j].Match = MatchDuplicate
				}
			}
		}
	}
	for i := range out {
		out[i] = settle(titles[i], out[i], m.cfg.AutoThreshold)
	}
	return out, nil
}

func settle(title string, hs []Hit, auto float64) []Hit {
	key := Norm(title)
	for i := range hs {
		h := &hs[i]
		if numbersDiffer(title, h.Title) {
			h.Match, h.Certain = MatchRelated, false
			continue
		}
		if Norm(h.Title) == key || (auto > 0 && h.cosine >= auto) {
			h.Match, h.Certain = MatchDuplicate, true
		}
	}
	sortHits(hs)
	return hs
}

func sortHits(hs []Hit) {
	sort.SliceStable(hs, func(a, b int) bool {
		if ca, cb := hs[a].Certain, hs[b].Certain; ca != cb {
			return ca
		}
		if da, db := hs[a].Match == MatchDuplicate, hs[b].Match == MatchDuplicate; da != db {
			return da
		}
		return hs[a].Score > hs[b].Score
	})
}

type candidate struct {
	Hit
	text       string
	hash       string
	storedHash string
	vec        []float32
}

func embedText(title, body string) string {
	if r := []rune(body); len(r) > relatedBodyChars {
		body = string(r[:relatedBodyChars])
	}
	return strings.TrimSpace(title + "\n" + body)
}

func contentHash(model string, dims int, text string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", model, dims, text))))
}

func staleCandidates(cands []candidate, limit int) []int {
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

func (m *Matcher) loadCandidates(ctx context.Context, userID, src string, excludeIDs []string, limit int) ([]candidate, error) {
	if excludeIDs == nil {
		excludeIDs = []string{}
	}
	rows, err := m.pool.Query(ctx, `SELECT u.kind, u.id::text, u.title, u."in", left(u.body, `+fmt.Sprint(relatedBodyChars)+`), coalesce(ce.content_hash, ''), ce.embedding
		FROM (`+src+`) u
		LEFT JOIN content_embeddings ce ON ce.source_type = u.kind AND ce.source_id = u.id AND ce.model = $3
		WHERE u.id::text <> ALL($2::text[])
		ORDER BY u.ts DESC NULLS LAST LIMIT `+fmt.Sprint(limit), userID, excludeIDs, m.cfg.Model)
	if err != nil {
		return nil, fmt.Errorf("candidates: %w", err)
	}
	defer rows.Close()
	var cands []candidate
	for rows.Next() {
		var c candidate
		var body string
		if err := rows.Scan(&c.Kind, &c.ID, &c.Title, &c.In, &body, &c.storedHash, &c.vec); err != nil {
			return nil, fmt.Errorf("candidates: scan: %w", err)
		}
		c.text = embedText(c.Title, body)
		c.hash = contentHash(m.cfg.Model, m.cfg.Dims, c.text)
		cands = append(cands, c)
	}
	return cands, rows.Err()
}

func (m *Matcher) embed(ctx context.Context, extra []string, cands []candidate) ([][]float32, error) {
	stale := staleCandidates(cands, relatedEmbedBatch)
	texts := append([]string{}, extra...)
	for _, n := range stale {
		texts = append(texts, cands[n].text)
	}
	if len(texts) == 0 {
		return nil, nil
	}
	vecs, err := m.emb.Embed(ctx, texts)
	if err != nil {
		return nil, err
	}
	if len(vecs) != len(texts) {
		return nil, fmt.Errorf("embedder returned %d vectors for %d texts", len(vecs), len(texts))
	}
	if len(stale) > 0 {
		batch := &pgx.Batch{}
		for k, n := range stale {
			cands[n].vec = vecs[len(extra)+k]
			batch.Queue(`INSERT INTO content_embeddings (source_type, source_id, model, content_hash, embedding)
				VALUES ($1, $2::uuid, $3, $4, $5)
				ON CONFLICT (source_type, source_id, model) DO UPDATE
				SET content_hash = EXCLUDED.content_hash, embedding = EXCLUDED.embedding, updated_at = now()`,
				cands[n].Kind, cands[n].ID, m.cfg.Model, cands[n].hash, cands[n].vec)
		}
		if err := m.pool.SendBatch(ctx, batch).Close(); err != nil {
			slog.WarnContext(ctx, "dedupe: cache embeddings failed", "error", err)
		}
	}
	return vecs[:len(extra)], nil
}

func (m *Matcher) semantic(ctx context.Context, userID, src string, titles, bodies, excludeIDs []string, trigram [][]Hit) ([][]Hit, error) {
	cands, err := m.loadCandidates(ctx, userID, src, excludeIDs, relatedCandidateCap)
	if err != nil {
		return nil, fmt.Errorf("dedupe.semantic: %w", err)
	}
	queries := make([]string, len(titles))
	for i, t := range titles {
		body := ""
		if i < len(bodies) {
			body = bodies[i]
		}
		queries[i] = embedText(t, body)
	}
	vecs, err := m.embed(ctx, queries, cands)
	if err != nil {
		return nil, fmt.Errorf("dedupe.semantic: %w", err)
	}
	out := make([][]Hit, len(titles))
	for i := range titles {
		out[i] = rankRelated(vecs[i], cands, trigram[i], m.cfg.DupThreshold, m.cfg.RelThreshold)
	}
	return out, nil
}

func classifyRelated(trigram, cos, dupThreshold, relThreshold float64) string {
	switch {
	case cos >= dupThreshold, trigram >= duplicateTrigram && cos >= relThreshold:
		return MatchDuplicate
	case cos >= relThreshold, trigram > relatedThreshold:
		return MatchRelated
	}
	return ""
}

func rankRelated(q []float32, cands []candidate, trig []Hit, dupThreshold, relThreshold float64) []Hit {
	trigram := make(map[string]float64, len(trig))
	for _, h := range trig {
		trigram[h.ID] = h.Score
	}
	out := []Hit{}
	seen := map[string]bool{}
	for _, c := range cands {
		cos, tg := cosine(q, c.vec), trigram[c.ID]
		match := classifyRelated(tg, cos, dupThreshold, relThreshold)
		if match == "" {
			continue
		}
		h := c.Hit
		h.Match, h.Score, h.cosine = match, max(cos, tg), cos
		out = append(out, h)
		seen[c.ID] = true
	}
	for _, h := range trig {
		if !seen[h.ID] {
			out = append(out, h)
		}
	}
	sortHits(out)
	return out[:min(len(out), relatedPerTitle)]
}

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

func TopDuplicate(hits []Hit, kind string) *Hit {
	for i := range hits {
		if hits[i].Kind == kind && hits[i].Match == MatchDuplicate {
			return &hits[i]
		}
	}
	return nil
}

func (h Hit) Reason(title string) string {
	switch {
	case Norm(h.Title) == Norm(title):
		return ReasonSameTitle
	case h.cosine > 0:
		return ReasonSimilarMeaning
	default:
		return ReasonSimilarTitle
	}
}
