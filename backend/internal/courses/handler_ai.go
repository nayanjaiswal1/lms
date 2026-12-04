package courses

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func (h *Handler) GenerateOutline(w http.ResponseWriter, r *http.Request) {
	_, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	if !h.service.ai.Available() {
		httputil.WriteError(w, http.StatusServiceUnavailable, "AI features are not configured.")
		return
	}

	var req struct {
		Topic       string `json:"topic"`
		Level       string `json:"level"`
		ModuleCount int    `json:"module_count"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.service.cfg.LLMTimeout)
	defer cancel()

	outline, _, err := ai.GenerateOutline(ctx, h.service.ai, ai.OutlineParams{
		Topic:       req.Topic,
		Level:       req.Level,
		ModuleCount: req.ModuleCount,
	})
	if err != nil {
		writeOutlineError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, outline)
}

func writeOutlineError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ai.ErrOutlineTopicRequired):
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"topic": "Topic is required."})
	case errors.Is(err, ai.ErrOutlineUnparsable):
		httputil.WriteError(w, http.StatusInternalServerError, "AI returned an invalid response structure.")
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		httputil.WriteError(w, http.StatusServiceUnavailable, "AI response timed out. Please try again.")
	case strings.Contains(err.Error(), "rate_limit"):
		httputil.WriteError(w, http.StatusServiceUnavailable, "AI service is rate-limited. Please wait and try again.")
	case strings.Contains(err.Error(), "api error"):
		httputil.WriteError(w, http.StatusBadGateway, "AI service returned an error. Please try again.")
	default:

		httputil.WriteError(w, http.StatusBadGateway, "AI service is unavailable. Please try again.")
	}
}
