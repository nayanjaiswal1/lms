package accessrequests

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/nayanjaiswal1/kit/captcha"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/nayanjaiswal1/kit/httputil"
	kitmw "github.com/nayanjaiswal1/kit/middleware"
)

const maxReasonLen = 1000

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:            {Status: http.StatusNotFound, Message: "Request not found or already reviewed."},
	ErrApproverCannotGrant: {Status: http.StatusConflict, Message: "You need an admin role in the default organization to invite people."},
}, "Something went wrong.")

type Router struct {
	repo *Repo
	pool *pgxpool.Pool
	cfg  *config.Config
}

func New(pool *pgxpool.Pool, cfg *config.Config) *Router {
	return &Router{repo: NewRepo(pool), pool: pool, cfg: cfg}
}

// RegisterPublicRoutes mounts the anonymous request form endpoint. Mounted
// outside the authenticated group; the /api/public/ prefix gives it the
// per-IP public rate limit, captcha guards it like /register, and the small
// auth body cap applies because the caller is anonymous.
func (rt *Router) RegisterPublicRoutes(r chi.Router) {
	r.With(kitmw.MaxBody(rt.cfg.AuthMaxBodyBytes), captcha.Require(rt.cfg.Captcha())).Post("/api/public/access-requests", rt.submit)
	r.Get("/api/public/signup-mode", rt.getSignupMode)
}

// RegisterPlatformRoutes mounts the platform admin's (super_admin) review
// queue. Caller must already be inside an authenticated group.
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/access-requests", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(rt.pool))
		r.Get("/", rt.list)
		// Approving invites into the default org, which only the owner administers.
		r.With(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin)).Post("/{id}/approve", rt.approve)
		r.Post("/{id}/decline", rt.decline)
		r.Get("/notifications", rt.getNotify)
		r.Put("/notifications", rt.putNotify)
	})
	r.Route("/api/admin/signup-mode", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/", rt.getSignupMode)
		r.Put("/", rt.putSignupMode)
	})
}

type submitRequest struct {
	Email  string `json:"email"`
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// submit always answers the same way, whether or not the email already has an
// account or a request, so the form cannot be used to probe for accounts.
func (rt *Router) submit(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	req.Reason = strings.TrimSpace(req.Reason)

	fields := map[string]string{}
	if n := utf8.RuneCountInString(req.Name); n < 2 || n > 80 {
		fields["name"] = "Name must be between 2 and 80 characters."
	}
	if !auth.IsValidEmail(req.Email) {
		fields["email"] = "Invalid email address."
	}
	if utf8.RuneCountInString(req.Reason) > maxReasonLen {
		fields["reason"] = "Keep it under 1000 characters."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	if err := rt.repo.Submit(r.Context(), rt.cfg.FrontendURL, req.Email, req.Name, req.Reason); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, map[string]string{
		"message": "Thanks. If your request is approved, you will get an invite by email.",
	})
}

type signupModeBody struct {
	Mode string `json:"mode"`
}

// getSignupMode is served both anonymously (/register picks its form from it)
// and to the platform switch.
func (rt *Router) getSignupMode(w http.ResponseWriter, r *http.Request) {
	mode, err := platformsettings.SignupMode(r.Context(), rt.pool, rt.cfg.SignupMode)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, signupModeBody{Mode: mode})
}

func (rt *Router) putSignupMode(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req signupModeBody
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Mode != config.SignupModeOpen && req.Mode != config.SignupModeClosed {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"mode": "Mode must be open or closed."})
		return
	}
	if err := platformsettings.SetSignupMode(r.Context(), rt.pool, req.Mode, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, signupModeBody{Mode: req.Mode})
}

type notifyBody struct {
	Enabled bool `json:"enabled"`
}

func (rt *Router) getNotify(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	enabled, err := rt.repo.NotifyEnabled(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, notifyBody{Enabled: enabled})
}

func (rt *Router) putNotify(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req notifyBody
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := rt.repo.SetNotify(r.Context(), claims.UserID, req.Enabled); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, req)
}

func (rt *Router) list(w http.ResponseWriter, r *http.Request) {
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := rt.repo.ListPending(r.Context(), p)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// review resolves the reviewer and the request id shared by approve and decline.
func review(w http.ResponseWriter, r *http.Request) (reviewerID, requestID string, ok bool) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return "", "", false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, ErrNotFound)
		return "", "", false
	}
	return claims.UserID, id.String(), true
}

func (rt *Router) approve(w http.ResponseWriter, r *http.Request) {
	reviewerID, requestID, ok := review(w, r)
	if !ok {
		return
	}
	if err := rt.repo.Approve(r.Context(), rt.cfg.DefaultOrgID, requestID, reviewerID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (rt *Router) decline(w http.ResponseWriter, r *http.Request) {
	reviewerID, requestID, ok := review(w, r)
	if !ok {
		return
	}
	if err := rt.repo.Decline(r.Context(), requestID, reviewerID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
