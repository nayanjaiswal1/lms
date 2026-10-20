package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mindforge/backend/internal/config"
)

func TestRequireMetricsToken_UnsetTokenFailsClosedOutsideDev(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	for env, want := range map[string]int{"development": 200, "staging": 404, "production": 404} {
		rec := httptest.NewRecorder()
		RequireMetricsToken(&config.Config{Env: env}, ok).ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
		if rec.Code != want {
			t.Errorf("ENV=%s: got %d, want %d", env, rec.Code, want)
		}
	}
}
