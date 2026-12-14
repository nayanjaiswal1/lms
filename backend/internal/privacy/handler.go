package privacy

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authevents"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	service *Service
	pool    *pgxpool.Pool
	stepUp  auth.StepUp
}

type stepUpRequest struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (h *Handler) verified(w http.ResponseWriter, r *http.Request, userID string) bool {
	var req stepUpRequest
	return httputil.DecodeJSON(w, r, &req) && h.stepUp(w, r, userID, req.Password, req.Code)
}

func (h *Handler) HandleExport(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.verified(w, r, claims.UserID) {
		return
	}
	data, err := h.service.Export(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not export your data.")
		return
	}
	authevents.Emit(r.Context(), h.pool, r, claims.UserID, authevents.DataExport)
	w.Header().Set("Content-Disposition", `attachment; filename="mindforge-data-export.json"`)
	httputil.WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) HandleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.verified(w, r, claims.UserID) {
		return
	}
	if err := h.service.DeleteAccount(r.Context(), claims.UserID); err != nil {
		slog.Error("privacy: delete account", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not delete your account.")
		return
	}
	authevents.Emit(r.Context(), h.pool, r, claims.UserID, authevents.AccountDeletion)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Your account has been deleted."})
}

func (h *Handler) HandleGetSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	s, err := h.service.repo.GetSettings(r.Context(), claims.UserID)
	if err != nil {
		slog.Error("privacy: get settings", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load your privacy settings.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) HandleSetAIConsent(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Consent bool `json:"consent"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.service.repo.SetAIConsent(r.Context(), claims.UserID, req.Consent); err != nil {
		slog.Error("privacy: set ai consent", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not save your choice.")
		return
	}
	h.HandleGetSettings(w, r)
}

func (h *Handler) HandleSetNominee(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Nominee *Nominee `json:"nominee"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	nominee, fields := normalizeNominee(req.Nominee)
	if fields != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if err := h.service.repo.SetNominee(r.Context(), claims.UserID, nominee); err != nil {
		slog.Error("privacy: set nominee", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not save your nominee.")
		return
	}
	h.HandleGetSettings(w, r)
}
