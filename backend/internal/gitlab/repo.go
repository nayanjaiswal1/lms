package gitlab

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var (
	ErrNotFound = errors.New("gitlab: not found")

	ErrConflict = errors.New("gitlab: conflict")

	ErrNoOAuthApp = errors.New("gitlab: no oauth application configured for this installation")

	ErrStateExpired = errors.New("gitlab: oauth state expired")

	ErrAlreadyOnTeam = errors.New("gitlab: this student is already on a team for this assignment")

	ErrLateNotAllowed = errors.New("gitlab: late submissions are not allowed for this checkpoint")

	ErrScoreOutOfRange = errors.New("gitlab: score out of range")

	ErrInvalidWebhookToken = errors.New("gitlab: invalid webhook token")

	ErrInsufficientApprovals = errors.New("gitlab: not enough approvals to merge this checkpoint")

	ErrCannotDeleteDefault = errors.New("gitlab: cannot delete the default installation while other installations exist")

	ErrOverrideNotAllowed = errors.New("gitlab: this organization does not allow per-project GitLab overrides")

	ErrAssigneeNotOnTeam = errors.New("gitlab: assignee is not a member of this team")

	ErrGroupNotFound = errors.New("gitlab: group not found in this organization")

	ErrNotGroupStudent = errors.New("gitlab: team members must be students of the project's group")

	ErrForbidden = errors.New("gitlab: no access to this project's group")
)

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gitlab: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("gitlab.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gitlab: commit tx: %w", err)
	}
	return nil
}
