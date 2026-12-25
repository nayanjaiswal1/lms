package courses

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/rewards"
)

const (
	watchFirstBeatMax      = 60
	watchCompleteFurthest  = 90
	watchCompleteWatched   = 45
	dropOffBuckets         = 10
	completionBlockedLab   = "Finish the lab to complete this module."
	completionBlockedType  = "This module completes automatically once you finish it."
	completionBlockedCheck = "Answer the knowledge check correctly first."
)

type WatchBeat struct {
	WatchedSeconds  int `json:"watched_seconds"`
	PositionSeconds int `json:"position_seconds"`
	FurthestSeconds int `json:"furthest_seconds"`
}

type WatchState struct {
	WatchedSeconds  int  `json:"watched_seconds"`
	FurthestSeconds int  `json:"furthest_seconds"`
	Completed       bool `json:"completed"`

	Rewards *rewards.AwardResult `json:"rewards,omitempty"`
}

type VideoDropOff struct {
	ModuleID          string `json:"module_id"`
	Title             string `json:"title"`
	DurationSeconds   int    `json:"duration_seconds"`
	Viewers           int    `json:"viewers"`
	AvgWatchedSeconds int    `json:"avg_watched_seconds"`
	Reached           []int  `json:"reached"`
}

func (s *Service) completionBlock(ctx context.Context, userID string, m CourseModule) (string, error) {
	if m.LabID != nil && m.LabIsRequired {
		return completionBlockedLab, nil
	}
	if !clientCompletableModuleTypes[m.Type] {
		return completionBlockedType, nil
	}
	if len(m.KnowledgeCheck) == 0 {
		return "", nil
	}
	passed, err := s.repo.GetPassedQuestionIDs(ctx, userID, m.ID)
	if err != nil {
		return "", err
	}
	passedSet := make(map[string]bool, len(passed))
	for _, id := range passed {
		passedSet[id] = true
	}
	for _, q := range m.KnowledgeCheck {
		if !passedSet[q.ID] {
			return completionBlockedCheck, nil
		}
	}
	return "", nil
}

func (s *Service) RecordWatch(ctx context.Context, orgID, userID, moduleID string, beat WatchBeat) (WatchState, error) {
	m, err := s.checkEnrolled(ctx, orgID, userID, moduleID)
	if err != nil {
		return WatchState{}, fmt.Errorf("courses.RecordWatch: %w", err)
	}
	if m.Type != ModuleTypeVideo || m.StorageKey == nil || *m.StorageKey == "" {
		return WatchState{}, ErrNotFound
	}
	limit := maxVideoSeconds
	if m.DurationSeconds != nil {
		limit = *m.DurationSeconds
	}
	beat.WatchedSeconds = min(max(beat.WatchedSeconds, 0), maxVideoSeconds)
	beat.PositionSeconds = min(max(beat.PositionSeconds, 0), limit)
	beat.FurthestSeconds = min(max(beat.FurthestSeconds, 0), limit)

	enrolled, err := s.repo.IsEnrolled(ctx, userID, m.CourseID)
	if err != nil {
		return WatchState{}, fmt.Errorf("courses.RecordWatch: %w", err)
	}
	if !enrolled {
		return WatchState{}, nil
	}
	state, err := s.repo.recordWatch(ctx, userID, m, beat)
	if err != nil {
		return WatchState{}, err
	}
	if state.Completed || !watchedEnough(state, m.DurationSeconds) {
		return state, nil
	}
	blocked, err := s.completionBlock(ctx, userID, m)
	if err != nil {
		return WatchState{}, fmt.Errorf("courses.RecordWatch: %w", err)
	}
	if blocked != "" {
		return state, nil
	}
	if _, state.Rewards, err = s.CompleteModule(ctx, userID, orgID, m.ID, m.CourseID); err != nil {
		return WatchState{}, err
	}
	state.Completed = true
	return state, nil
}

func watchedEnough(state WatchState, duration *int) bool {
	return duration != nil &&
		state.FurthestSeconds*100 >= *duration*watchCompleteFurthest &&
		state.WatchedSeconds*100 >= *duration*watchCompleteWatched
}

func (r *Repo) recordWatch(ctx context.Context, userID string, m CourseModule, beat WatchBeat) (WatchState, error) {
	var state WatchState
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO lesson_watch AS w (module_id, user_id, storage_key, watched_seconds, furthest_seconds)
			 VALUES ($1, $2, $3, LEAST($4::int, $6::int), $5)
			 ON CONFLICT (module_id, storage_key, user_id) DO UPDATE SET
			   watched_seconds = w.watched_seconds + LEAST($4::int, ceil(extract(epoch FROM now() - w.updated_at))::int),
			   furthest_seconds = GREATEST(w.furthest_seconds, EXCLUDED.furthest_seconds),
			   updated_at = now()
			 RETURNING watched_seconds, furthest_seconds`,
			m.ID, userID, *m.StorageKey, beat.WatchedSeconds, beat.FurthestSeconds, watchFirstBeatMax,
		).Scan(&state.WatchedSeconds, &state.FurthestSeconds); err != nil {
			return fmt.Errorf("save watch time: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO module_progress AS p (user_id, module_id, course_id, status, last_position_seconds)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (user_id, module_id) DO UPDATE SET
			   status = CASE WHEN p.status = $6 THEN p.status ELSE EXCLUDED.status END,
			   last_position_seconds = EXCLUDED.last_position_seconds, updated_at = now()
			 RETURNING status = $6`,
			userID, m.ID, m.CourseID, ProgressInProgress, beat.PositionSeconds, ProgressCompleted,
		).Scan(&state.Completed); err != nil {
			return fmt.Errorf("save position: %w", err)
		}
		return nil
	})
	if err != nil {
		return WatchState{}, fmt.Errorf("courses: record watch: %w", err)
	}
	return state, nil
}

func (r *Repo) VideoDropOff(ctx context.Context, orgID, courseID string, limit, offset int) ([]VideoDropOff, int, error) {
	if err := r.ownsCourse(ctx, orgID, courseID); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `
WITH lessons AS (
	SELECT cm.id, cm.title, cm.storage_key, cm.duration_seconds, cs.position AS section_pos, cm.position
	FROM course_modules cm JOIN course_sections cs ON cs.id = cm.section_id
	WHERE cm.course_id = $1 AND cm.type = $2 AND cm.deleted_at IS NULL
	  AND COALESCE(cm.storage_key, '') <> '' AND cm.duration_seconds IS NOT NULL
), page AS (
	SELECT l.*, (count(*) OVER())::int AS total FROM lessons l
	ORDER BY l.section_pos, l.position, l.id LIMIT $3 OFFSET $4
)
SELECT p.id, p.title, p.duration_seconds, count(w.user_id)::int, COALESCE(avg(w.watched_seconds), 0)::int,
       ARRAY(SELECT (count(*) FILTER (WHERE x.furthest_seconds * $5::int >= b.n * p.duration_seconds))::int
             FROM generate_series(0, $5::int - 1) AS b(n)
             LEFT JOIN lesson_watch x ON x.module_id = p.id AND x.storage_key = p.storage_key
             GROUP BY b.n ORDER BY b.n),
       p.total
FROM page p
LEFT JOIN lesson_watch w ON w.module_id = p.id AND w.storage_key = p.storage_key
GROUP BY p.id, p.title, p.duration_seconds, p.storage_key, p.section_pos, p.position, p.total
ORDER BY p.section_pos, p.position, p.id`, courseID, ModuleTypeVideo, limit, offset, dropOffBuckets)
	if err != nil {
		return nil, 0, fmt.Errorf("courses: video drop-off: %w", err)
	}
	total := 0
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (VideoDropOff, error) {
		var v VideoDropOff
		err := row.Scan(&v.ModuleID, &v.Title, &v.DurationSeconds, &v.Viewers, &v.AvgWatchedSeconds, &v.Reached, &total)
		return v, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("courses: video drop-off: %w", err)
	}
	return out, total, nil
}
