package knowledge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/topics"
)

const (
	MaxSections = 10

	MaxSectionTitleRunes = 120
	MaxSectionBodyRunes  = 20000

	coveredLimit = 30

	MaxSubjectRunes = 60
)

var SectionKinds = []string{"explanation", "example", "gotcha", "qa", "problem", "session", topics.KindNote}

type Section struct {
	Kind  string
	Title string
	Body  string
	// Date is the day the note was written (YYYY-MM-DD); empty means today.
	Date string
}

type SectionsRequest struct {
	UserID, ConnID, Source, Subject, Concept string
	Sections                                 []Section

	Exact bool
}

type SectionsResult struct {
	Concept           string   `json:"c"`
	Subject           string   `json:"subject"`
	Covered           []string `json:"covered"`
	Added             []string `json:"added"`
	SkippedDuplicates int      `json:"skipped_duplicates"`
}

func (r SectionsRequest) validate() error {
	if c := strings.TrimSpace(r.Concept); c == "" || utf8.RuneCountInString(c) > MaxConceptRunes {
		return fmt.Errorf("%w: concept must be 1-%d characters", ErrInvalid, MaxConceptRunes)
	}
	if err := checkTopicName(r.Concept); err != nil {
		return err
	}
	if utf8.RuneCountInString(strings.TrimSpace(r.Subject)) > MaxSubjectRunes {
		return fmt.Errorf("%w: subject must be at most %d characters", ErrInvalid, MaxSubjectRunes)
	}
	if len(r.Sections) == 0 || len(r.Sections) > MaxSections {
		return fmt.Errorf("%w: sections must hold 1-%d entries", ErrInvalid, MaxSections)
	}
	for i, sec := range r.Sections {
		title, body := strings.TrimSpace(sec.Title), strings.TrimSpace(sec.Body)
		switch {
		case !slices.Contains(SectionKinds, sec.Kind):
			return fmt.Errorf("%w: sections[%d].kind must be one of %s", ErrInvalid, i, strings.Join(SectionKinds, ", "))
		case title == "" || utf8.RuneCountInString(title) > MaxSectionTitleRunes:
			return fmt.Errorf("%w: sections[%d].title must be 1-%d characters", ErrInvalid, i, MaxSectionTitleRunes)
		case body == "" || utf8.RuneCountInString(body) > MaxSectionBodyRunes:
			return fmt.Errorf("%w: sections[%d].body must be 1-%d characters", ErrInvalid, i, MaxSectionBodyRunes)
		}
	}
	return nil
}

func (s *Service) AddSections(ctx context.Context, req SectionsRequest) (SectionsResult, error) {
	if err := req.validate(); err != nil {
		return SectionsResult{}, err
	}
	req.Concept = strings.TrimSpace(req.Concept)
	var res SectionsResult
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		concept := req.Concept
		if !req.Exact {
			snapped, err := s.repo.snapConcept(ctx, tx, req.UserID, req.Concept)
			if err != nil {
				return err
			}
			if snapped != "" {
				concept = snapped
			}
		}
		if err := lockConcept(ctx, tx, req.UserID, concept); err != nil {
			return err
		}
		subject := strings.TrimSpace(req.Subject)
		if subject == "" {
			if subject, err = s.repo.conceptSubject(ctx, tx, req.UserID, concept); err != nil {
				return err
			}
		}
		res = SectionsResult{Concept: concept, Subject: subject, Added: []string{}}
		for _, sec := range req.Sections {
			title, body := strings.TrimSpace(sec.Title), strings.TrimSpace(sec.Body)
			ok, err := s.repo.insertSection(ctx, tx, req, subject, concept, sec.Kind, title, body, sec.Date)
			if err != nil {
				return err
			}
			if ok {
				res.Added = append(res.Added, title)
			} else {
				res.SkippedDuplicates++
			}
		}
		res.Covered, err = s.repo.sectionTitles(ctx, tx, req.UserID, concept, false)
		return err
	})
	if err != nil {
		return SectionsResult{}, fmt.Errorf("knowledge sections: %w", err)
	}
	return res, nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *Repo) snapConcept(ctx context.Context, q querier, userID, concept string) (string, error) {
	var key string
	err := q.QueryRow(ctx,
		`SELECT concept_key FROM (
		   SELECT concept_key FROM user_concept_state WHERE user_id = $1
		   UNION SELECT concept_key FROM concept_sections WHERE user_id = $1) c
		  WHERE lower(concept_key) = lower($2) OR similarity(lower(concept_key), lower($2)) >= $3
		  ORDER BY (lower(concept_key) = lower($2)) DESC, similarity(lower(concept_key), lower($2)) DESC, concept_key
		  LIMIT 1`, userID, concept, snapSimilarity).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("snap concept: %w", err)
	}
	return key, nil
}

func (r *Repo) conceptSubject(ctx context.Context, q querier, userID, concept string) (string, error) {
	var subject string
	err := q.QueryRow(ctx,
		`SELECT subject FROM (
		   SELECT cluster_key AS subject, 0 AS o, ref AS n FROM user_concept_state WHERE user_id = $1 AND concept_key = $2
		   UNION ALL SELECT subject, 1, 0 FROM concept_sections WHERE user_id = $1 AND concept_key = $2) s
		  ORDER BY o, n LIMIT 1`, userID, concept).Scan(&subject)
	if errors.Is(err, pgx.ErrNoRows) {
		return concept, nil
	}
	if err != nil {
		return "", fmt.Errorf("concept subject: %w", err)
	}
	return subject, nil
}

func (r *Repo) insertSection(ctx context.Context, tx pgx.Tx, req SectionsRequest, subject, concept, kind, title, body, date string) (bool, error) {
	var id string
	err := tx.QueryRow(ctx,
		`INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, conn_id, position, source, entry_date)
		 SELECT $1::uuid, $2, $3, $4, $5, $6, $7, NULLIF($8, ''),
		        (SELECT COALESCE(max(position) + 1, 0) FROM concept_sections WHERE user_id = $1::uuid AND concept_key = $3),
		        COALESCE(NULLIF($10, ''), 'mcp'), NULLIF($11, '')::date
		  WHERE NOT EXISTS (SELECT 1 FROM concept_sections
		                     WHERE user_id = $1::uuid AND concept_key = $3 AND (fingerprint = $7 OR similarity(body, $6) >= $9))
		 ON CONFLICT (user_id, concept_key, fingerprint) DO NOTHING
		 RETURNING id`,
		req.UserID, subject, concept, kind, title, body, Fingerprint(body), req.ConnID, snapSimilarity, req.Source, date).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("insert section: %w", err)
	}
	return true, nil
}

func (r *Repo) sectionTitles(ctx context.Context, q querier, userID, concept string, withChildren bool) ([]string, error) {
	rows, err := q.Query(ctx,
		`SELECT title FROM concept_sections
		  WHERE user_id = $1 AND (concept_key = $2 OR ($3 AND concept_key LIKE $4 || '/%'))
		  ORDER BY created_at DESC, id LIMIT $5`,
		userID, concept, withChildren, likeEscaper.Replace(concept), coveredLimit)
	if err != nil {
		return nil, fmt.Errorf("section titles: %w", err)
	}
	titles, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("section titles: %w", err)
	}
	if titles == nil {
		titles = []string{}
	}
	return titles, nil
}

type LastMistake struct {
	Sig  string `json:"s,omitempty"`
	Type string `json:"e,omitempty"`
	Date string `json:"d"`
}

func (r *Repo) lastMistake(ctx context.Context, q querier, userID, concept string) (*LastMistake, error) {
	var m LastMistake
	var at time.Time
	err := q.QueryRow(ctx,
		`SELECT COALESCE(err_sig, ''), COALESCE(err_type, ''), occurred_at FROM concept_attempts
		  WHERE user_id = $1 AND voided_at IS NULL AND outcome = 'miss'
		    AND (concept_key = $2 OR concept_key LIKE $3 || '/%')
		  ORDER BY occurred_at DESC LIMIT 1`, userID, concept, likeEscaper.Replace(concept)).Scan(&m.Sig, &m.Type, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("last mistake: %w", err)
	}
	m.Date = at.UTC().Format(dateLayout)
	return &m, nil
}
