package labs

import (
	"context"
	"fmt"
	"time"
)

func (r *Repo) RecordSessionContainerUsage(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx, `
		WITH src AS (
			SELECT s.org_id, s.id AS session_id, s.user_id, l.environment,
			       GREATEST(0, EXTRACT(EPOCH FROM (COALESCE(s.completed_at, now()) - s.started_at))::bigint - s.paused_seconds) AS seconds
			FROM lab_sessions s
			JOIN lab_definitions l ON l.id = s.lab_id
			WHERE s.id = $1 AND s.container_id IS NOT NULL
		), usage_row AS (
			INSERT INTO lab_usage_events (org_id, session_id, event_type, quantity, image)
			SELECT org_id, session_id, 'container_seconds', seconds, environment FROM src
			ON CONFLICT (session_id) WHERE event_type = 'container_seconds' AND session_id IS NOT NULL DO NOTHING
			RETURNING session_id, quantity
		)
		INSERT INTO usage_counters (account_id, feature_key, period_start, period_end, used_count, updated_at)
		SELECT src.user_id, 'lab_hours', date_trunc('month', now())::date,
		       (date_trunc('month', now()) + interval '1 month')::date, usage_row.quantity, now()
		FROM usage_row JOIN src ON src.session_id = usage_row.session_id
		ON CONFLICT (account_id, feature_key, period_start) DO UPDATE
		  SET used_count = usage_counters.used_count + EXCLUDED.used_count, updated_at = now()`,
		sessionID,
	); err != nil {
		return fmt.Errorf("labs.Repo.RecordSessionContainerUsage: %w", err)
	}
	return nil
}

func (r *Repo) RecordSessionContainerUsageBatch(ctx context.Context, sessionIDs []string) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	if _, err := r.pool.Exec(ctx, `
		WITH src AS (
			SELECT s.org_id, s.id AS session_id, s.user_id, l.environment,
			       GREATEST(0, EXTRACT(EPOCH FROM (COALESCE(s.completed_at, now()) - s.started_at))::bigint - s.paused_seconds) AS seconds
			FROM lab_sessions s
			JOIN lab_definitions l ON l.id = s.lab_id
			WHERE s.id = ANY($1) AND s.container_id IS NOT NULL
		), usage_row AS (
			INSERT INTO lab_usage_events (org_id, session_id, event_type, quantity, image)
			SELECT org_id, session_id, 'container_seconds', seconds, environment FROM src
			ON CONFLICT (session_id) WHERE event_type = 'container_seconds' AND session_id IS NOT NULL DO NOTHING
			RETURNING session_id, quantity
		), agg AS (
			SELECT src.user_id AS account_id, SUM(usage_row.quantity) AS seconds
			FROM usage_row JOIN src ON src.session_id = usage_row.session_id
			GROUP BY src.user_id
		)
		INSERT INTO usage_counters (account_id, feature_key, period_start, period_end, used_count, updated_at)
		SELECT account_id, 'lab_hours', date_trunc('month', now())::date,
		       (date_trunc('month', now()) + interval '1 month')::date, seconds, now()
		FROM agg
		ON CONFLICT (account_id, feature_key, period_start) DO UPDATE
		  SET used_count = usage_counters.used_count + EXCLUDED.used_count, updated_at = now()`,
		sessionIDs,
	); err != nil {
		return fmt.Errorf("labs.Repo.RecordSessionContainerUsageBatch: %w", err)
	}
	return nil
}

type OrgLabUsage struct {
	TotalContainerSeconds int64         `json:"total_container_seconds"`
	TotalSessions         int           `json:"total_sessions"`
	ByLab                 []LabUsageRow `json:"by_lab"`
}

type LabUsageRow struct {
	LabID            string `json:"lab_id"`
	LabTitle         string `json:"lab_title"`
	Image            string `json:"image"`
	Sessions         int    `json:"sessions"`
	ContainerSeconds int64  `json:"container_seconds"`
}

func (r *Repo) GetOrgLabUsage(ctx context.Context, orgID string, window time.Duration) (*OrgLabUsage, error) {
	since := time.Now().Add(-window)

	var out OrgLabUsage
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(u.quantity), 0), COUNT(DISTINCT u.session_id)
		FROM lab_usage_events u
		WHERE u.org_id = $1 AND u.event_type = 'container_seconds' AND u.recorded_at > $2`,
		orgID, since,
	).Scan(&out.TotalContainerSeconds, &out.TotalSessions); err != nil {
		return nil, fmt.Errorf("labs.Repo.GetOrgLabUsage: totals: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(l.id::text, ''), COALESCE(l.title, ''), COALESCE(l.environment, u.image, ''),
		       COUNT(*)::int, SUM(u.quantity)::bigint
		FROM lab_usage_events u
		LEFT JOIN lab_sessions s ON s.id = u.session_id
		LEFT JOIN lab_definitions l ON l.id = s.lab_id
		WHERE u.org_id = $1 AND u.event_type = 'container_seconds' AND u.recorded_at > $2
		GROUP BY l.id, l.title, COALESCE(l.environment, u.image, '')
		ORDER BY SUM(u.quantity) DESC`,
		orgID, since,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.GetOrgLabUsage: by lab: %w", err)
	}
	defer rows.Close()

	out.ByLab = []LabUsageRow{}
	for rows.Next() {
		var row LabUsageRow
		if err := rows.Scan(&row.LabID, &row.LabTitle, &row.Image, &row.Sessions, &row.ContainerSeconds); err != nil {
			return nil, fmt.Errorf("labs.Repo.GetOrgLabUsage: scan: %w", err)
		}
		out.ByLab = append(out.ByLab, row)
	}
	return &out, rows.Err()
}

type CourseLabUsageRow struct {
	CourseID         string `json:"course_id"`
	CourseTitle      string `json:"course_title"`
	Sessions         int    `json:"sessions"`
	StudentCount     int    `json:"student_count"`
	ContainerSeconds int64  `json:"container_seconds"`
}

func (r *Repo) GetCourseLabUsage(ctx context.Context, orgID string, window time.Duration) ([]CourseLabUsageRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.title, COUNT(*)::int, COUNT(DISTINCT s.user_id)::int, SUM(u.quantity)::bigint
		FROM lab_usage_events u
		JOIN lab_sessions s ON s.id = u.session_id
		JOIN lab_definitions l ON l.id = s.lab_id
		JOIN courses c ON c.id = l.course_id
		WHERE u.org_id = $1 AND u.event_type = 'container_seconds' AND u.recorded_at > $2
		GROUP BY c.id, c.title
		ORDER BY SUM(u.quantity) DESC`,
		orgID, time.Now().Add(-window),
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.GetCourseLabUsage: %w", err)
	}
	defer rows.Close()

	out := []CourseLabUsageRow{}
	for rows.Next() {
		var row CourseLabUsageRow
		if err := rows.Scan(&row.CourseID, &row.CourseTitle, &row.Sessions, &row.StudentCount, &row.ContainerSeconds); err != nil {
			return nil, fmt.Errorf("labs.Repo.GetCourseLabUsage: scan: %w", err)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type StudentLabUsageRow struct {
	UserID           string `json:"user_id"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Sessions         int    `json:"sessions"`
	ContainerSeconds int64  `json:"container_seconds"`
}

func (r *Repo) GetStudentLabUsage(ctx context.Context, orgID string, window time.Duration, limit int) ([]StudentLabUsageRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.user_id, u.name, u.email, COUNT(*)::int, SUM(ev.quantity)::bigint
		FROM lab_usage_events ev
		JOIN lab_sessions s ON s.id = ev.session_id
		JOIN users u ON u.id = s.user_id
		WHERE ev.org_id = $1 AND ev.event_type = 'container_seconds' AND ev.recorded_at > $2
		GROUP BY s.user_id, u.name, u.email
		ORDER BY SUM(ev.quantity) DESC
		LIMIT $3`,
		orgID, time.Now().Add(-window), limit,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.GetStudentLabUsage: %w", err)
	}
	defer rows.Close()

	out := []StudentLabUsageRow{}
	for rows.Next() {
		var row StudentLabUsageRow
		if err := rows.Scan(&row.UserID, &row.Name, &row.Email, &row.Sessions, &row.ContainerSeconds); err != nil {
			return nil, fmt.Errorf("labs.Repo.GetStudentLabUsage: scan: %w", err)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repo) RecordValidationUsage(ctx context.Context, orgID, sessionID, image string, seconds int64) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO lab_usage_events (org_id, session_id, event_type, quantity, image)
		 VALUES ($1,NULLIF($2,'')::uuid,'validation_seconds',$3,$4)`, orgID, sessionID, seconds, image); err != nil {
		return fmt.Errorf("labs.Repo.RecordValidationUsage: %w", err)
	}
	return nil
}
