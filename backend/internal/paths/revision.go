package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/srs"
)

var (
	ErrScheduleComplete = errors.New("paths: every revision step is already done")

	ErrReviewDate = errors.New("paths: revision date out of order")

	ErrNoRevision = errors.New("paths: revision is switched off for this problem")
)

const progressSelect = `SELECT upp.topic_tag, upp.status, upp.solved_at, ` + srs.ProblemDueSQL + `, ` + srs.ProblemReviewCountSQL + `,
	       upp.notes, upp.is_starred, ` + srs.ProblemReviewsSQL + `, upp.no_revision
	  FROM user_problem_progress upp
	 WHERE upp.user_id = $1 AND upp.topic_tag = $2`

func loadProgress(ctx context.Context, q rowQuerier, userID, topicTag string) (PathItem, error) {
	var it PathItem
	err := q.QueryRow(ctx, progressSelect, userID, topicTag).Scan(
		&it.TopicTag, &it.Status, &it.SolvedAt, &it.RevisionAt, &it.ReviewCount, &it.Notes, &it.IsStarred, &it.Reviews, &it.NoRevision)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathItem{}, ErrNotFound
		}
		return PathItem{}, fmt.Errorf("paths: load progress: %w", err)
	}
	return it, nil
}

func loadSheetProgress(ctx context.Context, q rowQuerier, userID, pathID, topicTag string) (PathItem, error) {
	it, err := loadProgress(ctx, q, userID, topicTag)
	if err != nil || pathID == "" || (it.Status != "done" && it.Status != "revisit") {
		return it, err
	}
	var confirmed bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM path_item_acks WHERE user_id = $1 AND path_id = $2 AND topic_tag = $3)`,
		userID, pathID, topicTag).Scan(&confirmed); err != nil {
		return PathItem{}, fmt.Errorf("paths: load sheet progress: %w", err)
	}
	if !confirmed {
		it.SolvedElsewhere, it.Status = true, "todo"
		it.SolvedAt, it.RevisionAt, it.ReviewCount, it.Reviews, it.NoRevision = nil, nil, 0, []time.Time{}, false
	}
	return it, nil
}

func (r *Repo) GetProgress(ctx context.Context, userID, topicTag string) (PathItem, error) {
	return loadProgress(ctx, r.pool, userID, topicTag)
}

func (r *Repo) RestoreProgress(ctx context.Context, userID, topicTag string, before *PathItem) (PathItem, error) {
	snap := PathItem{Status: "todo"}
	if before != nil {
		snap = *before
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, no_revision)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = EXCLUDED.status, solved_at = EXCLUDED.solved_at,
		   no_revision = EXCLUDED.no_revision`,
		userID, topicTag, snap.Status, snap.SolvedAt, snap.NoRevision); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: upsert: %w", err)
	}
	if err := srs.ClearProblems(ctx, tx, userID, []string{topicTag}); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: %w", err)
	}
	if err := srs.SetProblemDue(ctx, tx, userID, topicTag, snap.RevisionAt); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: %w", err)
	}
	for i, at := range snap.Reviews {
		if err := srs.AddProblemReview(ctx, tx, userID, topicTag, i+1, at); err != nil {
			return PathItem{}, fmt.Errorf("paths: restore progress: %w", err)
		}
	}
	if err := syncPathTags(ctx, tx, userID, []string{topicTag}); err != nil {
		return PathItem{}, err
	}
	it, err := loadProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return PathItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: commit: %w", err)
	}
	return it, nil
}

func (r *Repo) GetPathSettings(ctx context.Context, userID, pathID string) (UserPathSettings, error) {
	var intervals []int
	var err error
	if pathID != "" {
		err = r.pool.QueryRow(ctx,
			`SELECT revision_intervals FROM user_paths WHERE user_id = $1 AND path_id = $2`,
			userID, pathID,
		).Scan(&intervals)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return UserPathSettings{}, fmt.Errorf("paths: get path settings: %w", err)
	}
	if len(intervals) == 0 {
		intervals = DefaultRevisionIntervals()
	}
	return UserPathSettings{RevisionIntervals: intervals}, nil
}

func (r *Repo) UpsertPathSettings(ctx context.Context, userID, pathID string, intervals []int) (UserPathSettings, error) {
	if err := ValidateIntervals(intervals); err != nil {
		return UserPathSettings{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`UPDATE user_paths SET revision_intervals = $3 WHERE user_id = $1 AND path_id = $2`,
		userID, pathID, intervals)
	if err != nil {
		return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return UserPathSettings{}, ErrNotFound
	}

	rows, err := tx.Query(ctx,
		`SELECT DISTINCT upp.topic_tag
		   FROM user_problem_progress upp
		   JOIN path_items si ON si.topic_tag = upp.topic_tag AND si.path_id = $2
		  WHERE upp.user_id = $1 AND upp.status = 'done'`, userID, pathID)
	if err != nil {
		return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: list solved: %w", err)
	}
	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			rows.Close()
			return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: scan: %w", err)
		}
		tags = append(tags, tag)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: solved rows: %w", err)
	}
	for _, tag := range tags {
		if err := recomputeDue(ctx, tx, userID, tag, intervals); err != nil {
			return UserPathSettings{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return UserPathSettings{}, fmt.Errorf("paths: upsert path settings: commit: %w", err)
	}
	return UserPathSettings{RevisionIntervals: intervals}, nil
}

func recomputeDue(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int) error {
	var solvedAt, lastReview *time.Time
	var count int
	var noRevision bool
	err := tx.QueryRow(ctx,
		`SELECT upp.solved_at, `+srs.ProblemReviewCountSQL+`, upp.no_revision,
		        (SELECT max(c.completed_at) FROM completions c
		          WHERE c.user_id = upp.user_id AND c.subject_type = 'problem' AND c.subject_id = upp.topic_tag)
		   FROM user_problem_progress upp
		  WHERE upp.user_id = $1 AND upp.topic_tag = $2 AND upp.status = 'done'`,
		userID, topicTag).Scan(&solvedAt, &count, &noRevision, &lastReview)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("paths: recompute due: %w", err)
	}
	anchor := lastReview
	if anchor == nil {
		anchor = solvedAt
	}
	if anchor == nil {
		return nil
	}
	var due *time.Time
	if !noRevision {
		due = NextDue(*anchor, intervals, count)
	}
	return srs.SetProblemDue(ctx, tx, userID, topicTag, due)
}

func applyStatus(ctx context.Context, tx pgx.Tx, userID, topicTag, pathID, status string, revisionAt *time.Time, intervals []int) (firstSolve bool, err error) {
	var prev string
	var solvedAt *time.Time
	var count int
	var noRevision bool
	exists := true
	err = tx.QueryRow(ctx,
		`SELECT upp.status, upp.solved_at, `+srs.ProblemReviewCountSQL+`, upp.no_revision
		   FROM user_problem_progress upp
		  WHERE upp.user_id = $1 AND upp.topic_tag = $2 FOR UPDATE OF upp`,
		userID, topicTag).Scan(&prev, &solvedAt, &count, &noRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		exists = false
	} else if err != nil {
		return false, fmt.Errorf("paths: apply status: lock: %w", err)
	}

	if status == "todo" {
		if keep, err := unconfirm(ctx, tx, userID, pathID, topicTag); err != nil || keep {
			return false, err
		}
	}
	if status == "done" && pathID != "" && exists && prev == "done" && revisionAt == nil {
		return false, confirm(ctx, tx, userID, pathID, topicTag)
	}

	fresh := !exists || solvedAt == nil

	clearReviews := func() error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, userID, topicTag); err != nil {
			return fmt.Errorf("paths: apply status: clear reviews: %w", err)
		}
		return nil
	}

	now := time.Now()
	var due *time.Time
	switch status {
	case "todo":
		due = nil
	case "done":
		if fresh {
			if err := clearReviews(); err != nil {
				return false, err
			}
			solvedAt, count, noRevision = &now, 0, false
		}
		due = revisionAt
		if noRevision {
			due = nil
		} else if due == nil {
			anchor := *solvedAt
			if count > 0 {
				var last time.Time
				if err := tx.QueryRow(ctx,
					`SELECT max(completed_at) FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`,
					userID, topicTag).Scan(&last); err != nil {
					return false, fmt.Errorf("paths: apply status: last review: %w", err)
				}
				anchor = last
			}
			due = NextDue(anchor, intervals, count)
		}
	case "revisit":
		due = &now
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, no_revision)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = EXCLUDED.status, solved_at = EXCLUDED.solved_at,
		   no_revision = EXCLUDED.no_revision`,
		userID, topicTag, status, solvedAt, noRevision); err != nil {
		return false, fmt.Errorf("paths: apply status: upsert: %w", err)
	}
	if err := srs.SetProblemDue(ctx, tx, userID, topicTag, due); err != nil {
		return false, err
	}
	if status == "todo" {
		return false, nil
	}
	return status == "done" && fresh, confirm(ctx, tx, userID, pathID, topicTag)
}

func confirm(ctx context.Context, tx pgx.Tx, userID, pathID, topicTag string) error {
	if pathID == "" {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO path_item_acks (user_id, path_id, topic_tag)
		 SELECT $1, $2, $3 WHERE EXISTS (SELECT 1 FROM path_items WHERE path_id = $2 AND topic_tag = $3)
		 ON CONFLICT DO NOTHING`, userID, pathID, topicTag); err != nil {
		return fmt.Errorf("paths: confirm: %w", err)
	}
	return nil
}

func unconfirm(ctx context.Context, tx pgx.Tx, userID, pathID, topicTag string) (keep bool, err error) {
	if _, err := tx.Exec(ctx,
		`DELETE FROM path_item_acks WHERE user_id = $1 AND topic_tag = $2 AND ($3 = '' OR path_id = $3::uuid)`,
		userID, topicTag, pathID); err != nil {
		return false, fmt.Errorf("paths: unconfirm: %w", err)
	}
	if pathID == "" {
		return false, nil
	}
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM path_item_acks WHERE user_id = $1 AND topic_tag = $2)`,
		userID, topicTag).Scan(&keep); err != nil {
		return false, fmt.Errorf("paths: unconfirm: others: %w", err)
	}
	return keep, nil
}

func (r *Repo) intervalsFor(ctx context.Context, userID string, p ProgressPatch) ([]int, error) {
	solving := p.Status != nil && *p.Status == "done" && p.RevisionAt == nil
	resuming := p.NoRevision != nil && !*p.NoRevision
	if !solving && !resuming && !p.Review {
		return nil, nil
	}
	s, err := r.GetPathSettings(ctx, userID, p.PathID)
	if err != nil {
		return nil, err
	}
	return s.RevisionIntervals, nil
}

func setNoRevision(ctx context.Context, tx pgx.Tx, userID, topicTag string, off bool, intervals []int) error {
	var status string
	err := tx.QueryRow(ctx,
		`UPDATE user_problem_progress SET no_revision = $3
		  WHERE user_id = $1 AND topic_tag = $2 AND status IN ('done', 'revisit') RETURNING status`,
		userID, topicTag, off).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("paths: set no revision: %w", err)
	}
	var due *time.Time
	if !off && status == "revisit" {
		now := time.Now()
		due = &now
	}
	if off || status == "revisit" {
		return srs.SetProblemDue(ctx, tx, userID, topicTag, due)
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

func setRevisionAt(ctx context.Context, tx pgx.Tx, userID, topicTag string, at time.Time) error {
	var solved bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_problem_progress
		                WHERE user_id = $1 AND topic_tag = $2 AND status IN ('done', 'revisit'))`,
		userID, topicTag).Scan(&solved); err != nil {
		return fmt.Errorf("paths: set revision at: %w", err)
	}
	if !solved {
		return ErrNotFound
	}
	return srs.SetProblemDue(ctx, tx, userID, topicTag, &at)
}

func (r *Repo) UpsertProgress(ctx context.Context, userID, topicTag, status, pathID string, revisionAt *time.Time) (PathItem, error) {
	return r.PatchProgress(ctx, userID, topicTag, ProgressPatch{Status: &status, PathID: pathID, RevisionAt: revisionAt})
}

type ProgressPatch struct {
	Status     *string
	PathID     string
	RevisionAt *time.Time
	Notes      *json.RawMessage
	Starred    *bool
	NoRevision *bool

	Review     bool
	ReviewedAt *time.Time
}

func (r *Repo) PatchProgress(ctx context.Context, userID, topicTag string, p ProgressPatch) (PathItem, error) {
	items, err := r.PatchProgressBatch(ctx, userID, []TopicPatch{{TopicTag: topicTag, Patch: p}})
	if err != nil {
		return PathItem{}, err
	}
	return items[0], nil
}

type TopicPatch struct {
	TopicTag string
	Patch    ProgressPatch
}

func (r *Repo) PatchProgressBatch(ctx context.Context, userID string, patches []TopicPatch) ([]PathItem, error) {
	schedules := make([][]int, len(patches))
	for i, tp := range patches {
		intervals, err := r.intervalsFor(ctx, userID, tp.Patch)
		if err != nil {
			return nil, err
		}
		schedules[i] = intervals
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("paths: patch progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	out := make([]PathItem, 0, len(patches))
	var solved []string
	for i, tp := range patches {
		it, firstSolve, err := patchProgressTx(ctx, tx, userID, tp.TopicTag, tp.Patch, schedules[i])
		if err != nil {
			return nil, err
		}
		if firstSolve {
			solved = append(solved, tp.TopicTag)
		}
		out = append(out, it)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("paths: patch progress: commit: %w", err)
	}
	r.awardSolves(ctx, userID, solved)
	return out, nil
}

func patchProgressTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, p ProgressPatch, intervals []int) (PathItem, bool, error) {
	var err error
	var firstSolve bool
	switch {
	case p.Status != nil:
		firstSolve, err = applyStatus(ctx, tx, userID, topicTag, p.PathID, *p.Status, p.RevisionAt, intervals)
	case p.RevisionAt != nil:
		err = setRevisionAt(ctx, tx, userID, topicTag, *p.RevisionAt)
	}
	if err == nil && p.Review {
		err = recordReviewTx(ctx, tx, userID, topicTag, intervals, p.ReviewedAt)
	}
	if err == nil && p.NoRevision != nil {
		err = setNoRevision(ctx, tx, userID, topicTag, *p.NoRevision, intervals)
	}
	if err == nil && p.Notes != nil {
		_, err = upsertNotes(ctx, tx, userID, topicTag, *p.Notes)
	}
	if err == nil && p.Starred != nil {
		_, err = setStarred(ctx, tx, userID, topicTag, *p.Starred)
	}
	if err == nil && p.Status != nil {
		err = syncPathTags(ctx, tx, userID, []string{topicTag})
	}
	if err != nil {
		return PathItem{}, false, err
	}
	it, err := loadSheetProgress(ctx, tx, userID, p.PathID, topicTag)
	return it, firstSolve, err
}

type lockedProgress struct {
	status     string
	solvedAt   *time.Time
	reviews    []time.Time
	noRevision bool
}

func lockProgress(ctx context.Context, tx pgx.Tx, userID, topicTag string) (lockedProgress, error) {
	var p lockedProgress
	err := tx.QueryRow(ctx,
		`SELECT upp.status, upp.solved_at, `+srs.ProblemReviewsSQL+`, upp.no_revision
		   FROM user_problem_progress upp
		  WHERE upp.user_id = $1 AND upp.topic_tag = $2 FOR UPDATE OF upp`,
		userID, topicTag).Scan(&p.status, &p.solvedAt, &p.reviews, &p.noRevision)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return lockedProgress{}, ErrNotFound
		}
		return lockedProgress{}, fmt.Errorf("paths: lock progress: %w", err)
	}
	return p, nil
}

func (p lockedProgress) milestone() *time.Time {
	if n := len(p.reviews); n > 0 {
		return &p.reviews[n-1]
	}
	return p.solvedAt
}

func (r *Repo) inTx(ctx context.Context, userID, topicTag, pathID string, fn func(tx pgx.Tx, intervals []int) error) (PathItem, error) {
	settings, err := r.GetPathSettings(ctx, userID, pathID)
	if err != nil {
		return PathItem{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: reviews: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(tx, settings.RevisionIntervals); err != nil {
		return PathItem{}, err
	}
	it, err := loadProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return PathItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PathItem{}, fmt.Errorf("paths: reviews: commit: %w", err)
	}
	return it, nil
}

func (r *Repo) RecordReview(ctx context.Context, userID, topicTag, pathID string, reviewedAt *time.Time) (PathItem, error) {
	return r.inTx(ctx, userID, topicTag, pathID, func(tx pgx.Tx, intervals []int) error {
		return recordReviewTx(ctx, tx, userID, topicTag, intervals, reviewedAt)
	})
}

func recordReviewTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int, reviewedAt *time.Time) error {
	p, err := lockProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return err
	}
	if p.status == "todo" {
		return ErrNotFound
	}
	if p.noRevision {
		return ErrNoRevision
	}
	done := len(p.reviews)
	if done >= len(intervals) {
		return ErrScheduleComplete
	}
	now := time.Now()
	at := now
	if reviewedAt != nil {
		at = *reviewedAt
	}
	if !withinDays(at, p.milestone(), now) {
		return ErrReviewDate
	}
	if err := srs.AddProblemReview(ctx, tx, userID, topicTag, done+1, at); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET status = 'done' WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag); err != nil {
		return fmt.Errorf("paths: record review: update: %w", err)
	}
	return srs.SetProblemDue(ctx, tx, userID, topicTag, NextDue(at, intervals, done+1))
}

func (r *Repo) UpdateReviewDate(ctx context.Context, userID, topicTag, pathID string, reviewNo int, at time.Time) (PathItem, error) {
	return r.inTx(ctx, userID, topicTag, pathID, func(tx pgx.Tx, intervals []int) error {
		return updateReviewDateTx(ctx, tx, userID, topicTag, intervals, reviewNo, at)
	})
}

func updateReviewDateTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int, reviewNo int, at time.Time) error {
	p, err := lockProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return err
	}
	if reviewNo < 1 || reviewNo > len(p.reviews) {
		return ErrNotFound
	}
	var lower *time.Time
	if reviewNo > 1 {
		lower = &p.reviews[reviewNo-2]
	} else {
		lower = p.solvedAt
	}
	upper := time.Now()
	if reviewNo < len(p.reviews) {
		upper = p.reviews[reviewNo]
	}
	if !withinDays(at, lower, upper) {
		return ErrReviewDate
	}
	if err := srs.SetProblemReviewDate(ctx, tx, userID, topicTag, reviewNo, at); err != nil {
		return err
	}
	if reviewNo == len(p.reviews) {
		return recomputeDue(ctx, tx, userID, topicTag, intervals)
	}
	return nil
}

func setSolvedAtTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int, at time.Time) error {
	p, err := lockProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return err
	}
	if p.status == "todo" || p.solvedAt == nil {
		return ErrNotFound
	}
	upper := time.Now()
	if len(p.reviews) > 0 {
		upper = p.reviews[0]
	}
	if !withinDays(at, nil, upper) {
		return ErrReviewDate
	}
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET solved_at = $3 WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag, at); err != nil {
		return fmt.Errorf("paths: set solved at: %w", err)
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

func (r *Repo) UndoLastReview(ctx context.Context, userID, topicTag, pathID string) (PathItem, error) {
	return r.inTx(ctx, userID, topicTag, pathID, func(tx pgx.Tx, intervals []int) error {
		return undoLastReviewTx(ctx, tx, userID, topicTag, intervals)
	})
}

func undoLastReviewTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int) error {
	p, err := lockProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return err
	}
	n := len(p.reviews)
	if n == 0 {
		return ErrNotFound
	}
	if err := srs.DeleteProblemReview(ctx, tx, userID, topicTag, n); err != nil {
		return err
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

func (r *Repo) ResetReviews(ctx context.Context, userID, topicTag, pathID string) (PathItem, error) {
	return r.inTx(ctx, userID, topicTag, pathID, func(tx pgx.Tx, intervals []int) error {
		return resetReviewsTx(ctx, tx, userID, topicTag, intervals)
	})
}

func resetReviewsTx(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int) error {
	if _, err := lockProgress(ctx, tx, userID, topicTag); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM completions WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, userID, topicTag); err != nil {
		return fmt.Errorf("paths: reset reviews: delete: %w", err)
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

type BulkError struct {
	TopicTag string
	Err      error
}

func (e *BulkError) Error() string {
	return fmt.Sprintf("paths: bulk progress: %s: %v", e.TopicTag, e.Err)
}
func (e *BulkError) Unwrap() error { return e.Err }

func (r *Repo) BulkProgress(ctx context.Context, userID, pathID string, updates []ProgressUpdate) ([]PathItem, error) {
	settings, err := r.GetPathSettings(ctx, userID, pathID)
	if err != nil {
		return nil, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("paths: bulk progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var order, solved []string
	seen := map[string]bool{}
	for _, u := range updates {
		if !seen[u.TopicTag] {
			seen[u.TopicTag] = true
			order = append(order, u.TopicTag)
		}
		for _, op := range u.Ops {
			firstSolve, err := applyOp(ctx, tx, userID, u.TopicTag, pathID, op, settings.RevisionIntervals)
			if err != nil {
				return nil, &BulkError{TopicTag: u.TopicTag, Err: err}
			}
			if firstSolve {
				solved = append(solved, u.TopicTag)
			}
		}
	}
	if err := syncPathTags(ctx, tx, userID, order); err != nil {
		return nil, err
	}
	items := make([]PathItem, 0, len(order))
	for _, tag := range order {
		it, err := loadSheetProgress(ctx, tx, userID, pathID, tag)
		if err != nil {
			return nil, &BulkError{TopicTag: tag, Err: err}
		}
		items = append(items, it)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("paths: bulk progress: commit: %w", err)
	}
	r.awardSolves(ctx, userID, solved)
	return items, nil
}

func applyOp(ctx context.Context, tx pgx.Tx, userID, topicTag, pathID string, op ProgressOp, intervals []int) (firstSolve bool, err error) {
	switch op.Type {
	case OpStatus:
		return applyStatus(ctx, tx, userID, topicTag, pathID, *op.Status, nil, intervals)
	case OpStarred:
		_, err = setStarred(ctx, tx, userID, topicTag, *op.Starred)
	case OpNoRevision:
		err = setNoRevision(ctx, tx, userID, topicTag, *op.NoRevision, intervals)
	case OpRevisionAt:
		err = setRevisionAt(ctx, tx, userID, topicTag, *op.RevisionAt)
	case OpSolvedAt:
		err = setSolvedAtTx(ctx, tx, userID, topicTag, intervals, *op.SolvedAt)
	case OpReviewAdd:
		err = recordReviewTx(ctx, tx, userID, topicTag, intervals, op.ReviewedAt)
	case OpReviewDate:
		err = updateReviewDateTx(ctx, tx, userID, topicTag, intervals, op.ReviewNo, *op.ReviewedAt)
	case OpReviewUndo:
		err = undoLastReviewTx(ctx, tx, userID, topicTag, intervals)
	case OpReviewReset:
		err = resetReviewsTx(ctx, tx, userID, topicTag, intervals)
	default:
		err = fmt.Errorf("paths: unknown progress op %q", op.Type)
	}
	return false, err
}

func (r *Repo) ResetPathProgress(ctx context.Context, userID, pathID string) (keptShared int, err error) {
	now, err := userNow(ctx, r.pool, userID)
	if err != nil {
		return 0, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("paths: reset progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := restartTx(ctx, tx, userID, pathID, now, ""); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx,
		`DELETE FROM path_item_acks WHERE user_id = $1 AND path_id = $2`, userID, pathID); err != nil {
		return 0, fmt.Errorf("paths: reset progress: acks: %w", err)
	}

	const onOtherSheet = `EXISTS (SELECT 1 FROM path_items o JOIN user_paths up ON up.path_id = o.path_id
	                                WHERE up.user_id = $1 AND o.path_id <> $2 AND o.topic_tag = pi.topic_tag)`
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(DISTINCT pi.topic_tag) FROM path_items pi WHERE pi.path_id = $2 AND `+onOtherSheet,
		userID, pathID).Scan(&keptShared); err != nil {
		return 0, fmt.Errorf("paths: reset progress: count shared: %w", err)
	}

	rows, err := tx.Query(ctx,
		`UPDATE user_problem_progress
		    SET status = 'todo', solved_at = NULL, no_revision = false, is_starred = false
		  WHERE user_id = $1 AND topic_tag IN (
		        SELECT pi.topic_tag FROM path_items pi WHERE pi.path_id = $2 AND NOT `+onOtherSheet+`)
		  RETURNING topic_tag`, userID, pathID)
	if err != nil {
		return 0, fmt.Errorf("paths: reset progress: update: %w", err)
	}
	reset, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("paths: reset progress: collect: %w", err)
	}
	if err := srs.ClearProblems(ctx, tx, userID, reset); err != nil {
		return 0, fmt.Errorf("paths: reset progress: %w", err)
	}
	if err := syncPathTags(ctx, tx, userID, reset); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("paths: reset progress: commit: %w", err)
	}
	return keptShared, nil
}
