package dedupe

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

const (
	scanCap       = 3000
	embedPairCap  = 1500
	maxNewPerScan = 300

	scanTrigram = 0.5
)

var reasonRank = map[string]int{ReasonSameTitle: 4, ReasonSimilarMeaning: 3, ReasonSimilarTitle: 2, ReasonSharedTerms: 1}

type scanDoc struct {
	id, title, tag, path string
}

type found struct {
	kind, a, b     string
	score          float64
	reason, detail string
}

type pairSet map[[2]string]found

func (p pairSet) add(f found) {
	if f.a > f.b {
		f.a, f.b = f.b, f.a
	}
	k := [2]string{f.a, f.b}
	if old, ok := p[k]; ok && reasonRank[old.reason] >= reasonRank[f.reason] {
		return
	}
	p[k] = f
}

func (m *Matcher) Scan(ctx context.Context, userID string) (int, error) {
	entries, err := scanDocs(ctx, m.pool,
		`SELECT id::text, title, '', '' FROM entries WHERE user_id = $1 AND entry_type = 'journal'
		  ORDER BY entry_date DESC, created_at DESC LIMIT $2`, userID)
	if err != nil {
		return 0, err
	}
	items, err := scanDocs(ctx, m.pool,
		`SELECT si.id::text, si.title, si.topic_tag, si.path_id::text FROM path_items si
		   JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $1 AND up.role = 'owner'
		   JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
		  ORDER BY si.created_at DESC LIMIT $2`, userID)
	if err != nil {
		return 0, err
	}

	pairs := pairSet{}
	textPairs(CandEntry, entries, m.cfg.TermOverlap, pairs)
	textPairs(CandPathItem, items, m.cfg.TermOverlap, pairs)
	if m.emb != nil {
		if err := m.meaningPairs(ctx, userID, KindJournalEntry, CandEntry, entries, pairs); err != nil {
			slog.WarnContext(ctx, "dedupe.Scan: embeddings unavailable, skipping meaning pairs", "error", err)
		} else if err := m.meaningPairs(ctx, userID, KindPathItem, CandPathItem, items, pairs); err != nil {
			slog.WarnContext(ctx, "dedupe.Scan: embeddings unavailable, skipping meaning pairs", "error", err)
		}
	}
	cats, err := loadCategories(ctx, m.pool, userID)
	if err != nil {
		return 0, err
	}
	categoryPairs(cats, pairs)

	list := make([]found, 0, len(pairs))
	for _, f := range pairs {
		list = append(list, f)
	}
	sort.Slice(list, func(a, b int) bool {
		if list[a].score != list[b].score {
			return list[a].score > list[b].score
		}
		return list[a].a+list[a].b < list[b].a+list[b].b
	})
	batch := &pgx.Batch{}
	for _, f := range list[:min(len(list), maxNewPerScan)] {
		a, b := f.a, f.b
		batch.Queue(`INSERT INTO duplicate_candidates (user_id, kind, a_id, b_id, score, reason, detail)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (user_id, kind, a_id, b_id) DO UPDATE
			  SET score = EXCLUDED.score, reason = EXCLUDED.reason, detail = EXCLUDED.detail
			WHERE duplicate_candidates.status = 'pending' AND EXCLUDED.score > duplicate_candidates.score`,
			userID, f.kind, a, b, f.score, f.reason, f.detail)
	}
	batch.Queue(`INSERT INTO dedupe_scans (user_id) VALUES ($1) ON CONFLICT (user_id) DO UPDATE SET scanned_at = now()`, userID)
	if err := m.pool.SendBatch(ctx, batch).Close(); err != nil {
		return 0, fmt.Errorf("dedupe.Scan: record: %w", err)
	}
	return Count(ctx, m.pool, userID, []string{CandEntry, CandPathItem, CandCategory})
}

func scanDocs(ctx context.Context, db DB, sql, userID string) ([]scanDoc, error) {
	rows, err := db.Query(ctx, sql, userID, scanCap)
	if err != nil {
		return nil, fmt.Errorf("dedupe.Scan: load: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (scanDoc, error) {
		var d scanDoc
		err := r.Scan(&d.id, &d.title, &d.tag, &d.path)
		return d, err
	})
	if err != nil {
		return nil, fmt.Errorf("dedupe.Scan: load: %w", err)
	}
	return out, nil
}

func skipPair(a, b scanDoc) bool {
	if a.tag != "" && a.tag == b.tag && a.path != b.path {
		return true
	}
	return numbersDiffer(a.title, b.title)
}

func textPairs(kind string, docs []scanDoc, termOverlap float64, pairs pairSet) {
	keys := make([]string, len(docs))
	grams := make([]map[string]bool, len(docs))
	for i, d := range docs {
		keys[i], grams[i] = Norm(d.title), trigrams(d.title)
	}
	for i := range docs {
		for j := i + 1; j < len(docs); j++ {
			if skipPair(docs[i], docs[j]) {
				continue
			}
			if keys[i] != "" && keys[i] == keys[j] {
				pairs.add(found{kind: kind, a: docs[i].id, b: docs[j].id, score: 1, reason: ReasonSameTitle})
				continue
			}
			if s := trigramSimilarity(grams[i], grams[j]); s >= scanTrigram {
				pairs.add(found{kind: kind, a: docs[i].id, b: docs[j].id, score: round2(s), reason: ReasonSimilarTitle})
			}
		}
	}
	termPairs(kind, docs, termOverlap, pairs)
}

func termPairs(kind string, docs []scanDoc, threshold float64, pairs pairSet) {
	n := len(docs)
	if n < 2 {
		return
	}
	docTerms := make([][]string, n)
	posting := map[string][]int{}
	for i, d := range docs {
		docTerms[i] = terms(d.title)
		for _, t := range docTerms[i] {
			posting[t] = append(posting[t], i)
		}
	}
	idf := func(t string) float64 { return math.Log(float64(n+1) / float64(len(posting[t]))) }
	weight := func(ts []string) float64 {
		w := 0.0
		for _, t := range ts {
			w += idf(t)
		}
		return w
	}
	rare := max(2, n/50)
	seen := map[[2]int]bool{}
	for _, ids := range posting {
		if len(ids) < 2 || len(ids) > rare {
			continue
		}
		for x := 0; x < len(ids); x++ {
			for y := x + 1; y < len(ids); y++ {
				i, j := ids[x], ids[y]
				if seen[[2]int{i, j}] || skipPair(docs[i], docs[j]) {
					continue
				}
				seen[[2]int{i, j}] = true
				var shared []string
				for _, s := range docTerms[i] {
					if len(posting[s]) >= 2 && containsStr(docTerms[j], s) {
						shared = append(shared, s)
					}
				}
				denom := min(weight(docTerms[i]), weight(docTerms[j]))
				if denom == 0 {
					continue
				}
				if score := weight(shared) / denom; score >= threshold {
					sort.Strings(shared)
					pairs.add(found{kind: kind, a: docs[i].id, b: docs[j].id, score: round2(0.9 * score),
						reason: ReasonSharedTerms, detail: strings.Join(shared, ", ")})
				}
			}
		}
	}
}

func (m *Matcher) meaningPairs(ctx context.Context, userID, kind, candKind string, docs []scanDoc, pairs pairSet) error {
	if len(docs) < 2 {
		return nil
	}
	byID := make(map[string]scanDoc, len(docs))
	for _, d := range docs {
		byID[d.id] = d
	}
	cands, err := m.loadCandidates(ctx, userID, strings.Join(sources([]string{kind}), ""), nil, embedPairCap)
	if err != nil {
		return err
	}
	if _, err := m.embed(ctx, nil, cands); err != nil {
		return err
	}
	var own []candidate
	for _, c := range cands {
		if _, ok := byID[c.ID]; ok && c.vec != nil {
			own = append(own, c)
		}
	}
	for i := range own {
		for j := i + 1; j < len(own); j++ {
			if skipPair(byID[own[i].ID], byID[own[j].ID]) {
				continue
			}
			if cos := cosine(own[i].vec, own[j].vec); cos >= m.cfg.RelThreshold {
				pairs.add(found{kind: candKind, a: own[i].ID, b: own[j].ID, score: round2(cos), reason: ReasonSimilarMeaning})
			}
		}
	}
	return nil
}

func categoryPairs(cats []categoryUse, pairs pairSet) {
	for i := range cats {
		for j := i + 1; j < len(cats); j++ {
			exact, similar := sameName(cats[i].Name, cats[j].Name)
			switch {
			case exact:
				pairs.add(found{kind: CandCategory, a: cats[i].Name, b: cats[j].Name, score: 1, reason: ReasonSameName})
			case similar:
				pairs.add(found{kind: CandCategory, a: cats[i].Name, b: cats[j].Name, score: 0.7, reason: ReasonSimilarName})
			}
		}
	}
}

func trigrams(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		r := []rune("  " + w + " ")
		for i := 0; i+3 <= len(r); i++ {
			out[string(r[i:i+3])] = true
		}
	}
	return out
}

func trigramSimilarity(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	shared := 0
	for g := range a {
		if b[g] {
			shared++
		}
	}
	return float64(shared) / float64(len(a)+len(b)-shared)
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

func StaleUsers(ctx context.Context, db DB, limit int) ([]string, error) {
	rows, err := db.Query(ctx,
		`SELECT u.id::text FROM users u
		   LEFT JOIN dedupe_scans s ON s.user_id = u.id
		  WHERE (s.scanned_at IS NULL OR s.scanned_at < now() - interval '20 hours')
		    AND (EXISTS (SELECT 1 FROM entries e WHERE e.user_id = u.id AND e.entry_type = 'journal'
		                  AND (s.scanned_at IS NULL OR e.updated_at > s.scanned_at))
		      OR EXISTS (SELECT 1 FROM user_paths up JOIN path_items pi ON pi.path_id = up.path_id
		                  WHERE up.user_id = u.id AND up.role = 'owner'
		                    AND (s.scanned_at IS NULL OR pi.created_at > s.scanned_at)))
		  ORDER BY s.scanned_at NULLS FIRST
		  LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("dedupe.StaleUsers: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("dedupe.StaleUsers: %w", err)
	}
	return out, nil
}
