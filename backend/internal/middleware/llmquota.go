package middleware

import (
	"net/http"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/auth"
)

func LLMQuotaContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.GetClaims(r.Context())
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		ctx, trip := ai.WithQuotaUser(ai.WithOrg(r.Context(), claims.OrgID), claims.UserID)
		next.ServeHTTP(&quotaWriter{ResponseWriter: w, trip: trip}, r.WithContext(ctx))
	})
}

type quotaWriter struct {
	http.ResponseWriter
	trip *ai.QuotaTrip
}

func (q *quotaWriter) WriteHeader(code int) {
	if code >= http.StatusInternalServerError && q.trip.Tripped() {
		if q.trip.BudgetTripped() {
			q.Header().Set("X-AI-Limit", "org_budget")
		} else {
			q.Header().Set("Retry-After", "3600")
			q.Header().Set("X-AI-Limit", "user_quota")
		}
		code = http.StatusTooManyRequests
	}
	q.ResponseWriter.WriteHeader(code)
}

func (q *quotaWriter) Unwrap() http.ResponseWriter { return q.ResponseWriter }

func (q *quotaWriter) Flush() {
	_ = http.NewResponseController(q.ResponseWriter).Flush()
}
