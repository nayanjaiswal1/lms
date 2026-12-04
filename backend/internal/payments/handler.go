package payments

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/config"
	"github.com/nayanjaiswal1/kit/httputil"
)

type PublicConfig struct {
	Currency string `json:"currency"`
}

func RegisterPublicRoutes(r chi.Router, cfg *config.Config) {
	r.Get("/api/public/payments/config", func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, PublicConfig{Currency: cfg.PaymentsCurrency})
	})
}
