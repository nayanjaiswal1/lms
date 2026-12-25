package codingpractice

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/courses"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	giveUpAttempts     = 3
	maxHintPenaltyPct  = 50
	editorialLockedMsg = "editorial_locked"
)

var (
	errEditorialLocked = errors.New("codingpractice: editorial locked")
	errNoEditorial     = errors.New("codingpractice: problem has no editorial")
	errNoMoreHints     = errors.New("codingpractice: no more hints")
	errTooFewAttempts  = errors.New("codingpractice: too few attempts to give up")
)

type HintView struct {
	Count      int      `json:"count"`
	Revealed   []string `json:"revealed"`
	PenaltyPct int      `json:"penalty_pct"`
}

type EditorialView struct {
	Unlocked      bool `json:"unlocked"`
	AttemptsToGo  int  `json:"attempts_to_go"`
	SolvedWithout bool `json:"solved_without_help"`
}

type Editorial struct {
	Markdown string `json:"markdown"`
}

type helpState struct {
	hintsRevealed    int
	attempts         int
	solved, gaveUp   bool
	helped, reviewer bool
}

func (h helpState) editorialUnlocked() bool { return h.solved || h.gaveUp || h.reviewer }

func hintView(c assessment.CodingContent, revealed int) *HintView {
	if len(c.Hints) == 0 {
		return nil
	}
	return &HintView{Count: len(c.Hints), Revealed: append([]string{}, c.Hints[:min(revealed, len(c.Hints))]...), PenaltyPct: c.HintPenaltyPct}
}

func editorialView(c assessment.CodingContent, h helpState) *EditorialView {
	if strings.TrimSpace(c.Editorial) == "" {
		return nil
	}
	return &EditorialView{Unlocked: h.editorialUnlocked(), AttemptsToGo: max(giveUpAttempts-h.attempts, 0), SolvedWithout: h.solved && !h.helped}
}

func xpAfterHints(xp, revealed, penaltyPct int) int {
	return xp * (100 - min(max(revealed*penaltyPct, 0), maxHintPenaltyPct)) / 100
}

func (s *service) isReviewer(ctx context.Context, l learner) (bool, error) {
	if s.authz == nil {
		return false, nil
	}
	ok, err := s.authz.HasPermission(ctx, l.userID, l.orgID, courses.PermissionEdit)
	if err != nil {
		return false, fmt.Errorf("codingpractice.isReviewer: %w", err)
	}
	return ok, nil
}

func (s *service) helpState(ctx context.Context, l learner, problemID string) (helpState, error) {
	var h helpState
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(h.hints_revealed, 0), h.gave_up_at IS NOT NULL, h.helped_at IS NOT NULL, a.attempts, a.solved
		   FROM (SELECT COUNT(*) AS attempts, COALESCE(bool_or(status = $4), false) AS solved
		           FROM coding_problem_submissions
		          WHERE problem_id = $1 AND user_id = $2 AND org_id = $3) a
		   LEFT JOIN coding_problem_help h ON h.problem_id = $1 AND h.user_id = $2 AND h.org_id = $3`,
		problemID, l.userID, l.orgID, statusAccepted,
	).Scan(&h.hintsRevealed, &h.gaveUp, &h.helped, &h.attempts, &h.solved)
	if err != nil {
		return helpState{}, fmt.Errorf("codingpractice.helpState: %w", err)
	}
	if h.reviewer, err = s.isReviewer(ctx, l); err != nil {
		return helpState{}, err
	}
	return h, nil
}

func (s *service) revealHint(ctx context.Context, l learner, problemID string, index int) (*HintView, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(p.content.Hints) {
		return nil, errNoMoreHints
	}
	var revealed int
	err = s.pool.QueryRow(ctx,
		`INSERT INTO coding_problem_help AS h (user_id, problem_id, org_id, hints_revealed)
		 VALUES ($1, $2, $3, CASE WHEN $4 = 0 THEN 1 ELSE 0 END)
		 ON CONFLICT (user_id, problem_id, org_id) DO UPDATE
		   SET hints_revealed = CASE WHEN h.hints_revealed = $4 THEN h.hints_revealed + 1 ELSE h.hints_revealed END,
		       updated_at = now()
		 RETURNING hints_revealed`,
		l.userID, p.id, l.orgID, index).Scan(&revealed)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.revealHint: %w", err)
	}
	return hintView(p.content, revealed), nil
}

func (s *service) giveUp(ctx context.Context, l learner, problemID string) (*EditorialView, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.content.Editorial) == "" {
		return nil, errNoEditorial
	}
	h, err := s.helpState(ctx, l, p.id)
	if err != nil {
		return nil, err
	}
	if h.editorialUnlocked() {
		return editorialView(p.content, h), nil
	}
	if h.attempts < giveUpAttempts {
		return nil, errTooFewAttempts
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO coding_problem_help AS h (user_id, problem_id, org_id, gave_up_at) VALUES ($1, $2, $3, now())
		 ON CONFLICT (user_id, problem_id, org_id) DO UPDATE
		   SET gave_up_at = COALESCE(h.gave_up_at, now()), updated_at = now()`,
		l.userID, p.id, l.orgID); err != nil {
		return nil, fmt.Errorf("codingpractice.giveUp: %w", err)
	}
	h.gaveUp = true
	return editorialView(p.content, h), nil
}

func (s *service) editorial(ctx context.Context, l learner, problemID string) (Editorial, error) {
	p, err := s.problem(ctx, l, problemID)
	if err != nil {
		return Editorial{}, err
	}
	if strings.TrimSpace(p.content.Editorial) == "" {
		return Editorial{}, errNoEditorial
	}
	h, err := s.helpState(ctx, l, p.id)
	if err != nil {
		return Editorial{}, err
	}
	if !h.editorialUnlocked() {
		return Editorial{}, errEditorialLocked
	}
	if !h.solved && !h.helped {
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO coding_problem_help AS h (user_id, problem_id, org_id, helped_at) VALUES ($1, $2, $3, now())
			 ON CONFLICT (user_id, problem_id, org_id) DO UPDATE
			   SET helped_at = COALESCE(h.helped_at, now()), updated_at = now()`,
			l.userID, p.id, l.orgID); err != nil {
			return Editorial{}, fmt.Errorf("codingpractice.editorial: %w", err)
		}
	}
	return Editorial{Markdown: p.content.Editorial}, nil
}

func (s *service) hintsRevealed(ctx context.Context, l learner, problemID string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT hints_revealed FROM coding_problem_help WHERE user_id = $1 AND problem_id = $2 AND org_id = $3`,
		l.userID, problemID, l.orgID).Scan(&n)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("codingpractice.hintsRevealed: %w", err)
	}
	return n, nil
}

func (h *Handler) revealHint(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Index int `json:"index"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	view, err := h.svc.revealHint(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "problemID"), req.Index)
	write(w, view, err)
}

func (h *Handler) giveUp(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	view, err := h.svc.giveUp(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "problemID"))
	write(w, view, err)
}

func (h *Handler) editorial(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	body, err := h.svc.editorial(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "problemID"))
	write(w, body, err)
}
