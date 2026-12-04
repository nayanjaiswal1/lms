package mentoring

import (
	"net/http"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) ReportMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason      string  `json:"reason"`
		Description string  `json:"description"`
		TicketID    *string `json:"ticket_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	report, err := h.service.ReportMentor(r.Context(), claims.OrgID, httputil.URLParam(r, "mentorID"), claims.UserID, req.Reason, req.Description, req.TicketID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, report)
}

func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	reports, err := h.service.ListReports(r.Context(), claims.OrgID, httputil.QueryStrPtr(r, "status"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"reports": reports})
}

func (h *Handler) ResolveReport(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Status         string `json:"status"`
		ResolutionNote string `json:"resolution_note"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	report, err := h.service.ResolveReport(r.Context(), claims.OrgID, httputil.URLParam(r, "reportID"), claims.UserID, req.Status, req.ResolutionNote)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, report)
}
