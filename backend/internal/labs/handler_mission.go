package labs

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) HandleStartMission(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	session, err := h.service.StartMission(r.Context(), chi.URLParam(r, "sessionID"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"session": session})
}

func (h *Handler) HandleRecordActivity(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body struct {
		Events []ActivityEventInput `json:"events"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if err := h.service.RecordActivity(r.Context(), chi.URLParam(r, "sessionID"), claims.UserID, body.Events); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) HandleGetActivity(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	summary, err := h.service.GetActivity(r.Context(), chi.URLParam(r, "sessionID"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

func (h *Handler) HandleAdminActivity(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	summary, err := h.service.GetOrgActivity(r.Context(), chi.URLParam(r, "sessionID"), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

type labSettingsResponse struct {
	DebugUI string `json:"debug_ui"`
}

func (h *Handler) HandleGetLabSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	mode, err := h.service.DebugUIFor(r.Context(), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, labSettingsResponse{DebugUI: mode})
}

func (h *Handler) HandleSetLabSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body labSettingsResponse
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if err := h.service.SetDebugUI(r.Context(), claims.OrgID, body.DebugUI); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, labSettingsResponse{DebugUI: body.DebugUI})
}
