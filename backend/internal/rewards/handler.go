package rewards

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListDefinitions(w http.ResponseWriter, r *http.Request) {
	defs, err := h.svc.ListDefinitions(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load badge definitions.")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"definitions": defs})
}

func (h *Handler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	profile, err := h.svc.GetUserRewardProfile(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load reward profile.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, profile)
}

func (h *Handler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	q := r.URL.Query()
	scope := q.Get("scope")
	if scope == "" {
		scope = "org"
	}
	scopeID := q.Get("scope_id")
	featureType := q.Get("feature_type")
	limit := httputil.QueryIntNonNegative(r, "limit", 20)
	offset := httputil.QueryIntNonNegative(r, "offset", 0)
	if limit > 100 {
		limit = 100
	}

	if period := q.Get("period"); period != "" && period != "all" {
		h.periodLeaderboard(w, r, claims, scope, period, limit, offset)
		return
	}

	key, ok2 := h.resolveLBKey(w, r, scope, scopeID, featureType, claims.OrgID)
	if !ok2 {
		return
	}

	entries, err := h.svc.GetLeaderboard(r.Context(), key, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
		return
	}
	rank, xp, err := h.svc.GetUserRank(r.Context(), key, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
		return
	}
	if scope == "global" {
		if entries, err = h.svc.HideIdentities(r.Context(), entries, claims.UserID); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
			return
		}
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
		"me": map[string]any{
			"rank": rank,
			"xp":   xp,
		},
	})
}

func (h *Handler) periodLeaderboard(w http.ResponseWriter, r *http.Request, claims *auth.Claims, scope, period string, limit, offset int) {
	since, ok := PeriodSince(period, time.Now())
	if !ok || (scope != "global" && scope != "org") {
		httputil.WriteError(w, http.StatusBadRequest, "Period filter supports week or month on global and org leaderboards.")
		return
	}
	orgID := ""
	if scope == "org" {
		orgID = claims.OrgID
	}
	entries, err := h.svc.PeriodLeaderboard(r.Context(), orgID, since, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
		return
	}
	if scope == "global" {
		if entries, err = h.svc.HideIdentities(r.Context(), entries, claims.UserID); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
			return
		}
	}
	rank, xp, err := h.svc.PeriodUserRank(r.Context(), orgID, since, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"entries": entries,
		"me":      map[string]any{"rank": rank, "xp": xp},
	})
}

func (h *Handler) GetMyRank(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	scope := q.Get("scope")
	if scope == "" {
		scope = "org"
	}
	key, ok2 := h.resolveLBKey(w, r, scope, q.Get("scope_id"), q.Get("feature_type"), claims.OrgID)
	if !ok2 {
		return
	}
	rank, xp, err := h.svc.GetUserRank(r.Context(), key, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load rank.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"rank": rank, "xp": xp, "scope": scope})
}

func (h *Handler) resolveLBKey(w http.ResponseWriter, r *http.Request, scope, scopeID, featureType, orgID string) (string, bool) {
	if scope == "org" || scope == "feature" {
		if scopeID != "" && scopeID != orgID {
			httputil.WriteError(w, http.StatusForbidden, "You cannot view this leaderboard.")
			return "", false
		}
		scopeID = orgID
	}
	key, ok := buildLBKey(scope, scopeID, featureType, orgID)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid leaderboard scope or missing scope_id.")
		return "", false
	}
	if _, ok := scopeOwnerSQL[scope]; ok {
		if _, err := uuid.Parse(scopeID); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid scope_id.")
			return "", false
		}
	}
	owned, err := h.svc.ScopeInOrg(r.Context(), scope, scopeID, orgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load leaderboard.")
		return "", false
	}
	if !owned {
		httputil.WriteError(w, http.StatusForbidden, "You cannot view this leaderboard.")
		return "", false
	}
	return key, true
}

func anonymiseGlobal(entries []LeaderboardEntry, callerID string, named map[string]namedLearner) []LeaderboardEntry {
	for i := range entries {
		if entries[i].UserID == callerID {
			continue
		}
		learner, shown := named[entries[i].UserID]
		entries[i].UserID = "anon-" + strconv.Itoa(entries[i].Rank)
		if shown {
			entries[i].Name = learner.Name
			entries[i].ProfileSlug = learner.Slug
			continue
		}
		entries[i].Name = "Learner"
		entries[i].AvatarURL = nil
	}
	return entries
}

func buildLBKey(scope, scopeID, featureType, defaultOrgID string) (string, bool) {
	switch scope {
	case "global":
		return "leaderboard:global", true
	case "org":
		id := scopeID
		if id == "" {
			id = defaultOrgID
		}
		if id == "" {
			return "", false
		}
		return "leaderboard:org:" + id, true
	case "group":
		if scopeID == "" {
			return "", false
		}
		return "leaderboard:group:" + scopeID, true
	case "course":
		if scopeID == "" {
			return "", false
		}
		return "leaderboard:course:" + scopeID, true
	case "feature":
		id := scopeID
		if id == "" {
			id = defaultOrgID
		}
		if id == "" || featureType == "" {
			return "", false
		}
		return "leaderboard:feature:org:" + id + ":" + featureType, true
	}
	return "", false
}
