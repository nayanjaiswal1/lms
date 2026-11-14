package paths

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Replan re-estimates a behind-schedule roadmap without any AI call: it sets
// timeframe_weeks (see ReplanWeeks) and redistributes each unfinished phase's
// estimated_weeks in group_meta, all in one transaction. Items and progress
// are left untouched. A second call right after returns ErrNotBehind because
// the new timeframe is on pace. ErrNotFound unless userID owns the roadmap,
// ErrNotActive unless it is active.
func (r *Repo) Replan(ctx context.Context, id, userID string, now time.Time) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: replan begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var status string
	var timeframe *int
	var start time.Time
	var meta map[string]GroupMeta
	err = tx.QueryRow(ctx,
		`SELECT status, timeframe_weeks, COALESCE(generated_at, created_at), group_meta
		   FROM paths WHERE id = $1 AND created_by = $2 AND goal_description IS NOT NULL AND deleted_at IS NULL FOR UPDATE`,
		id, userID).Scan(&status, &timeframe, &start, &meta)
	if errors.Is(err, pgx.ErrNoRows) {
		return Path{}, ErrNotFound
	}
	if err != nil {
		return Path{}, fmt.Errorf("paths: replan load: %w", err)
	}
	if status != StatusActive {
		return Path{}, ErrNotActive
	}
	if meta == nil {
		meta = map[string]GroupMeta{}
	}

	rows, err := tx.Query(ctx,
		`SELECT si.group_path[1], COALESCE(si.estimated_minutes, $3), upp.topic_tag IS NOT NULL AND pia.topic_tag IS NOT NULL
		   FROM path_items si
		   LEFT JOIN user_problem_progress upp
		     ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done'
		   `+ackJoinSQL("$2")+`
		  WHERE si.path_id = $1 ORDER BY si.order_index`, id, userID, DefaultItemMinutes)
	if err != nil {
		return Path{}, fmt.Errorf("paths: replan items: %w", err)
	}
	total, completed, completedMin, remainingMin := 0, 0, 0, 0
	var phases []string // in order of first appearance
	phaseIdx := map[string]int{}
	var phaseRemaining []int
	for rows.Next() {
		var phase *string
		var minutes int
		var done bool
		if err := rows.Scan(&phase, &minutes, &done); err != nil {
			rows.Close()
			return Path{}, fmt.Errorf("paths: replan scan item: %w", err)
		}
		total++
		if done {
			completed++
			completedMin += minutes
		} else {
			remainingMin += minutes
		}
		if phase == nil {
			continue
		}
		i, ok := phaseIdx[*phase]
		if !ok {
			i = len(phases)
			phaseIdx[*phase] = i
			phases = append(phases, *phase)
			phaseRemaining = append(phaseRemaining, 0)
		}
		if !done {
			phaseRemaining[i] += minutes
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Path{}, fmt.Errorf("paths: replan iterate items: %w", err)
	}

	tf := 0
	if timeframe != nil {
		tf = *timeframe
	}
	if !ComputePace(total, completed, tf, start, now).IsBehind {
		return Path{}, ErrNotBehind
	}

	newTotal, weeksLeft := ReplanWeeks(elapsedWeeks(start, now), completedMin, remainingMin)
	for i, w := range distributeWeeks(weeksLeft, phaseRemaining) {
		if w == nil {
			continue
		}
		m := meta[groupKey(phases[i])]
		m.EstimatedWeeks = w
		meta[groupKey(phases[i])] = m
	}
	if _, err := tx.Exec(ctx,
		`UPDATE paths SET timeframe_weeks = $2, group_meta = $3, updated_at = now() WHERE id = $1`,
		id, newTotal, meta); err != nil {
		return Path{}, fmt.Errorf("paths: replan update: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: replan commit: %w", err)
	}
	return r.GetPath(ctx, id, userID)
}
