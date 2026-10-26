package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrScheduleComplete: every step of the path's revision schedule is already done.
	ErrScheduleComplete = errors.New("paths: every revision step is already done")
	// ErrReviewDate: a revision date in the future, or out of order with its neighbours.
	ErrReviewDate = errors.New("paths: revision date out of order")
	// ErrNoRevision: the user marked this problem "no revision needed", so it can't be revised.
	ErrNoRevision = errors.New("paths: revision is switched off for this problem")
)

// progressSelect loads one progress row with its dated revisions ($1 user, $2 topic_tag).
const progressSelect = `SELECT upp.topic_tag, upp.status, upp.solved_at, upp.revision_at, upp.review_count,
	       upp.notes, upp.is_starred, ` + reviewsSubquery + `, upp.no_revision
	  FROM user_problem_progress upp
	 WHERE upp.user_id = $1 AND upp.topic_tag = $2`

// reviewsSubquery is the revision dates of the progress row `upp`, oldest first.
const reviewsSubquery = `COALESCE((SELECT array_agg(r.reviewed_at ORDER BY r.review_no)
	                                  FROM user_problem_reviews r
	                                 WHERE r.user_id = upp.user_id AND r.topic_tag = upp.topic_tag), '{}')`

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

// GetProgress returns userID's progress on topicTag with its revision dates; ErrNotFound when never touched.
func (r *Repo) GetProgress(ctx context.Context, userID, topicTag string) (PathItem, error) {
	return loadProgress(ctx, r.pool, userID, topicTag)
}

// RestoreProgress puts topicTag's status and revision history back to a GetProgress snapshot
// (before nil: never touched, so back to a cleared "todo"). Notes and the bookmark are left as
// they are — they have their own setters.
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
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, revision_at, review_count, no_revision)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = EXCLUDED.status, solved_at = EXCLUDED.solved_at,
		   revision_at = EXCLUDED.revision_at, review_count = EXCLUDED.review_count,
		   no_revision = EXCLUDED.no_revision`,
		userID, topicTag, snap.Status, snap.SolvedAt, snap.RevisionAt, len(snap.Reviews), snap.NoRevision); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: upsert: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_problem_reviews WHERE user_id = $1 AND topic_tag = $2`, userID, topicTag); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: clear reviews: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_problem_reviews (user_id, topic_tag, review_no, reviewed_at)
		 SELECT $1, $2, t.n, t.at FROM unnest($3::timestamptz[]) WITH ORDINALITY AS t(at, n)`,
		userID, topicTag, snap.Reviews); err != nil {
		return PathItem{}, fmt.Errorf("paths: restore progress: reviews: %w", err)
	}
	if err := syncRoadmapTags(ctx, tx, userID, []string{topicTag}); err != nil {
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

// GetPathSettings returns the user's revision schedule for one path,
// defaulting to DefaultRevisionIntervals when they never customised it.
func (r *Repo) GetPathSettings(ctx context.Context, userID, pathID string) (UserPathSettings, error) {
	var intervals []int
	err := r.pool.QueryRow(ctx,
		`SELECT revision_intervals FROM user_paths WHERE user_id = $1 AND path_id = $2`,
		userID, pathID,
	).Scan(&intervals)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return UserPathSettings{}, fmt.Errorf("paths: get path settings: %w", err)
	}
	if len(intervals) == 0 {
		intervals = DefaultRevisionIntervals()
	}
	return UserPathSettings{RevisionIntervals: intervals}, nil
}

// UpsertPathSettings sets the user's revision schedule for one path and
// re-dates the next revision of every solved problem in it. The caller must
// already track the path (owner or subscriber).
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

// recomputeDue re-dates the next revision of a solved problem from its latest
// milestone (last revision, else the solve) and the schedule; a no-op for any
// problem that is not "done". NULL once every step is done, or when the user marked it "no revision needed".
func recomputeDue(ctx context.Context, tx pgx.Tx, userID, topicTag string, intervals []int) error {
	var solvedAt, lastReview *time.Time
	var count int
	var noRevision bool
	err := tx.QueryRow(ctx,
		`SELECT upp.solved_at, upp.review_count, upp.no_revision,
		        (SELECT max(r.reviewed_at) FROM user_problem_reviews r
		          WHERE r.user_id = upp.user_id AND r.topic_tag = upp.topic_tag)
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
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET revision_at = $3 WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag, due); err != nil {
		return fmt.Errorf("paths: recompute due: update: %w", err)
	}
	return nil
}

// applyStatus moves a topic to status, keeping the revision history coherent:
//   - "todo"    clears solved_at, the next due date, every revision and "no revision needed"
//   - "done"    from todo (or never touched) starts a fresh schedule: solved_at = now,
//     no revisions, due = the first step; from "revisit" it resumes the schedule
//     from the latest milestone. revisionAt, when set, overrides the due date.
//   - "revisit" is due now and keeps the history
//
// intervals is only read for "done" without a revisionAt override.
func applyStatus(ctx context.Context, tx pgx.Tx, userID, topicTag, status string, revisionAt *time.Time, intervals []int) error {
	var prev string
	var solvedAt *time.Time
	var count int
	var noRevision bool
	exists := true
	err := tx.QueryRow(ctx,
		`SELECT status, solved_at, review_count, no_revision FROM user_problem_progress
		  WHERE user_id = $1 AND topic_tag = $2 FOR UPDATE`, userID, topicTag).Scan(&prev, &solvedAt, &count, &noRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		exists = false
	} else if err != nil {
		return fmt.Errorf("paths: apply status: lock: %w", err)
	}

	clearReviews := func() error {
		if _, err := tx.Exec(ctx, `DELETE FROM user_problem_reviews WHERE user_id = $1 AND topic_tag = $2`, userID, topicTag); err != nil {
			return fmt.Errorf("paths: apply status: clear reviews: %w", err)
		}
		return nil
	}

	now := time.Now()
	var due *time.Time
	switch status {
	case "todo":
		if err := clearReviews(); err != nil {
			return err
		}
		solvedAt, count, noRevision = nil, 0, false
	case "done":
		if !exists || prev == "todo" {
			if err := clearReviews(); err != nil {
				return err
			}
			solvedAt, count, noRevision = &now, 0, false
		} else if solvedAt == nil {
			solvedAt = &now
		}
		due = revisionAt
		if noRevision {
			due = nil
		} else if due == nil {
			anchor := *solvedAt
			if count > 0 {
				var last time.Time
				if err := tx.QueryRow(ctx,
					`SELECT max(reviewed_at) FROM user_problem_reviews WHERE user_id = $1 AND topic_tag = $2`,
					userID, topicTag).Scan(&last); err != nil {
					return fmt.Errorf("paths: apply status: last review: %w", err)
				}
				anchor = last
			}
			due = NextDue(anchor, intervals, count)
		}
	case "revisit":
		due = &now
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, revision_at, review_count, no_revision)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET
		   status = EXCLUDED.status, solved_at = EXCLUDED.solved_at,
		   revision_at = EXCLUDED.revision_at, review_count = EXCLUDED.review_count,
		   no_revision = EXCLUDED.no_revision`,
		userID, topicTag, status, solvedAt, due, count, noRevision); err != nil {
		return fmt.Errorf("paths: apply status: upsert: %w", err)
	}
	return nil
}

// intervalsFor resolves the schedule a patch needs: a "done" transition without
// a revisionAt override, or switching "no revision needed" back off. nil when
// the patch does not use one.
func (r *Repo) intervalsFor(ctx context.Context, userID string, p ProgressPatch) ([]int, error) {
	solving := p.Status != nil && *p.Status == "done" && p.RevisionAt == nil
	resuming := p.NoRevision != nil && !*p.NoRevision
	if !solving && !resuming {
		return nil, nil
	}
	s, err := r.GetPathSettings(ctx, userID, p.PathID)
	if err != nil {
		return nil, err
	}
	return s.RevisionIntervals, nil
}

// setNoRevision switches "no revision needed" on (no next due date, history kept) or
// off (the schedule resumes from the latest milestone; a revisit item is due now).
// ErrNotFound unless the problem is solved.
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
		if _, err := tx.Exec(ctx,
			`UPDATE user_problem_progress SET revision_at = $3 WHERE user_id = $1 AND topic_tag = $2`,
			userID, topicTag, due); err != nil {
			return fmt.Errorf("paths: set no revision: due: %w", err)
		}
		return nil
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

// setRevisionAt moves the next due date of a solved (done or revisit) problem; ErrNotFound otherwise.
func setRevisionAt(ctx context.Context, tx pgx.Tx, userID, topicTag string, at time.Time) error {
	tag, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET revision_at = $3
		  WHERE user_id = $1 AND topic_tag = $2 AND status IN ('done', 'revisit')`,
		userID, topicTag, at)
	if err != nil {
		return fmt.Errorf("paths: set revision at: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertProgress sets the status for a topic_tag (see applyStatus). pathID
// picks the revision schedule that dates the first revision when status is
// "done" and revisionAt is nil.
func (r *Repo) UpsertProgress(ctx context.Context, userID, topicTag, status, pathID string, revisionAt *time.Time) (PathItem, error) {
	return r.PatchProgress(ctx, userID, topicTag, ProgressPatch{Status: &status, PathID: pathID, RevisionAt: revisionAt})
}

// UpdateRevision directly reschedules the next revision of an already-"done"
// or "revisit" item — the pick-a-date path. ErrNotFound for a "todo" item.
func (r *Repo) UpdateRevision(ctx context.Context, userID, topicTag string, revisionAt time.Time) (PathItem, error) {
	return r.PatchProgress(ctx, userID, topicTag, ProgressPatch{RevisionAt: &revisionAt})
}

// ProgressPatch is a partial update of the caller's progress on one topic.
// RevisionAt with Status "done" overrides the computed first due date; without
// a Status it reschedules an already-done/revisit item. PathID picks the
// schedule when Status is "done" (RevisionAt nil) or NoRevision is false.
type ProgressPatch struct {
	Status     *string
	PathID     string
	RevisionAt *time.Time
	Notes      *json.RawMessage
	Starred    *bool
	NoRevision *bool // true = no revision needed; false resumes the schedule (needs PathID)
}

// PatchProgress applies every field of p to userID's progress on topicTag in
// one transaction and returns the resulting row.
func (r *Repo) PatchProgress(ctx context.Context, userID, topicTag string, p ProgressPatch) (PathItem, error) {
	intervals, err := r.intervalsFor(ctx, userID, p)
	if err != nil {
		return PathItem{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: patch progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	switch {
	case p.Status != nil:
		err = applyStatus(ctx, tx, userID, topicTag, *p.Status, p.RevisionAt, intervals)
	case p.RevisionAt != nil:
		err = setRevisionAt(ctx, tx, userID, topicTag, *p.RevisionAt)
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
		err = syncRoadmapTags(ctx, tx, userID, []string{topicTag})
	}
	if err != nil {
		return PathItem{}, err
	}
	it, err := loadProgress(ctx, tx, userID, topicTag)
	if err != nil {
		return PathItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PathItem{}, fmt.Errorf("paths: patch progress: commit: %w", err)
	}
	return it, nil
}

// lockedProgress is a progress row held FOR UPDATE with its dated revisions.
type lockedProgress struct {
	status     string
	solvedAt   *time.Time
	reviews    []time.Time
	noRevision bool
}

func lockProgress(ctx context.Context, tx pgx.Tx, userID, topicTag string) (lockedProgress, error) {
	var p lockedProgress
	err := tx.QueryRow(ctx,
		`SELECT upp.status, upp.solved_at, `+reviewsSubquery+`, upp.no_revision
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

// milestone is the date the step after n revisions counts from: the latest
// revision, else the solve.
func (p lockedProgress) milestone() *time.Time {
	if n := len(p.reviews); n > 0 {
		return &p.reviews[n-1]
	}
	return p.solvedAt
}

// inTx runs one change inside a transaction with the path's schedule, then returns the problem's
// reloaded progress. Every revision-history endpoint goes through it.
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

// RecordReview records one more revision ("I revised this"), dated reviewedAt
// (default now), keeps the problem "done" and dates the next step. The date
// can't be in the future or before the previous milestone. ErrNotFound for a
// "todo" problem, ErrNoRevision when it is marked "no revision needed", ErrScheduleComplete once every step is done.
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
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_problem_reviews (user_id, topic_tag, review_no, reviewed_at) VALUES ($1, $2, $3, $4)`,
		userID, topicTag, done+1, at); err != nil {
		return fmt.Errorf("paths: record review: insert: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET status = 'done', review_count = $3, revision_at = $4
		  WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag, done+1, NextDue(at, intervals, done+1)); err != nil {
		return fmt.Errorf("paths: record review: update: %w", err)
	}
	return nil
}

// UpdateReviewDate changes the date of revision number reviewNo (1-based). It
// must stay between the previous milestone and the next revision (or today);
// editing the latest revision re-dates the next step.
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
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_reviews SET reviewed_at = $4 WHERE user_id = $1 AND topic_tag = $2 AND review_no = $3`,
		userID, topicTag, reviewNo, at); err != nil {
		return fmt.Errorf("paths: update review date: %w", err)
	}
	if reviewNo == len(p.reviews) {
		return recomputeDue(ctx, tx, userID, topicTag, intervals)
	}
	return nil
}

// UndoLastReview removes the most recent revision and re-dates the next step
// from the milestone before it. ErrNotFound when there is none.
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
	if _, err := tx.Exec(ctx,
		`DELETE FROM user_problem_reviews WHERE user_id = $1 AND topic_tag = $2 AND review_no = $3`,
		userID, topicTag, n); err != nil {
		return fmt.Errorf("paths: undo review: delete: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET review_count = $3 WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag, n-1); err != nil {
		return fmt.Errorf("paths: undo review: count: %w", err)
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

// ResetReviews clears every revision of a problem and restarts its schedule
// from the solve date. The problem stays solved.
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
		`DELETE FROM user_problem_reviews WHERE user_id = $1 AND topic_tag = $2`, userID, topicTag); err != nil {
		return fmt.Errorf("paths: reset reviews: delete: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE user_problem_progress SET review_count = 0 WHERE user_id = $1 AND topic_tag = $2`,
		userID, topicTag); err != nil {
		return fmt.Errorf("paths: reset reviews: count: %w", err)
	}
	return recomputeDue(ctx, tx, userID, topicTag, intervals)
}

// BulkError says which problem's change failed a bulk request; it unwraps to the cause.
type BulkError struct {
	TopicTag string
	Err      error
}

func (e *BulkError) Error() string {
	return fmt.Sprintf("paths: bulk progress: %s: %v", e.TopicTag, e.Err)
}
func (e *BulkError) Unwrap() error { return e.Err }

// BulkProgress applies every update, in order, in one transaction — all or nothing, so the client's queued
// clicks either all land or none do. It returns the resulting progress of each distinct problem touched, in
// the order first touched. pathID selects the revision schedule.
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

	var order []string
	seen := map[string]bool{}
	for _, u := range updates {
		if !seen[u.TopicTag] {
			seen[u.TopicTag] = true
			order = append(order, u.TopicTag)
		}
		for _, op := range u.Ops {
			if err := applyOp(ctx, tx, userID, u.TopicTag, op, settings.RevisionIntervals); err != nil {
				return nil, &BulkError{TopicTag: u.TopicTag, Err: err}
			}
		}
	}
	if err := syncRoadmapTags(ctx, tx, userID, order); err != nil {
		return nil, err
	}
	items := make([]PathItem, 0, len(order))
	for _, tag := range order {
		it, err := loadProgress(ctx, tx, userID, tag)
		if err != nil {
			return nil, &BulkError{TopicTag: tag, Err: err}
		}
		items = append(items, it)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("paths: bulk progress: commit: %w", err)
	}
	return items, nil
}

// applyOp runs one change inside the bulk transaction, exactly as its single-change endpoint would.
func applyOp(ctx context.Context, tx pgx.Tx, userID, topicTag string, op ProgressOp, intervals []int) error {
	switch op.Type {
	case OpStatus:
		return applyStatus(ctx, tx, userID, topicTag, *op.Status, nil, intervals)
	case OpStarred:
		_, err := setStarred(ctx, tx, userID, topicTag, *op.Starred)
		return err
	case OpNoRevision:
		return setNoRevision(ctx, tx, userID, topicTag, *op.NoRevision, intervals)
	case OpRevisionAt:
		return setRevisionAt(ctx, tx, userID, topicTag, *op.RevisionAt)
	case OpReviewAdd:
		return recordReviewTx(ctx, tx, userID, topicTag, intervals, op.ReviewedAt)
	case OpReviewDate:
		return updateReviewDateTx(ctx, tx, userID, topicTag, intervals, op.ReviewNo, *op.ReviewedAt)
	case OpReviewUndo:
		return undoLastReviewTx(ctx, tx, userID, topicTag, intervals)
	case OpReviewReset:
		return resetReviewsTx(ctx, tx, userID, topicTag, intervals)
	}
	return fmt.Errorf("paths: unknown progress op %q", op.Type)
}

// ResetPathProgress puts every problem of the path back to untouched for userID in one transaction: status todo,
// no solve date, revisions or due date, star off. Notes stay. Progress is per problem, not per sheet, so a problem
// shared with another sheet is reset there too.
func (r *Repo) ResetPathProgress(ctx context.Context, userID, pathID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: reset progress: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var tracked bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_paths WHERE user_id = $1 AND path_id = $2)`, userID, pathID).Scan(&tracked); err != nil {
		return fmt.Errorf("paths: reset progress: check tracked: %w", err)
	}
	if !tracked {
		return ErrNotFound
	}

	const tags = `SELECT topic_tag FROM path_items WHERE path_id = $2`
	if _, err := tx.Exec(ctx,
		`DELETE FROM user_problem_reviews WHERE user_id = $1 AND topic_tag IN (`+tags+`)`, userID, pathID); err != nil {
		return fmt.Errorf("paths: reset progress: clear reviews: %w", err)
	}
	rows, err := tx.Query(ctx,
		`UPDATE user_problem_progress
		    SET status = 'todo', solved_at = NULL, revision_at = NULL, review_count = 0, no_revision = false, is_starred = false
		  WHERE user_id = $1 AND topic_tag IN (`+tags+`)
		  RETURNING topic_tag`, userID, pathID)
	if err != nil {
		return fmt.Errorf("paths: reset progress: update: %w", err)
	}
	reset, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("paths: reset progress: collect: %w", err)
	}
	if err := syncRoadmapTags(ctx, tx, userID, reset); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: reset progress: commit: %w", err)
	}
	return nil
}
