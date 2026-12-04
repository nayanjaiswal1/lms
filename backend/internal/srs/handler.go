package srs

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	repo *Repo
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{repo: NewRepo(pool)}
}

func (h *Handler) SetReviewHook(f func(ctx context.Context, userID, cardID string, quality int)) {
	h.repo.OnReview = f
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Not found."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

func (h *Handler) GetDueCards(w http.ResponseWriter, r *http.Request) {
	h.writeCards(w, r, h.repo.GetDueCards)
}

func (h *Handler) GetStrugglingCards(w http.ResponseWriter, r *http.Request) {
	h.writeCards(w, r, h.repo.GetStrugglingCards)
}

func (h *Handler) writeCards(w http.ResponseWriter, r *http.Request, load func(context.Context, string) ([]Card, error)) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	cards, err := load(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, DueCardsResponse{Cards: cards, Total: len(cards)})
}

func (h *Handler) ReviewCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req ReviewRequest
	if err := httputil.DecodeJSON(w, r, &req); !err {
		return
	}
	if req.CardID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"card_id": "card_id is required.",
		})
		return
	}
	if req.Quality < 0 || req.Quality > 3 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"quality": "quality must be between 0 and 3.",
		})
		return
	}

	attempt, ok := req.Attempt.Normalized()
	if !ok {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"mode": "mode must be flashcard, mcq or free_text.",
		})
		return
	}

	result, err := ReviewCard(r.Context(), h.repo, claims.UserID, req.CardID, req.Quality, attempt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) CreateCard(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CreateCardRequest
	if err := httputil.DecodeJSON(w, r, &req); !err {
		return
	}
	if req.Front == "" || req.Back == "" {
		fields := map[string]string{}
		if req.Front == "" {
			fields["front"] = "front is required."
		}
		if req.Back == "" {
			fields["back"] = "back is required."
		}
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if req.SourceType == "" {
		req.SourceType = "manual"
	}

	card, err := h.repo.CreateCard(r.Context(), claims.UserID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, card)
}
