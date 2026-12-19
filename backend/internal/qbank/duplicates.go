package qbank

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/topics"
)

const (
	maxMerges        = 200
	maxDropsPerMerge = 50
	undoLabel        = "merge_questions"
)

var dupeCopySuffix = regexp.MustCompile(`\s*\(\d+\)\s*$`)

var importanceOrder = map[string]int{"low": 0, "medium": 1, "high": 2, "critical": 3}

type DuplicateItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Attempts int    `json:"attempts"`
}

type DuplicateGroup struct {
	Concept   string          `json:"concept"`
	Keep      string          `json:"keep"`
	Questions []DuplicateItem `json:"questions"`
}

type QuestionMerge struct {
	Keep string   `json:"keep"`
	Drop []string `json:"drop"`
}

type Merged struct {
	Groups  int `json:"groups"`
	Removed int `json:"removed"`
}

type dupRow struct {
	DuplicateItem
	concept   string
	answerLen int
}

func (s *Service) Duplicates(ctx context.Context, userID string) ([]DuplicateGroup, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT q.id, q.title, q.concept_key, length(q.answer),
		        (SELECT count(*) FROM learning_question_attempts a WHERE a.question_id = q.id)
		   FROM learning_questions q WHERE q.user_id = $1 ORDER BY q.concept_key, q.created_at, q.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("qbank duplicates: %w", err)
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (dupRow, error) {
		var d dupRow
		err := r.Scan(&d.ID, &d.Title, &d.concept, &d.answerLen, &d.Attempts)
		return d, err
	})
	if err != nil {
		return nil, fmt.Errorf("qbank duplicates: %w", err)
	}
	groups := map[string][]dupRow{}
	var order []string
	for _, d := range all {
		k := d.concept + "|" + Fingerprint(dupeCopySuffix.ReplaceAllString(d.Title, ""))
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], d)
	}
	out := []DuplicateGroup{}
	for _, k := range order {
		g := groups[k]
		if len(g) < 2 {
			continue
		}
		slices.SortStableFunc(g, func(a, b dupRow) int {
			if a.Attempts != b.Attempts {
				return b.Attempts - a.Attempts
			}
			return b.answerLen - a.answerLen
		})
		grp := DuplicateGroup{Concept: g[0].concept, Keep: g[0].ID}
		for _, d := range g {
			grp.Questions = append(grp.Questions, d.DuplicateItem)
		}
		out = append(out, grp)
	}
	return out, nil
}

func (s *Service) MergeAllDuplicates(ctx context.Context, userID string) (Merged, error) {
	groups, err := s.Duplicates(ctx, userID)
	if err != nil || len(groups) == 0 {
		return Merged{}, err
	}
	if len(groups) > maxMerges {
		groups = groups[:maxMerges]
	}
	merges := make([]QuestionMerge, len(groups))
	for i, g := range groups {
		merges[i].Keep = g.Keep
		for _, q := range g.Questions[1:] {
			merges[i].Drop = append(merges[i].Drop, q.ID)
		}
	}
	return s.MergeQuestions(ctx, userID, merges)
}

type mergeRow struct {
	id, concept, point, answer, notes, importance string
	takeaways                                     []string
	starred                                       bool
}

func loadMergeRows(ctx context.Context, tx pgx.Tx, userID string, ids []string) (map[string]mergeRow, error) {
	rows, err := tx.Query(ctx,
		`SELECT q.id, q.concept_key, q.point_key, q.answer, `+topics.QuestionNoteSQL("q")+`, q.importance, q.takeaways, q.starred
		   FROM learning_questions q WHERE q.user_id = $1 AND q.id = ANY($2::uuid[]) FOR UPDATE OF q`, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (mergeRow, error) {
		var m mergeRow
		err := r.Scan(&m.id, &m.concept, &m.point, &m.answer, &m.notes, &m.importance, &m.takeaways, &m.starred)
		return m, err
	})
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}
	out := make(map[string]mergeRow, len(list))
	for _, m := range list {
		out[m.id] = m
	}
	return out, nil
}

func (s *Service) MergeQuestions(ctx context.Context, userID string, merges []QuestionMerge) (Merged, error) {
	var out Merged
	if userID == "" || len(merges) == 0 || len(merges) > maxMerges {
		return out, fmt.Errorf("%w: 1-%d merges required", ErrInvalid, maxMerges)
	}
	var ids []string
	for i, m := range merges {
		if m.Keep == "" || len(m.Drop) == 0 || len(m.Drop) > maxDropsPerMerge || slices.Contains(m.Drop, m.Keep) {
			return out, fmt.Errorf("%w: merges[%d] needs a keep id and 1-%d other ids", ErrInvalid, i, maxDropsPerMerge)
		}
		ids = append(append(ids, m.Keep), m.Drop...)
	}
	// An id may appear once: a row that is both dropped and kept, or dropped twice, makes a chained merge fold a deleted row.
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			return out, fmt.Errorf("%w: question %s appears more than once", ErrInvalid, id)
		}
		seen[id] = struct{}{}
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		rows, err := loadMergeRows(ctx, tx, userID, ids)
		if err != nil {
			return err
		}
		var concepts []string
		for _, id := range ids {
			r, ok := rows[id]
			if !ok {
				return fmt.Errorf("%w: question %s", ErrNotFound, id)
			}
			concepts = append(concepts, r.concept)
		}
		if err := s.know.PrepareUndo(ctx, tx, userID, undoLabel, concepts); err != nil {
			return err
		}
		out = Merged{}
		for _, m := range merges {
			keep := rows[m.Keep]
			for _, d := range m.Drop {
				drop := rows[d]
				if err := s.foldQuestion(ctx, tx, userID, &keep, drop); err != nil {
					return err
				}
				out.Removed++
			}
			if err := writeMerged(ctx, tx, userID, keep); err != nil {
				return err
			}
			out.Groups++
		}
		return nil
	})
	if err != nil {
		return Merged{}, fmt.Errorf("qbank merge: %w", err)
	}
	return out, nil
}

func (s *Service) foldQuestion(ctx context.Context, tx pgx.Tx, userID string, keep *mergeRow, drop mergeRow) error {
	for _, st := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE learning_question_attempts SET question_id = $3 WHERE user_id = $1 AND question_id = $2`, []any{userID, drop.id, keep.id}},
		{`UPDATE learning_jd_questions j SET question_id = $2 WHERE j.question_id = $1
		   AND NOT EXISTS (SELECT 1 FROM learning_jd_questions k WHERE k.analysis_id = j.analysis_id AND k.question_id = $2)`, []any{drop.id, keep.id}},
		{`DELETE FROM learning_jd_questions WHERE question_id = $1`, []any{drop.id}},
		{`DELETE FROM concept_sections WHERE user_id = $1 AND fingerprint = $2`, []any{userID, topics.QuestionNoteFP(drop.id)}},
		{`DELETE FROM learning_questions WHERE user_id = $1 AND id = $2`, []any{userID, drop.id}},
	} {
		if _, err := tx.Exec(ctx, st.sql, st.args...); err != nil {
			return fmt.Errorf("fold question: %w", err)
		}
	}
	if drop.concept != keep.concept || drop.point != keep.point {
		if err := s.know.MergePointsIn(ctx, tx, userID, drop.concept, drop.point, keep.concept, keep.point); err != nil {
			return err
		}
	}
	if len(drop.answer) > len(keep.answer) {
		keep.answer = drop.answer
	}
	for _, t := range drop.takeaways {
		if len(keep.takeaways) < maxTakeaways && !slices.Contains(keep.takeaways, t) {
			keep.takeaways = append(keep.takeaways, t)
		}
	}
	if n := strings.TrimSpace(drop.notes); n != "" && !strings.Contains(keep.notes, n) {
		keep.notes = strings.TrimSpace(keep.notes + "\n\n" + n)
	}
	keep.starred = keep.starred || drop.starred
	if importanceOrder[drop.importance] > importanceOrder[keep.importance] {
		keep.importance = drop.importance
	}
	return nil
}

func writeMerged(ctx context.Context, tx pgx.Tx, userID string, k mergeRow) error {
	if k.takeaways == nil {
		k.takeaways = []string{}
	}
	tag, err := tx.Exec(ctx,
		`UPDATE learning_questions SET answer = $3, takeaways = $4, starred = $5, importance = $6, updated_at = now()
		  WHERE user_id = $1 AND id = $2`,
		userID, k.id, k.answer, k.takeaways, k.starred, k.importance)
	if err != nil {
		return fmt.Errorf("write merged question: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("%w: kept question %s is gone", ErrNotFound, k.id)
	}
	if err := topics.SaveQuestionNote(ctx, tx, userID, k.id, k.notes); err != nil {
		return fmt.Errorf("write merged question: %w", err)
	}
	return nil
}
