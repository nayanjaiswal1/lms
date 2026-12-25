package orgreports

import (
	"context"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/skillgap"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	MinSkillMonths     = 3
	MaxSkillMonths     = 12
	DefaultSkillMonths = 6
)

type SkillPoint struct {
	Month   time.Time `json:"month"`
	Answers int       `json:"answers"`
	Correct int       `json:"correct"`
}

func (p SkillPoint) percent() float64 {
	return float64(p.Correct) / float64(p.Answers) * 100
}

type SkillProgress struct {
	Skill        string       `json:"skill"`
	Learners     int          `json:"learners"`
	Answers      int          `json:"answers"`
	Correct      int          `json:"correct"`
	ChangePoints *int         `json:"change_points"`
	Points       []SkillPoint `json:"points"`
}

type SkillPage struct {
	Learner    string          `json:"learner,omitempty"`
	Items      []SkillProgress `json:"items"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

type SkillFilter struct {
	GroupID string
	UserID  string
	Months  int
}

func skillChange(points []SkillPoint) *int {
	var first, last *SkillPoint
	for i := range points {
		if points[i].Answers < skillgap.MinEvidence {
			continue
		}
		if first == nil {
			first = &points[i]
		} else {
			last = &points[i]
		}
	}
	if last == nil {
		return nil
	}
	change := int(math.Round(last.percent() - first.percent()))
	return &change
}

func decodeSkillCursor(c string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil || !utf8.Valid(raw) || strings.ContainsRune(string(raw), 0) {
		return "", ErrBadCursor
	}
	return string(raw), nil
}

func (s *Service) OrgSkills(ctx context.Context, orgID string, f SkillFilter, cursor string, limit int, now time.Time) (SkillPage, error) {
	if err := s.validate(ctx, orgID, Filter{GroupID: f.GroupID}); err != nil {
		return SkillPage{}, err
	}
	var learner string
	if f.UserID != "" {
		err := s.pool.QueryRow(ctx, `SELECT u.name FROM org_members om JOIN users u ON u.id = om.user_id
			WHERE om.org_id = $1 AND om.user_id = $2 AND om.status = 'active' AND om.role = 'learner'`, orgID, f.UserID).Scan(&learner)
		if errors.Is(err, pgx.ErrNoRows) {
			return SkillPage{}, ErrNotFound
		}
		if err != nil {
			return SkillPage{}, fmt.Errorf("orgreports: skill learner: %w", err)
		}
	}
	var a args
	org := a.add(orgID)
	scope := ` JOIN org_members om ON om.org_id = at.org_id AND om.user_id = at.user_id AND om.status = 'active' AND om.role = 'learner'
		WHERE at.org_id = ` + org + groupScope(&a, f.GroupID)
	if f.UserID != "" {
		scope += " AND at.user_id = " + a.add(f.UserID)
	}
	page, err := s.skills(ctx, scope, a, f.Months, cursor, limit, now)
	page.Learner = learner
	return page, err
}

func (s *Service) MySkills(ctx context.Context, orgID, userID string, months int, cursor string, limit int, now time.Time) (SkillPage, error) {
	var a args
	scope := ` JOIN assessments s ON s.id = at.assessment_id AND s.show_results
		WHERE at.org_id = ` + a.add(orgID) + ` AND at.user_id = ` + a.add(userID)
	return s.skills(ctx, scope, a, months, cursor, limit, now)
}

func (s *Service) skills(ctx context.Context, scope string, a args, months int, cursor string, limit int, now time.Time) (SkillPage, error) {
	if limit <= 0 || limit > pagination.MaxLimit {
		limit = pagination.DefaultLimit
	}
	now = now.UTC()
	first := time.Date(now.Year(), now.Month()+1-time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	after := ""
	if cursor != "" {
		skill, err := decodeSkillCursor(cursor)
		if err != nil {
			return SkillPage{}, err
		}
		after = " WHERE skill > " + a.add(skill)
	}
	rows, err := s.pool.Query(ctx, `
		WITH answered AS (
			SELECT t.skill, date_trunc('month', at.submitted_at AT TIME ZONE 'UTC')::date AS month, at.user_id, aa.is_correct
			FROM assessment_attempts at
			JOIN attempt_answers aa ON aa.attempt_id = at.id AND aa.is_correct IS NOT NULL
			JOIN questions q ON q.id = aa.question_id
			CROSS JOIN LATERAL (SELECT DISTINCT lower(tag) AS skill FROM unnest(q.tags) tag WHERE tag <> '') t`+scope+`
			  AND at.status = 'evaluated' AND at.submitted_at >= `+a.add(first)+` AND at.submitted_at <= `+a.add(now)+`
		), listed AS (
			SELECT skill, count(DISTINCT user_id)::int AS learners FROM answered`+after+` GROUP BY skill ORDER BY skill LIMIT `+a.add(limit+1)+`
		)
		SELECT l.skill, l.learners, a.month, count(*)::int, count(*) FILTER (WHERE a.is_correct)::int
		FROM listed l JOIN answered a USING (skill)
		GROUP BY 1, 2, 3 ORDER BY 1, 3`, a...)
	if err != nil {
		return SkillPage{}, fmt.Errorf("orgreports: skills: %w", err)
	}
	items := []SkillProgress{}
	var skill string
	var learners int
	var p SkillPoint
	if _, err := pgx.ForEachRow(rows, []any{&skill, &learners, &p.Month, &p.Answers, &p.Correct}, func() error {
		if len(items) == 0 || items[len(items)-1].Skill != skill {
			points := make([]SkillPoint, months)
			for i := range points {
				points[i].Month = first.AddDate(0, i, 0)
			}
			items = append(items, SkillProgress{Skill: skill, Learners: learners, Points: points})
		}
		it := &items[len(items)-1]
		it.Answers += p.Answers
		it.Correct += p.Correct
		it.Points[(p.Month.Year()-first.Year())*12+int(p.Month.Month()-first.Month())] = p
		return nil
	}); err != nil {
		return SkillPage{}, fmt.Errorf("orgreports: skill rows: %w", err)
	}
	page := SkillPage{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		page.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(items[limit-1].Skill))
	}
	for i := range page.Items {
		page.Items[i].ChangePoints = skillChange(page.Items[i].Points)
	}
	return page, nil
}

func WriteSkillsCSV(w io.Writer, next func(cursor string) (SkillPage, error)) error {
	page, err := next("")
	if err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"Skill", "Month", "Answers", "Correct", "Correct (%)"}); err != nil {
		return fmt.Errorf("orgreports: skills csv: %w", err)
	}
	for {
		for _, it := range page.Items {
			for _, p := range it.Points {
				if p.Answers == 0 {
					continue
				}
				if err := cw.Write([]string{
					httputil.CSVCell(it.Skill), p.Month.Format("2006-01"), strconv.Itoa(p.Answers), strconv.Itoa(p.Correct),
					strconv.FormatFloat(p.percent(), 'f', 2, 64),
				}); err != nil {
					return fmt.Errorf("orgreports: skills csv: %w", err)
				}
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("orgreports: skills csv: %w", err)
		}
		if page.NextCursor == "" {
			return nil
		}
		if page, err = next(page.NextCursor); err != nil {
			return err
		}
	}
}
