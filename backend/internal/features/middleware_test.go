package features

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mindforge/backend/internal/auth"
)

func TestRequireFeature(t *testing.T) {
	cases := []struct {
		name string
		cfg  FeatureConfig
		err  error
		want int
	}{
		{"entitled", FeatureConfig{Entitlements: []string{"certificates"}}, nil, http.StatusOK},
		{"not entitled", FeatureConfig{Entitlements: []string{"wiki"}}, nil, http.StatusForbidden},
		{"locked by tier", FeatureConfig{LockedInfo: map[string]LockedFeatureInfo{"certificates": {}}}, nil, http.StatusForbidden},
		{"resolve error", FeatureConfig{}, errors.New("db down"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resolve := func(context.Context, string, string) (FeatureConfig, error) { return c.cfg, c.err }
			h := requireFeature(resolve, "certificates")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: "u", OrgID: "o"}))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}

	h := requireFeature(nil, "certificates")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", rec.Code)
	}
}
