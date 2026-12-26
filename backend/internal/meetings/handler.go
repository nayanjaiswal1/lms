package meetings

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

const Permission = "admin.manage_security"

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterPublicRoutes(r chi.Router, optionalAuth func(http.Handler) http.Handler) {
	r.With(optionalAuth).Get(CallbackPath, h.callback)
}

func (h *Handler) RegisterRoutes(r chi.Router, perms *authz.Service) {
	r.Route("/api/org/meeting-providers", func(r chi.Router) {
		r.Use(authz.RequirePermission(perms, Permission))
		r.Get("/", h.list)
		r.Put("/default", h.setDefault)
		r.Post("/{provider}/connect", h.connect)
		r.Delete("/{provider}", h.disconnect)
	})
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotConfigured: {Status: http.StatusNotFound, Message: "This meeting provider is not set up on this server."},
	ErrNotConnected:  {Status: http.StatusNotFound, Message: "This meeting provider is not connected."},
}, "Could not complete the meeting provider request.")

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := h.svc.Connections(r.Context(), claims.OrgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"providers": items})
}

func (h *Handler) connect(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	target, err := h.svc.StartConnect(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "provider"))
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"authorize_url": target})
}

func (h *Handler) disconnect(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Disconnect(r.Context(), claims.OrgID, claims.UserID, httputil.URLParam(r, "provider")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) setDefault(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Provider string `json:"provider"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.svc.SetDefault(r.Context(), claims.OrgID, claims.UserID, req.Provider); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	done := func(result string) {
		http.Redirect(w, r, h.svc.appURL+"/org/settings/integrations?meetings="+url.QueryEscape(result), http.StatusSeeOther)
	}
	q := r.URL.Query()
	claims, ok := auth.GetClaims(r.Context())
	switch {
	case !ok:
		done("sign_in")
		return
	case q.Get("error") != "":
		done("denied")
		return
	case q.Get("state") == "" || q.Get("code") == "":
		done("invalid")
		return
	}
	err := h.svc.CompleteConnect(r.Context(), claims.UserID, q.Get("state"), q.Get("code"))
	switch {
	case err == nil:
		done("connected")
	case errors.Is(err, ErrStateInvalid):
		done("invalid")
	case errors.Is(err, ErrNoConsent):
		done("no_access")
	default:
		slog.ErrorContext(r.Context(), "meetings: connect provider", "error", err)
		done("failed")
	}
}
