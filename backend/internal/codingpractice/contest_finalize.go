package codingpractice

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/rewards"
)

const (
	HandlerContestFinalize = "contests.finalize"

	finalizeBatch = 20
	nobody        = "00000000-0000-0000-0000-000000000000"
)

type FinalizeHandler struct{ svc *service }

func NewFinalizeHandler(pool *pgxpool.Pool, rdb *redis.Client, rewardsSvc *rewards.Service, cfg *config.Config) *FinalizeHandler {
	return &FinalizeHandler{svc: newService(pool, rdb, nil, rewardsSvc, cfg)}
}

func (h *FinalizeHandler) Handle(ctx context.Context, _ jobs.Job) error {
	n, err := h.svc.finalizeDue(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", HandlerContestFinalize, err)
	}
	if n > 0 {
		slog.Info("contests.finalize: finalized contests", "count", n)
	}
	return nil
}

func (s *service) finalizeDue(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, org_id FROM contests
		  WHERE published_at IS NOT NULL AND finalized_at IS NULL AND ends_at <= now()
		  ORDER BY ends_at LIMIT $1`, finalizeBatch)
	if err != nil {
		return 0, fmt.Errorf("list due: %w", err)
	}
	due, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]string, error) {
		var v [2]string
		return v, r.Scan(&v[0], &v[1])
	})
	if err != nil {
		return 0, fmt.Errorf("list due: %w", err)
	}
	done := 0
	for _, d := range due {
		if err := s.finalizeContest(ctx, d[1], d[0]); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}

func (s *service) finalizeContest(ctx context.Context, orgID, contestID string) error {
	c, err := s.loadContest(ctx, learner{orgID: orgID, userID: nobody}, true, contestID)
	if err != nil {
		return fmt.Errorf("finalize %s: %w", contestID, err)
	}
	_, board, err := s.computeBoard(ctx, c, c.EndsAt)
	if err != nil {
		return fmt.Errorf("finalize %s: %w", contestID, err)
	}
	for _, row := range board {
		if row.Rank != 1 || row.Solved == 0 || s.rewards == nil {
			continue
		}
		s.rewards.GrantEventBadges(ctx, row.UserID, orgID, rewards.EventContestWinner)
		refType := "contest"
		s.rewards.AwardXP(ctx, rewards.AwardXPRequest{
			UserID: row.UserID, OrgID: orgID, Reason: "contest_won",
			RefID: &contestID, RefType: &refType, XP: rewards.XPContestWinner, DedupeKey: "contest:" + contestID,
		})
	}
	users := make([]string, len(board))
	ranks, solved, scores, penalties := make([]int32, len(board)), make([]int32, len(board)), make([]int32, len(board)), make([]int32, len(board))
	for i, r := range board {
		users[i], ranks[i], solved[i], scores[i], penalties[i] = r.UserID, int32(r.Rank), int32(r.Solved), int32(r.Score), int32(r.PenaltyMinutes)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE contests SET finalized_at = now() WHERE id = $1 AND finalized_at IS NULL`, contestID)
		if err != nil {
			return fmt.Errorf("finalize %s: mark: %w", contestID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO contest_results (contest_id, user_id, rank, solved, score, penalty_minutes)
			 SELECT $1, x.u, x.r, x.s, x.sc, x.p
			   FROM unnest($2::uuid[], $3::int[], $4::int[], $5::int[], $6::int[]) AS x(u, r, s, sc, p)`,
			contestID, users, ranks, solved, scores, penalties); err != nil {
			return fmt.Errorf("finalize %s: results: %w", contestID, err)
		}
		return nil
	})
}
