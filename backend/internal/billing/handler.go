package billing

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/middleware"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	permManageOrg     = "admin.manage_org"
	permManageRefunds = "payments.manage_refunds"

	redeemPerHour = 10
	clicksPerHour = 60
)

type Handler struct {
	svc     *Service
	perms   *authz.Service
	limiter *ratelimit.Limiter
	enroll  Enroller
}

func NewHandler(svc *Service, perms *authz.Service, limiter *ratelimit.Limiter, enroll Enroller) *Handler {
	return &Handler{svc: svc, perms: perms, limiter: limiter, enroll: enroll}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Post("/api/public/referrals/{code}/click", h.click)
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/me/billing-profile", h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
		p, err := h.svc.Profile(ctx, c.UserID)
		return map[string]any{"profile": p}, err
	}))
	r.Put("/api/me/billing-profile", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in Profile) (any, error) {
		return h.svc.SaveProfile(ctx, c.UserID, in)
	}))
	r.Get("/api/me/tax-quote", h.read(func(ctx context.Context, c *auth.Claims, r *http.Request) (any, error) {
		cents, err := strconv.Atoi(r.URL.Query().Get("amount_cents"))
		if err != nil || cents < 0 {
			return nil, FieldError{"amount_cents": "Use a positive amount."}
		}
		return h.svc.Quote(ctx, c.UserID, cents)
	}))
	r.Get("/api/me/invoices", h.listInvoices)
	r.Get("/api/invoices/{id}", h.read(func(ctx context.Context, c *auth.Claims, r *http.Request) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		orgWide, err := h.perms.HasPermission(ctx, c.UserID, c.OrgID, permManageRefunds)
		if err != nil {
			return nil, err
		}
		return h.svc.Invoice(ctx, c.OrgID, c.UserID, id, orgWide)
	}))
	r.Get("/api/me/gifts", h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
		return h.svc.MyGifts(ctx, c.OrgID, c.UserID)
	}))
	r.Post("/api/gifts/redeem", h.redeem)

	r.Get("/api/me/earnings", h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
		balances, err := h.svc.Balances(ctx, c.OrgID, c.UserID)
		if err != nil {
			return nil, err
		}
		affiliate, err := h.svc.Affiliate(ctx, c.OrgID, c.UserID)
		if err != nil {
			return nil, err
		}
		method, err := h.svc.HasPayoutMethod(ctx, c.OrgID, c.UserID)
		if err != nil {
			return nil, err
		}
		cfg, err := h.svc.Settings(ctx, c.OrgID)
		return map[string]any{"balances": balances, "affiliate": affiliate, "has_payout_method": method, "min_payout_cents": cfg.MinPayoutCents, "share_enabled": cfg.ShareEnabled}, err
	}))
	r.Get("/api/me/earnings/entries", h.listEntries)
	r.Get("/api/me/payouts", h.listPayouts(func(c *auth.Claims) string { return c.UserID }))
	r.Post("/api/me/payouts", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in struct {
		Source string `json:"source"`
	}) (any, error) {
		return ok, h.svc.RequestPayout(ctx, c.OrgID, c.UserID, in.Source)
	}))
	r.Put("/api/me/payout-method", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in struct {
		Details string `json:"details"`
	}) (any, error) {
		return ok, h.svc.SetPayoutMethod(ctx, c.OrgID, c.UserID, in.Details)
	}))
	r.Post("/api/me/referral", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, _ struct{}) (any, error) {
		return h.svc.JoinReferrals(ctx, c.OrgID, c.UserID)
	}))
	r.Post("/api/me/referral/claim", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in struct {
		Code string `json:"code"`
	}) (any, error) {
		return ok, h.svc.ClaimReferral(ctx, c.OrgID, c.UserID, in.Code)
	}))

	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(h.perms, permManageOrg))
		r.Get("/api/org/revenue-settings", h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
			return h.svc.Settings(ctx, c.OrgID)
		}))
		r.Put("/api/org/revenue-settings", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in Settings) (any, error) {
			return h.svc.SaveSettings(ctx, c.OrgID, c.UserID, in)
		}))
		r.Get("/api/org/payouts", h.listPayouts(func(*auth.Claims) string { return "" }))
		r.Post("/api/org/payouts/{id}/settle", write(h, func(ctx context.Context, c *auth.Claims, r *http.Request, in struct {
			Paid bool   `json:"paid"`
			Note string `json:"note"`
		}) (any, error) {
			id, err := pathID(r)
			if err != nil {
				return nil, err
			}
			return ok, h.svc.SettlePayout(ctx, c.OrgID, c.UserID, id, in.Paid, in.Note)
		}))
		r.Get("/api/courses/{id}/revenue-shares", h.read(func(ctx context.Context, c *auth.Claims, r *http.Request) (any, error) {
			id, err := pathID(r)
			if err != nil {
				return nil, err
			}
			return h.svc.CourseShares(ctx, c.OrgID, id)
		}))
		r.Put("/api/courses/{id}/revenue-shares", write(h, func(ctx context.Context, c *auth.Claims, r *http.Request, in struct {
			Shares []Share `json:"shares"`
		}) (any, error) {
			id, err := pathID(r)
			if err != nil {
				return nil, err
			}
			return ok, h.svc.SetCourseShares(ctx, c.OrgID, c.UserID, id, in.Shares)
		}))
	})
}

func (h *Handler) RegisterPlatformRoutes(r chi.Router, superAdmin func(http.Handler) http.Handler) {
	r.Route("/api/admin/platform/tax-rates", func(r chi.Router) {
		r.Use(superAdmin)
		r.Get("/", h.listTaxRates)
		r.Post("/", write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in TaxRateInput) (any, error) {
			return h.svc.AddTaxRate(ctx, c.OrgID, c.UserID, in)
		}))
		r.Put("/{id}/active", write(h, func(ctx context.Context, c *auth.Claims, r *http.Request, in struct {
			Active bool `json:"active"`
		}) (any, error) {
			id, err := pathID(r)
			if err != nil {
				return nil, err
			}
			return ok, h.svc.SetTaxRateActive(ctx, c.OrgID, c.UserID, id, in.Active)
		}))
	})
}

var ok = map[string]bool{"ok": true}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:       {Status: http.StatusNotFound, Message: "Not found."},
	ErrAddressNeeded:  {Status: http.StatusUnprocessableEntity, Message: "Add your billing address first."},
	ErrBelowMinimum:   {Status: http.StatusConflict, Message: "Your balance is below the minimum payout."},
	ErrNoMethod:       {Status: http.StatusConflict, Message: "Say where to send the money first."},
	ErrSettled:        {Status: http.StatusConflict, Message: "This payout is already settled."},
	ErrReferralsOff:   {Status: http.StatusConflict, Message: "Referrals are turned off."},
	ErrGiftInvalid:    {Status: http.StatusConflict, Message: "This gift code is not valid or was already used."},
	ErrAlreadyOwned:   {Status: http.StatusConflict, Message: "You already have this course, so the gift was not used. You can pass the code on."},
	ErrSharesTooLarge: {Status: http.StatusUnprocessableEntity, Message: "The shares add up to more than 100%."},
}, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	var f FieldError
	if !errors.As(err, &f) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, f)
	return true
})

func pathID(r *http.Request) (string, error) {
	id := chi.URLParam(r, "id")
	if uuid.Validate(id) != nil {
		return "", ErrNotFound
	}
	return id, nil
}

func (h *Handler) read(fn func(context.Context, *auth.Claims, *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, signedIn := auth.RequireClaims(w, r)
		if !signedIn {
			return
		}
		out, err := fn(r.Context(), claims, r)
		if err != nil {
			writeErr(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func write[T any](h *Handler, fn func(context.Context, *auth.Claims, *http.Request, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in T
		if !httputil.DecodeJSON(w, r, &in) {
			return
		}
		h.read(func(ctx context.Context, c *auth.Claims, r *http.Request) (any, error) { return fn(ctx, c, r, in) })(w, r)
	}
}

func (h *Handler) listInvoices(w http.ResponseWriter, r *http.Request) {
	p, valid := httputil.PageParams(w, r)
	if !valid {
		return
	}
	h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
		return h.svc.MyInvoices(ctx, c.UserID, p)
	})(w, r)
}

func (h *Handler) listEntries(w http.ResponseWriter, r *http.Request) {
	p, valid := httputil.PageParams(w, r)
	if !valid {
		return
	}
	h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
		return h.svc.Entries(ctx, c.OrgID, c.UserID, p)
	})(w, r)
}

func (h *Handler) listTaxRates(w http.ResponseWriter, r *http.Request) {
	p, valid := httputil.PageParams(w, r)
	if !valid {
		return
	}
	h.read(func(ctx context.Context, _ *auth.Claims, _ *http.Request) (any, error) { return h.svc.TaxRates(ctx, p) })(w, r)
}

func (h *Handler) listPayouts(user func(*auth.Claims) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, valid := httputil.PageParams(w, r)
		if !valid {
			return
		}
		h.read(func(ctx context.Context, c *auth.Claims, _ *http.Request) (any, error) {
			return h.svc.Payouts(ctx, c.OrgID, user(c), p)
		})(w, r)
	}
}

func (h *Handler) allow(w http.ResponseWriter, r *http.Request, key string, limit int) bool {
	allowed, wait := h.limiter.Allow(r.Context(), key, limit, time.Hour)
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
	}
	return allowed
}

func (h *Handler) redeem(w http.ResponseWriter, r *http.Request) {
	claims, signedIn := auth.RequireClaims(w, r)
	if !signedIn || !h.allow(w, r, "rl:gift:"+claims.UserID, redeemPerHour) {
		return
	}
	write(h, func(ctx context.Context, c *auth.Claims, _ *http.Request, in struct {
		Code string `json:"code"`
	}) (any, error) {
		slug, err := h.svc.RedeemGift(ctx, c.OrgID, c.UserID, in.Code, h.enroll)
		return map[string]string{"course_slug": slug}, err
	})(w, r)
}

func (h *Handler) click(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ClientIP(r)
	if !h.allow(w, r, "rl:referral-click:"+ip, clicksPerHour) {
		return
	}
	days, err := h.svc.Click(r.Context(), chi.URLParam(r, "code"), ip+"|"+r.UserAgent())
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]int{"cookie_days": days})
}
