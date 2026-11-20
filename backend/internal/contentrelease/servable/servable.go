// Package servable answers one question for every path that starts new
// learner activity on a course (enrolling, starting a lab session): is the
// course's content currently servable? It depends only on pgx so the courses
// and labs packages can import it without a cycle through the verify runtime.
package servable

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrNotServable is returned for a bundle course that has no verified active
// release (never activated, or its release was yanked with no replacement).
// Running sessions and existing enrollments are not affected: only entry
// points call Check.
var ErrNotServable = errors.New("servable: course has no verified active release")

// Querier is satisfied by *pgxpool.Pool and pgx.Tx.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Check returns ErrNotServable when courseID is a bundle course whose active
// release is missing or not verified. Legacy courses and unknown ids pass.
func Check(ctx context.Context, q Querier, courseID string) error {
	var bad bool
	err := q.QueryRow(ctx, `SELECT c.source = 'bundle' AND COALESCE(r.status, '') <> 'verified'
		FROM courses c LEFT JOIN content_releases r ON r.id = c.active_release_id
		WHERE c.id = $1`, courseID).Scan(&bad)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("servable.Check: %w", err)
	}
	if bad {
		return ErrNotServable
	}
	return nil
}
