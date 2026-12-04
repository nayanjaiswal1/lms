package workspace

import (
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) ListWorkItems(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	f := ItemFilter{
		Type:            httputil.QueryStr(r, "type"),
		Status:          httputil.QueryStr(r, "status"),
		TrackID:         httputil.QueryStr(r, "track"),
		AssigneeID:      httputil.QueryStr(r, "assignee"),
		ParentID:        httputil.QueryStr(r, "parent"),
		FeatureID:       httputil.QueryStr(r, "feature"),
		EpicID:          httputil.QueryStr(r, "epic"),
		ReleaseID:       httputil.QueryStr(r, "release"),
		SprintID:        httputil.QueryStr(r, "sprint"),
		Severity:        httputil.QueryStr(r, "severity"),
		Q:               httputil.QueryStr(r, "q"),
		IncludeArchived: httputil.QueryBool(r, "archived"),
		Cursor:          httputil.QueryStr(r, "cursor"),
		Limit:           httputil.QueryIntPositive(r, "limit", PageSizeDefault),
	}
	if f.Severity != "" && f.Severity != SeverityNone && !slices.Contains(BugSeverities, f.Severity) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"severity": "severity must be none, S1, S2, S3 or S4."})
		return
	}
	page, err := h.service.ListWorkItems(r.Context(), pc, f)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) CreateWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req CreateWorkItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	result, err := h.service.CreateWorkItem(r.Context(), pc, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, result)
}

func (h *Handler) ListSimilarItems(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	items, err := h.service.ListSimilarItems(r.Context(), pc, httputil.QueryStr(r, "q"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) GetWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	detail, err := h.service.GetWorkItem(r.Context(), pc, chi.URLParam(r, "itemID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

func (h *Handler) UpdateWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req UpdateWorkItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	item, err := h.service.UpdateWorkItem(r.Context(), pc, chi.URLParam(r, "itemID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) MoveWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req MoveWorkItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	item, err := h.service.MoveWorkItem(r.Context(), pc, chi.URLParam(r, "itemID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) ArchiveWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	if err := h.service.ArchiveWorkItem(r.Context(), pc, chi.URLParam(r, "itemID")); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{})
}

func (h *Handler) DeleteWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteWorkItem(r.Context(), pc, chi.URLParam(r, "itemID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) TransitionWorkItem(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req TransitionRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	item, err := h.service.TransitionItem(r.Context(), pc, chi.URLParam(r, "itemID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) SetAssignees(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req SetAssigneesRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	assignees, err := h.service.SetAssignees(r.Context(), pc, chi.URLParam(r, "itemID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignees)
}

func (h *Handler) CreateItemLink(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	var req CreateLinkRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	link, err := h.service.CreateLink(r.Context(), pc, chi.URLParam(r, "itemID"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, link)
}

func (h *Handler) DeleteItemLink(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	err := h.service.DeleteLink(r.Context(), pc, chi.URLParam(r, "itemID"), chi.URLParam(r, "toItemID"), chi.URLParam(r, "kind"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListItemEvents(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	page, err := h.service.ListItemEvents(r.Context(), pc, chi.URLParam(r, "itemID"),
		httputil.QueryStr(r, "cursor"), httputil.QueryIntPositive(r, "limit", PageSizeDefault))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}
