package workspace

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) ProvisionGitlab(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req struct {
		InstallationID *string `json:"installation_id"`
	}
	if !httputil.DecodeJSONAllowEmpty(w, r, &req) {
		return
	}
	project, err := h.service.ProvisionGitlab(r.Context(), pc, req.InstallationID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	maskShareToken(project, pc)
	httputil.WriteJSON(w, http.StatusOK, project)
}

func (h *Handler) GetItemGitlabLinks(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	links, err := h.service.ListItemGitlabLinks(r.Context(), pc, chi.URLParam(r, "itemID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, links)
}
