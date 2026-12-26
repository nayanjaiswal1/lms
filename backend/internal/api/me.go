package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/nayanjaiswal1/kit/httputil"
)

var meIncludes = map[string]string{
	"permissions":         "/api/me/permissions",
	"features":            "/api/me/features",
	"active_lab_sessions": "/api/labs/sessions/active",
}

func meHandler(mux http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.RequireClaims(w, r)
		if !ok {
			return
		}

		parts := map[string]string{"me": "/api/auth/me"}
		for _, name := range strings.Split(r.URL.Query().Get("include"), ",") {
			switch name = strings.TrimSpace(name); {
			case name == "":
			case name == "org":
				if claims.OrgID != "" {
					parts["org"] = "/api/orgs/" + url.PathEscape(claims.OrgID)
				}
			case meIncludes[name] != "":
				parts[name] = meIncludes[name]
			default:
				httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
					"include": "unknown include " + strconv.Quote(name) + "; allowed: permissions, features, active_lab_sessions, org",
				})
				return
			}
		}

		out := make(map[string]json.RawMessage, len(parts))
		failed := false
		var mu sync.Mutex
		var wg sync.WaitGroup
		for key, path := range parts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				data, code := dispatchGet(mux, r, path)
				mu.Lock()
				defer mu.Unlock()
				if data != nil {
					out[key] = data
				} else if key != "active_lab_sessions" && (code == http.StatusTooManyRequests || code >= http.StatusInternalServerError) {
					failed = true
				}
			}()
		}
		wg.Wait()
		if failed {
			w.Header().Set("Retry-After", "2")
			httputil.WriteError(w, http.StatusServiceUnavailable, "Could not load your account. Try again in a moment.")
			return
		}

		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func dispatchGet(mux http.Handler, r *http.Request, path string) (json.RawMessage, int) {
	ctx := middleware.WithoutUserRateLimit(context.WithValue(r.Context(), chi.RouteCtxKey, nil))
	sub := r.Clone(ctx)
	sub.Method = http.MethodGet
	sub.URL = &url.URL{Path: path}
	sub.RequestURI = path
	sub.Body = http.NoBody
	sub.ContentLength = 0

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, sub)
	if rec.Code != http.StatusOK {
		return nil, rec.Code
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		return nil, http.StatusInternalServerError
	}
	return envelope.Data, rec.Code
}
