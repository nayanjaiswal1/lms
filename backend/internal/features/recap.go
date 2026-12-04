package features

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	recapFeatureKey = "revision_digest"
	weeklyRecapKey  = "weekly_recap"
)

type RecapAsk struct {
	Nightly bool `json:"ask_nightly"`
	Weekly  bool `json:"ask_weekly"`
}

func (s *Service) RecapAsk(ctx context.Context, userID, orgID string) (RecapAsk, error) {
	st, err := s.repo.RecapState(ctx, userID)
	if err != nil || !st.Enrolled {
		return RecapAsk{}, err
	}
	cfg, err := s.Resolve(ctx, userID, orgID)
	if err != nil {
		return RecapAsk{}, err
	}
	return RecapAsk{
		Nightly: !st.NightlyAnswered && slices.Contains(cfg.OrgFeatures, recapFeatureKey) && !slices.Contains(cfg.Entitlements, recapFeatureKey),
		Weekly:  !st.WeeklyAnswered,
	}, nil
}

func (s *Service) SetRecap(ctx context.Context, userID, orgID string, nightly, weekly *bool) error {
	if nightly != nil {
		cfg, err := s.Resolve(ctx, userID, orgID)
		if err != nil {
			return err
		}
		if !slices.Contains(cfg.OrgFeatures, recapFeatureKey) {
			return ErrFeatureNotOrgEnabled
		}
	}
	return s.repo.SetRecap(ctx, userID, orgID, nightly, weekly)
}

type RecapState struct {
	Enrolled        bool
	NightlyAnswered bool
	WeeklyAnswered  bool
}

func (r *Repo) RecapState(ctx context.Context, userID string) (RecapState, error) {
	var st RecapState
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM enrollments WHERE user_id = $1)
		     OR EXISTS (SELECT 1 FROM user_paths WHERE user_id = $1 AND role = 'subscriber'),
		        COALESCE((SELECT notifications ? $2 FROM user_profiles WHERE user_id = $1), false),
		        COALESCE((SELECT notifications ? $3 FROM user_profiles WHERE user_id = $1), false)`,
		userID, recapFeatureKey, weeklyRecapKey,
	).Scan(&st.Enrolled, &st.NightlyAnswered, &st.WeeklyAnswered)
	if err != nil {
		return RecapState{}, fmt.Errorf("features: recap state: %w", err)
	}
	return st, nil
}

func (r *Repo) SetRecap(ctx context.Context, userID, orgID string, nightly, weekly *bool) error {
	answers := map[string]bool{}
	if nightly != nil {
		answers[recapFeatureKey] = *nightly
	}
	if weekly != nil {
		answers[weeklyRecapKey] = *weekly
	}
	patch, err := json.Marshal(answers)
	if err != nil {
		return fmt.Errorf("features: set recap: marshal: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("features: set recap: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_profiles (user_id, notifications) VALUES ($1, $2::jsonb)
		 ON CONFLICT (user_id) DO UPDATE SET
		   notifications = COALESCE(user_profiles.notifications, '{}'::jsonb) || $2::jsonb`,
		userID, string(patch),
	); err != nil {
		return fmt.Errorf("features: set recap: save answers: %w", err)
	}
	if nightly != nil && *nightly {
		if _, err := tx.Exec(ctx,
			`INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by)
			 SELECT $1, $2, id, $1 FROM permissions WHERE code = 'features.' || $3 AND is_active = true
			 ON CONFLICT DO NOTHING`,
			userID, orgID, recapFeatureKey,
		); err != nil {
			return fmt.Errorf("features: set recap: grant: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("features: set recap: commit: %w", err)
	}
	return nil
}

func (h *Handler) GetRecapPrompt(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	ask, err := h.service.RecapAsk(r.Context(), claims.UserID, claims.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not check the recap prompt.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ask)
}

func (h *Handler) SetRecap(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Nightly *bool `json:"nightly"`
		Weekly  *bool `json:"weekly"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Nightly == nil && req.Weekly == nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"nightly": "Send at least one answer."})
		return
	}
	if err := h.service.SetRecap(r.Context(), claims.UserID, claims.OrgID, req.Nightly, req.Weekly); err != nil {
		writeFeatureFlagError(w, err, "Could not save your choice.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
