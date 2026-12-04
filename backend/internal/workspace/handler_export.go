package workspace

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	pc, ok := projectCtxOr500(w, r)
	if !ok {
		return
	}
	kind := chi.URLParam(r, "kind")
	if kind != ExportKindItems && kind != ExportKindTimeLogs && kind != ExportKindMembers {
		httputil.WriteError(w, http.StatusBadRequest, "Unknown export kind.")
		return
	}
	if allowed, retryAfter := h.limiter.Allow(r.Context(), "rl:pw:export:"+pc.UserID, h.cfg.Workspace.ExportPerUserHour, time.Hour); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retryAfter)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.csv"`, pc.ProjectID, kind))

	if err := h.service.ExportCSV(r.Context(), pc, kind, w); err != nil {
		slog.ErrorContext(r.Context(), "workspace: export csv failed mid-stream", "project_id", pc.ProjectID, "kind", kind, "error", err)
	}
}
