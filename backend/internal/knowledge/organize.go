package knowledge

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/topics"
)

const (
	MaxMoves          = 500
	maxNotebookPoints = 2000
)

// Notebook is every point of a learner, compact: subject -> concept -> [ref, label, status].
type Notebook struct {
	Subjects        map[string]map[string][][3]any `json:"subjects"`
	Points          int                            `json:"points"`
	Truncated       bool                           `json:"truncated,omitempty"`
	Dupes           [][]int                        `json:"dupes,omitempty"`
	NoteOnly        map[string]int                 `json:"note_only,omitempty"`
	SimilarSubjects [][]string                     `json:"similar_subjects,omitempty"`
}

// Notebook returns the whole notebook, or one subject of it.
func (s *Service) Notebook(ctx context.Context, userID, subject string) (Notebook, error) {
	out := Notebook{Subjects: map[string]map[string][][3]any{}}
	rows, err := s.pool.Query(ctx,
		`SELECT cluster_key, concept_key, ref, label, status FROM user_concept_state
		  WHERE user_id = $1 AND ($2 = '' OR cluster_key = $2)
		  ORDER BY cluster_key, concept_key, ref LIMIT $3`, userID, subject, maxNotebookPoints+1)
	if err != nil {
		return out, fmt.Errorf("knowledge notebook: %w", err)
	}
	var sub, concept, label, status string
	var ref int
	_, err = pgx.ForEachRow(rows, []any{&sub, &concept, &ref, &label, &status}, func() error {
		if out.Points == maxNotebookPoints {
			out.Truncated = true
			return nil
		}
		if out.Subjects[sub] == nil {
			out.Subjects[sub] = map[string][][3]any{}
		}
		out.Subjects[sub][concept] = append(out.Subjects[sub][concept], [3]any{ref, label, status})
		out.Points++
		return nil
	})
	if err != nil {
		return out, fmt.Errorf("knowledge notebook: %w", err)
	}
	out.Dupes = notebookDupes(out)
	if subject != "" {
		rows, err := s.pool.Query(ctx,
			`SELECT concept_key, count(*)::int FROM concept_sections cs
			  WHERE user_id = $1 AND subject = $2 AND NOT EXISTS (
			    SELECT 1 FROM user_concept_state p WHERE p.user_id = $1 AND p.concept_key = cs.concept_key)
			  GROUP BY concept_key`, userID, subject)
		if err != nil {
			return out, fmt.Errorf("knowledge notebook notes: %w", err)
		}
		var c string
		var n int
		if _, err = pgx.ForEachRow(rows, []any{&c, &n}, func() error {
			if out.NoteOnly == nil {
				out.NoteOnly = map[string]int{}
			}
			out.NoteOnly[c] = n
			return nil
		}); err != nil {
			return out, fmt.Errorf("knowledge notebook notes: %w", err)
		}
	}
	if subject == "" {
		out.SimilarSubjects = similarSubjects(sortedKeys(out.Subjects))
	}
	return out, nil
}

// Move changes where one point lives or what it is called; empty fields stay.
type Move struct {
	Ref     int    `json:"r"`
	Subject string `json:"subject,omitempty"`
	Concept string `json:"concept,omitempty"`
	Label   string `json:"label,omitempty"`
}

type Organized struct {
	Changed int `json:"changed"`
	Merged  int `json:"merged"`
}

type placed struct{ concept, point, subject, label string }

// Organize applies every move in one transaction. History, review schedule and
// saved questions follow the point; a point that lands on its twin is merged.
func (s *Service) Organize(ctx context.Context, userID string, moves []Move) (Organized, error) {
	var out Organized
	if userID == "" || len(moves) == 0 || len(moves) > MaxMoves {
		return out, fmt.Errorf("%w: 1-%d moves required", ErrInvalid, MaxMoves)
	}
	for i, m := range moves {
		m.Subject, m.Concept, m.Label = strings.TrimSpace(m.Subject), strings.TrimSpace(m.Concept), strings.TrimSpace(m.Label)
		if utf8.RuneCountInString(m.Subject) > MaxConceptRunes || utf8.RuneCountInString(m.Concept) > MaxConceptRunes ||
			utf8.RuneCountInString(m.Label) > MaxLabelRunes {
			return out, fmt.Errorf("%w: moves[%d]: subject and concept take %d characters, label %d", ErrInvalid, i, MaxConceptRunes, MaxLabelRunes)
		}
		if err := checkTopicName(m.Concept); err != nil {
			return out, fmt.Errorf("moves[%d]: %w", i, err)
		}
		moves[i] = m
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		out, err = s.organizeIn(ctx, tx, userID, moves)
		return err
	})
	if err != nil {
		return Organized{}, fmt.Errorf("knowledge organize: %w", err)
	}
	return out, nil
}

// organizeIn applies validated moves inside the caller's transaction.
func (s *Service) organizeIn(ctx context.Context, tx pgx.Tx, userID string, moves []Move) (Organized, error) {
	var out Organized
	from := make([]placed, len(moves))
	var locks [][2]string
	for i, m := range moves {
		p := &from[i]
		if err := tx.QueryRow(ctx,
			`SELECT concept_key, point_key, cluster_key, label FROM user_concept_state WHERE user_id = $1 AND ref = $2`,
			userID, m.Ref).Scan(&p.concept, &p.point, &p.subject, &p.label); err != nil {
			return out, fmt.Errorf("%w: no point with r=%d (%v)", ErrNotFound, m.Ref, err)
		}
		locks = append(locks, [2]string{p.concept, p.point})
		if m.Concept != "" {
			locks = append(locks, [2]string{m.Concept, p.point})
		}
	}
	slices.SortFunc(locks, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	for _, k := range slices.Compact(locks) {
		if err := lockPoint(ctx, tx, userID, k[0], k[1]); err != nil {
			return out, err
		}
	}
	emptied := map[string]string{}
	for i, m := range moves {
		p := from[i]
		concept, subject, point := p.concept, m.Subject, p.point
		if m.Concept != "" && m.Concept != p.concept {
			concept = m.Concept
			emptied[p.concept] = concept
			if subject == "" {
				home, err := s.repo.conceptSubject(ctx, tx, userID, concept)
				if err != nil {
					return out, err
				}
				if subject = home; home == concept {
					subject = p.subject
				}
			}
			into, merged, err := s.movePoint(ctx, tx, userID, p, concept)
			if err != nil {
				return out, err
			}
			if merged {
				out.Merged++
			}
			point = into
		}
		if m.Label != "" {
			twin, err := s.repo.twin(ctx, tx, userID, concept, m.Label, point)
			if err != nil {
				return out, err
			}
			if twin != "" {
				if err := s.mergeInto(ctx, tx, userID, placed{concept: concept, point: point}, concept, twin); err != nil {
					return out, err
				}
				out.Merged++
				point = twin
			}
			if _, err := tx.Exec(ctx, `UPDATE user_concept_state SET label = $4, version = version + 1, updated_at = now()
				WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`, userID, concept, point, m.Label); err != nil {
				return out, fmt.Errorf("relabel: %w", err)
			}
		}
		// A concept has one subject, so the change covers all of it.
		if subject != "" {
			for _, q := range []string{
				`UPDATE user_concept_state SET cluster_key = $3, version = version + 1, updated_at = now()
				  WHERE user_id = $1 AND concept_key = $2 AND cluster_key <> $3`,
				`UPDATE concept_sections SET subject = $3 WHERE user_id = $1 AND concept_key = $2 AND subject <> $3`,
			} {
				if _, err := tx.Exec(ctx, q, userID, concept, subject); err != nil {
					return out, fmt.Errorf("set subject: %w", err)
				}
			}
			if err := topics.SetSubject(ctx, tx, userID, []string{concept}, subject); err != nil {
				return out, fmt.Errorf("set subject: %w", err)
			}
		}
		out.Changed++
	}
	for old, into := range emptied {
		if err := s.repo.followConcept(ctx, tx, userID, old, into); err != nil {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) movePoint(ctx context.Context, tx pgx.Tx, userID string, p placed, concept string) (into string, merged bool, err error) {
	exists, err := s.repo.pointExists(ctx, tx, userID, concept, p.point)
	if err != nil {
		return "", false, err
	}
	into = p.point
	if !exists {
		if into, err = s.repo.twin(ctx, tx, userID, concept, p.label, ""); err != nil {
			return "", false, err
		}
	}
	if into != "" {
		return into, true, s.mergeInto(ctx, tx, userID, p, concept, into)
	}
	// learning_questions follows user_concept_state by ON UPDATE CASCADE.
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE user_concept_state SET concept_key = $4, version = version + 1, updated_at = now()
		   WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`, []any{userID, p.concept, p.point, concept}},
		{`UPDATE concept_attempts SET concept_key = $4 WHERE user_id = $1 AND concept_key = $2 AND point_key = $3`,
			[]any{userID, p.concept, p.point, concept}},
		{`UPDATE srs_items SET subject_id = $3 WHERE user_id = $1 AND subject_type = 'point' AND subject_id = $2`,
			[]any{userID, p.concept + "/" + p.point, concept + "/" + p.point}},
	} {
		if _, err := tx.Exec(ctx, q.sql, q.args...); err != nil {
			return "", false, fmt.Errorf("move point: %w", err)
		}
	}
	return p.point, false, nil
}

func (s *Service) mergeInto(ctx context.Context, tx pgx.Tx, userID string, p placed, concept, into string) error {
	if err := lockPoint(ctx, tx, userID, concept, into); err != nil {
		return err
	}
	if err := s.repo.mergePoints(ctx, tx, userID, p.concept, p.point, concept, into); err != nil {
		return err
	}
	return s.recompute(ctx, tx, userID, concept, into)
}

// followConcept moves notes and course links once a concept has no points left.
func (r *Repo) followConcept(ctx context.Context, tx pgx.Tx, userID, old, into string) error {
	const empty = ` AND NOT EXISTS (SELECT 1 FROM user_concept_state WHERE user_id = $1 AND concept_key = $2)`
	for _, q := range []string{
		`UPDATE concept_sections o SET concept_key = $3,
		        subject = COALESCE((SELECT cluster_key FROM user_concept_state WHERE user_id = $1 AND concept_key = $3 LIMIT 1), o.subject)
		  WHERE user_id = $1 AND concept_key = $2
		    AND NOT EXISTS (SELECT 1 FROM concept_sections n WHERE n.user_id = $1 AND n.concept_key = $3 AND n.fingerprint = o.fingerprint)` + empty,
		`UPDATE concept_links o SET concept_key = $3 WHERE user_id = $1 AND concept_key = $2
		    AND NOT EXISTS (SELECT 1 FROM concept_links n WHERE n.user_id = $1 AND n.concept_key = $3 AND n.ref_type = o.ref_type AND n.ref_id = o.ref_id)` + empty,
	} {
		if _, err := tx.Exec(ctx, q, userID, old, into); err != nil {
			return fmt.Errorf("follow concept: %w", err)
		}
	}
	return nil
}

type SubjectOutline struct {
	Subject string   `json:"subject"`
	Topics  []string `json:"topics"`
	Points  int      `json:"points"`
	Notes   int      `json:"notes"`
}

func (s *Service) NotebookOutline(ctx context.Context, userID string) ([]SubjectOutline, error) {
	rows, err := s.pool.Query(ctx,
		`WITH c AS (
		   SELECT cluster_key AS subject, concept_key, 1 AS point, 0 AS note FROM user_concept_state WHERE user_id = $1
		   UNION ALL
		   SELECT subject, concept_key, 0, 1 FROM concept_sections WHERE user_id = $1)
		 SELECT subject, array_agg(DISTINCT concept_key ORDER BY concept_key), sum(point)::int, sum(note)::int
		   FROM c GROUP BY subject ORDER BY subject`, userID)
	if err != nil {
		return nil, fmt.Errorf("knowledge outline: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (SubjectOutline, error) {
		var o SubjectOutline
		err := r.Scan(&o.Subject, &o.Topics, &o.Points, &o.Notes)
		return o, err
	})
	if err != nil {
		return nil, fmt.Errorf("knowledge outline: %w", err)
	}
	if out == nil {
		out = []SubjectOutline{}
	}
	return out, nil
}
