package codesim

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	candidateCap = 500
	maxMatches   = 10
)

type Source int

const (
	SourcePractice Source = iota
	SourceContest
	SourceAssessment
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type Submission struct {
	OrgID        string
	QuestionID   string
	UserID       string
	Source       Source
	SubmissionID string
	Language     string
	Code         string
}

type match struct {
	id    string
	score float64
}

func Record(ctx context.Context, q Querier, s Submission, threshold float64) error {
	shingles := Fingerprint(s.Language, s.Code)
	if shingles == nil {
		return nil
	}
	rows, err := q.Query(ctx,
		`SELECT id, shingles FROM code_fingerprints
		  WHERE org_id = $1 AND question_id = $2 AND user_id <> $3
		  ORDER BY created_at DESC LIMIT $4`,
		s.OrgID, s.QuestionID, s.UserID, candidateCap)
	if err != nil {
		return fmt.Errorf("codesim.Record: candidates: %w", err)
	}
	var matches []match
	for rows.Next() {
		var m match
		var other []int64
		if err := rows.Scan(&m.id, &other); err != nil {
			rows.Close()
			return fmt.Errorf("codesim.Record: scan: %w", err)
		}
		if m.score = Jaccard(shingles, other); m.score >= threshold {
			matches = append(matches, m)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("codesim.Record: rows: %w", err)
	}
	slices.SortFunc(matches, func(a, b match) int { return cmpDesc(a.score, b.score) })
	if len(matches) > maxMatches {
		matches = matches[:maxMatches]
	}
	ids := make([]string, len(matches))
	for i, m := range matches {
		ids[i] = m.id
	}
	var top *float64
	if len(matches) > 0 {
		top = &matches[0].score
	}
	cols := [3]*string{}
	cols[s.Source] = &s.SubmissionID
	if _, err := q.Exec(ctx,
		`WITH fp AS (
		   INSERT INTO code_fingerprints (org_id, question_id, user_id, practice_submission_id, contest_submission_id, coding_submission_id, shingles)
		   VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id)
		 INSERT INTO similarity_flags (org_id, fingerprint_id, matched_fingerprint_ids, score)
		 SELECT $1, fp.id, $8::uuid[], $9 FROM fp WHERE $9::real IS NOT NULL`,
		s.OrgID, s.QuestionID, s.UserID, cols[0], cols[1], cols[2], shingles, ids, top); err != nil {
		return fmt.Errorf("codesim.Record: save: %w", err)
	}
	return nil
}

func cmpDesc(a, b float64) int {
	return cmp.Compare(b, a)
}
