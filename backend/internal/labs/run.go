package labs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	snippetRateLimitSeconds = 2

	DefaultSnippetDailyLimit = 200

	snippetQuotaWindow = 24 * time.Hour

	maxSnippetCodeBytes = 64 * 1024
)

type SnippetResult struct {
	ExitOK bool   `json:"exit_ok"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

func (s *Service) RunSnippet(ctx context.Context, userID, language, code string) (*SnippetResult, error) {
	rateLimitKey := fmt.Sprintf("lab:snippet:rate:%s", userID)
	if err := s.acquireCooldown(ctx, rateLimitKey, snippetRateLimitSeconds*time.Second, "labs.Service.RunSnippet"); err != nil {
		return nil, fmt.Errorf("labs.RunSnippet: %w", err)
	}

	if ok, _ := s.snippetLimiter.Allow(ctx, "lab:snippet:daily:"+userID, s.snippetDailyLimit, snippetQuotaWindow); !ok {
		return nil, ErrSnippetQuotaExceeded
	}

	execCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	exitOK, stdout, stderr, execErr := s.piston.Execute(execCtx, language, code)
	if execErr != nil {
		if errors.Is(execErr, ErrExecutorUnavailable) {
			return nil, ErrExecutorUnavailable
		}
		slog.Error("labs.Service.RunSnippet: execute", "error", execErr)
		return &SnippetResult{ExitOK: false, Stderr: "Execution failed. Please try again."}, nil
	}
	return &SnippetResult{ExitOK: exitOK, Stdout: stdout, Stderr: stderr}, nil
}

func (h *Handler) HandleRunSnippet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	var body struct {
		Language string `json:"language"`
		Code     string `json:"code"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Code) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Write some code before you run it.")
		return
	}
	if len(body.Code) > maxSnippetCodeBytes {
		httputil.WriteError(w, http.StatusBadRequest, "Code is too long to run.")
		return
	}
	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if _, supported := pistonLabLanguages[lang]; !supported {
		httputil.WriteError(w, http.StatusBadRequest, "Unsupported language.")
		return
	}

	result, err := h.service.RunSnippet(r.Context(), claims.UserID, lang, body.Code)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}
