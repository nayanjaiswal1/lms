package labauthor

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/labblock"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxBodyBytes    = 1 << 20
	defaultPageSize = 100
	maxPageSize     = 200
	maxYankReason   = 500
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, CodeInvalidInput, "Invalid request body.")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id := chi.URLParam(r, name)
	if _, err := uuid.Parse(id); err != nil {
		httputil.WriteErrorCode(w, http.StatusNotFound, CodeBlockNotFound, "Not found.")
		return "", false
	}
	return id, true
}

func writeErr(w http.ResponseWriter, err error) {
	var inv *InvalidRecipeError
	if errors.As(err, &inv) {
		code := CodeRecipeInvalid
		if allCode(inv.Analysis.Issues, labblock.CodeBlockYanked) {
			code = CodeBlockYanked
		}
		httputil.WriteErrorCodeWithData(w, http.StatusUnprocessableEntity, code, invalidMessage(inv.Analysis), inv.Analysis)
		return
	}
	if errors.Is(err, ErrRateLimited) {
		w.Header().Set("Retry-After", "60")
	}
	httputil.WriteDomainError(w, err, errSpecs, "Something went wrong.")
}

func WriteError(w http.ResponseWriter, err error) { writeErr(w, err) }

func invalidMessage(a *Analysis) string {
	for _, i := range a.Issues {
		if i.Severity == labblock.SeverityError {
			return "The recipe is not valid: " + i.Message
		}
	}
	return "The recipe is not valid."
}

func allCode(issues []labblock.Issue, code string) bool {
	if len(issues) == 0 {
		return false
	}
	for _, i := range issues {
		if i.Code != code {
			return false
		}
	}
	return true
}

func (h *Handler) HandleListBlocks(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	blocks, err := h.svc.repo.ListBlocks(r.Context(), claims.OrgID, BlockFilter{
		Kind: httputil.QueryStr(r, "kind"), Stack: httputil.QueryStr(r, "stack"), Category: httputil.QueryStr(r, "category"),
		Limit:  min(httputil.QueryIntPositive(r, "limit", defaultPageSize), maxPageSize),
		Offset: httputil.QueryIntNonNegative(r, "offset", 0),
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, blocks)
}

func (h *Handler) HandleGetBlock(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	d, err := h.svc.repo.GetBlock(r.Context(), claims.OrgID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

func (h *Handler) HandleCreateBlock(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var m labblock.Manifest
	if !decodeBody(w, r, &m) {
		return
	}
	blockID, versionID, err := h.svc.CreateTextBlock(r.Context(), claims.OrgID, claims.UserID, m)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, map[string]string{"block_id": blockID, "version_id": versionID})
}

func (h *Handler) HandleUpdateBlock(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var m labblock.Manifest
	if !decodeBody(w, r, &m) {
		return
	}
	versionID, err := h.svc.UpdateTextBlock(r.Context(), claims.OrgID, claims.UserID, id, m)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"block_id": id, "version_id": versionID})
}

func (h *Handler) HandleDeleteBlock(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteTextBlock(r.Context(), claims.OrgID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleYankVersion(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "versionID")
	if !ok {
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Reason == "" || len(body.Reason) > maxYankReason {
		writeErr(w, ErrInvalidInput)
		return
	}
	labs, err := h.svc.repo.YankVersion(r.Context(), id, body.Reason, claims.UserID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"affected_labs": labs})
}

func (h *Handler) HandleAffectedLabs(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.RequireClaims(w, r); !ok {
		return
	}
	id, ok := pathID(w, r, "versionID")
	if !ok {
		return
	}
	labs, err := h.svc.repo.AffectedLabs(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"affected_labs": labs})
}

func (h *Handler) HandleListRecipes(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rs, err := h.svc.ListRecipes(r.Context(), claims.OrgID,
		min(httputil.QueryIntPositive(r, "limit", defaultPageSize), maxPageSize), httputil.QueryIntNonNegative(r, "offset", 0))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rs)
}

func (h *Handler) HandleCreateRecipe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var in RecipeInput
	if !decodeBody(w, r, &in) {
		return
	}
	rc, err := h.svc.CreateRecipe(r.Context(), claims.OrgID, claims.UserID, in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, rc)
}

func (h *Handler) HandleGetRecipe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	view, err := h.svc.GetRecipeView(r.Context(), claims.OrgID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, view)
}

func (h *Handler) HandleUpdateRecipe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in RecipeInput
	if !decodeBody(w, r, &in) {
		return
	}
	rc, err := h.svc.UpdateRecipe(r.Context(), claims.OrgID, id, in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rc)
}

func (h *Handler) HandleDeleteRecipe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteRecipe(r.Context(), claims.OrgID, id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) HandleRecipeAnalysis(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	a, err := h.svc.Validate(r.Context(), claims.OrgID, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

func (h *Handler) HandleRecipeCandidates(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	cs, err := h.svc.Candidates(r.Context(), claims.OrgID, id, httputil.QueryStr(r, "kind"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cs)
}

func (h *Handler) HandleTicketDraft(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Persona string `json:"persona"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	d, err := h.svc.TicketDraft(r.Context(), claims.OrgID, claims.UserID, id, body.Persona)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}
