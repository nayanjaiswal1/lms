package sitestatus

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Router struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Router { return &Router{pool: pool} }

func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/site-status", rt.getPublic)
}

func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/site-status", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/", rt.getAdmin)
		r.Put("/banner", rt.putBanner)
		r.Delete("/banner", rt.deleteBanner)
		r.Put("/maintenance", rt.putMaintenance)
	})
}

type publicBanner struct {
	Message     string     `json:"message"`
	Severity    string     `json:"severity"`
	Dismissible bool       `json:"dismissible"`
	EndsAt      *time.Time `json:"ends_at"`

	Version string `json:"version"`
}

type publicStatus struct {
	Banner      *publicBanner                `json:"banner"`
	Maintenance platformsettings.Maintenance `json:"maintenance"`
}

func (rt *Router) getPublic(w http.ResponseWriter, r *http.Request) {
	st, err := platformsettings.ReadSiteStatus(r.Context(), rt.pool)
	if err != nil {
		slog.ErrorContext(r.Context(), "site status: read failed", "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load the site status.")
		return
	}
	out := publicStatus{Maintenance: st.Maintenance}
	if b := st.Banner; b != nil && b.ActiveAt(time.Now()) {
		out.Banner = &publicBanner{
			Message: b.Message, Severity: b.Severity, Dismissible: b.Dismissible, EndsAt: b.EndsAt,
			Version: st.Version.UTC().Format(time.RFC3339Nano),
		}
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

type adminStatus struct {
	Banner      *platformsettings.Banner     `json:"banner"`
	Maintenance platformsettings.Maintenance `json:"maintenance"`
}

func (rt *Router) getAdmin(w http.ResponseWriter, r *http.Request) {
	st, err := platformsettings.ReadSiteStatus(r.Context(), rt.pool)
	if err != nil {
		slog.ErrorContext(r.Context(), "site status: admin read failed", "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load the site status.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, adminStatus{Banner: st.Banner, Maintenance: st.Maintenance})
}

func (rt *Router) putBanner(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var b platformsettings.Banner
	if !httputil.DecodeJSON(w, r, &b) {
		return
	}
	saved, err := platformsettings.SetBanner(r.Context(), rt.pool, b, claims.UserID)
	if err != nil {
		rt.writeError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, saved)
}

func (rt *Router) deleteBanner(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	if err := platformsettings.ClearBanner(r.Context(), rt.pool, claims.UserID); err != nil {
		rt.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *Router) putMaintenance(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var m platformsettings.Maintenance
	if !httputil.DecodeJSON(w, r, &m) {
		return
	}
	saved, err := platformsettings.SetMaintenance(r.Context(), rt.pool, m, claims.UserID)
	if err != nil {
		rt.writeError(w, r, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, saved)
}

func (rt *Router) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, platformsettings.ErrInvalid) {
		httputil.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	slog.ErrorContext(r.Context(), "site status: save failed", "err", err)
	httputil.WriteError(w, http.StatusInternalServerError, "Failed to save the site status.")
}
