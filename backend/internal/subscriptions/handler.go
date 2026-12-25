package subscriptions

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	permManageOrg = "admin.manage_org"

	writesPerHour = 20
)

var ErrNotFound = errors.New("subscriptions: not found")

type Actor struct {
	UserID string
	OrgID  string
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func audit(ctx context.Context, q execer, actor Actor, action, id string, detail any) error {
	if _, err := q.Exec(ctx, `INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state) VALUES ($1, $2, $3, 'subscription', $4, $5)`,
		actor.OrgID, actor.UserID, action, id, detail); err != nil {
		return fmt.Errorf("subscriptions: audit: %w", err)
	}
	return nil
}

type Handler struct {
	svc     *Service
	perms   *authz.Service
	limiter *ratelimit.Limiter
}

func NewHandler(svc *Service, perms *authz.Service, limiter *ratelimit.Limiter) *Handler {
	return &Handler{svc: svc, perms: perms, limiter: limiter}
}

var writeErr = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:                   {Status: http.StatusNotFound, Message: "Not found."},
	ErrNoSubscription:             {Status: http.StatusNotFound, Message: "There is no active subscription."},
	ErrNotOnSale:                  {Status: http.StatusUnprocessableEntity, Message: "This plan is not on sale in your country and currency."},
	ErrWrongAccount:               {Status: http.StatusConflict, Message: "Your organization sets your plan. Switch to your personal account to buy one."},
	ErrAlreadySubscribed:          {Status: http.StatusConflict, Message: "There is already a subscription. Change its plan instead."},
	ErrAlreadyOnPlan:              {Status: http.StatusConflict, Message: "You already have this plan or a higher one."},
	ErrCannotChange:               {Status: http.StatusConflict, Message: "This change is not possible right now."},
	payments.ErrPaymentDeclined:   {Status: http.StatusPaymentRequired, Message: "The payment was declined, so the plan did not change. Check your payment details."},
	payments.ErrUnsupportedAction: {Status: http.StatusConflict, Message: "Your payment gateway does not support this."},
	payments.ErrUnknownProvider:   {Status: http.StatusServiceUnavailable, Message: "Payments are not available right now. Please try again later."},
	payments.ErrInvalidRouting:    {Status: http.StatusUnprocessableEntity},
	ErrGateway:                    {Status: http.StatusBadGateway, Message: "The payment gateway did not respond. Please try again in a few minutes."},
}, "Something went wrong.", func(w http.ResponseWriter, err error) bool {
	var f FieldError
	if !errors.As(err, &f) {
		return false
	}
	httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, f)
	return true
})

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/api/public/subscription-offers", func(w http.ResponseWriter, r *http.Request) {
		audience := r.URL.Query().Get("audience")
		if audience != pricing.AudienceIndividual && audience != pricing.AudienceOrg {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"audience": "Choose individual or org."})
			return
		}
		offers, err := h.svc.Offers(r.Context(), audience)
		if err != nil {
			writeErr(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"offers": offers})
	})
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/me/subscription", func(r chi.Router) {
		h.accountRoutes(r, func(c *auth.Claims) (Account, bool) {
			return Account{Kind: accountUser, ID: c.UserID}, c.OrgID == h.svc.defaultOrgID
		})
	})
	r.Route("/api/org/subscription", func(r chi.Router) {
		r.Use(authz.RequirePermission(h.perms, permManageOrg))
		h.accountRoutes(r, func(c *auth.Claims) (Account, bool) {
			return Account{Kind: accountOrg, ID: c.OrgID}, c.OrgID != h.svc.defaultOrgID
		})
	})
}

type accountOf func(c *auth.Claims) (a Account, sellable bool)

var ok = map[string]bool{"ok": true}

func (h *Handler) accountRoutes(r chi.Router, account accountOf) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		claims, signedIn := auth.RequireClaims(w, r)
		if !signedIn {
			return
		}
		a, sellable := account(claims)
		respond(w)(h.svc.Overview(r.Context(), a, claims.UserID, sellable))
	})
	r.Post("/checkout", accountWrite(h, account, func(ctx context.Context, a Account, sellable bool, actor Actor, in Choice) (any, error) {
		if !sellable {
			return nil, ErrWrongAccount
		}
		return h.svc.Checkout(ctx, a, actor, in)
	}))
	r.Post("/change", accountWrite(h, account, func(ctx context.Context, a Account, _ bool, actor Actor, in Choice) (any, error) {
		return ok, h.svc.Change(ctx, a, actor, in)
	}))
	r.Post("/undo-change", accountWrite(h, account, func(ctx context.Context, a Account, _ bool, actor Actor, _ struct{}) (any, error) {
		return ok, h.svc.UndoChange(ctx, a, actor)
	}))
	r.Post("/cancel", accountWrite(h, account, func(ctx context.Context, a Account, _ bool, actor Actor, in struct {
		Now bool `json:"now"`
	}) (any, error) {
		return ok, h.svc.Cancel(ctx, a, actor, in.Now)
	}))
	r.Post("/resume", accountWrite(h, account, func(ctx context.Context, a Account, _ bool, actor Actor, _ struct{}) (any, error) {
		return ok, h.svc.Resume(ctx, a, actor)
	}))
	r.Post("/portal", accountWrite(h, account, func(ctx context.Context, a Account, _ bool, _ Actor, _ struct{}) (any, error) {
		link, err := h.svc.Portal(ctx, a)
		return map[string]string{"url": link}, err
	}))
}

func respond(w http.ResponseWriter) func(any, error) {
	return func(out any, err error) {
		if err != nil {
			writeErr(w, err)
			return
		}
		httputil.WriteJSON(w, http.StatusOK, out)
	}
}

func accountWrite[T any](h *Handler, account accountOf, fn func(context.Context, Account, bool, Actor, T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, signedIn := auth.RequireClaims(w, r)
		if !signedIn {
			return
		}
		var in T
		if !httputil.DecodeJSONAllowEmpty(w, r, &in) {
			return
		}
		if allowed, _ := h.limiter.Allow(r.Context(), "subscriptions:"+claims.UserID, writesPerHour, time.Hour); !allowed {
			httputil.WriteError(w, http.StatusTooManyRequests, "Too many changes. Please try again later.")
			return
		}
		a, sellable := account(claims)
		respond(w)(fn(r.Context(), a, sellable, Actor{UserID: claims.UserID, OrgID: claims.OrgID}, in))
	}
}

func adminWrite[T any](fn func(r *http.Request, actorID string, in T) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, signedIn := auth.RequireClaims(w, r)
		if !signedIn {
			return
		}
		var in T
		if !httputil.DecodeJSONAllowEmpty(w, r, &in) {
			return
		}
		respond(w)(fn(r, claims.UserID, in))
	}
}

func (h *Handler) RegisterPlatformRoutes(r chi.Router, superAdmin func(http.Handler) http.Handler) {
	r.Route("/api/admin/platform/subscriptions", func(r chi.Router) {
		r.Use(superAdmin)
		r.Get("/", func(w http.ResponseWriter, r *http.Request) { respond(w)(h.svc.AdminOverview(r.Context())) })
		r.Get("/report", func(w http.ResponseWriter, r *http.Request) { respond(w)(h.svc.Report(r.Context(), time.Now())) })
		r.Put("/settings", adminWrite(func(r *http.Request, actorID string, in Settings) (any, error) {
			return h.svc.SaveSettings(r.Context(), actorID, in)
		}))
		r.Put("/routing", adminWrite(func(r *http.Request, actorID string, in payments.Routing) (any, error) {
			return payments.SaveRouting(r.Context(), h.svc.pool, in, actorID)
		}))
		r.Post("/prices", adminWrite(func(r *http.Request, actorID string, in PriceInput) (any, error) {
			return h.svc.AddPrice(r.Context(), actorID, in)
		}))
		r.Delete("/prices/{id}", adminWrite(func(r *http.Request, actorID string, _ struct{}) (any, error) {
			id := chi.URLParam(r, "id")
			if uuid.Validate(id) != nil {
				return nil, ErrNotFound
			}
			return ok, h.svc.RemovePrice(r.Context(), actorID, id)
		}))
		r.Put("/plans/{tierID}/trial", adminWrite(func(r *http.Request, actorID string, in struct {
			TrialDays int `json:"trial_days"`
		}) (any, error) {
			return ok, h.svc.SetTrialDays(r.Context(), actorID, chi.URLParam(r, "tierID"), in.TrialDays)
		}))
	})
}
