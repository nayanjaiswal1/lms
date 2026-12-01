package api

import (
	"context"
	"net/http"
	"time"

	"github.com/mindforge/backend/internal/httputil"
)

// readyHandler answers 503 while ping (the database) fails.
func readyHandler(ping func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			httputil.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, "ok")
	}
}
