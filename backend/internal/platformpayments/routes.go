package platformpayments

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/pagination"
)

const (
	reasonMax  = 500
	searchMax  = 200
	maxDays    = 366
	defaultDay = 30
)

var (
	validStatuses  = map[string]bool{"pending": true, "completed": true, "failed": true, "refunding": true, "refunded": true}
	validProviders = map[string]bool{"stub": true, "stripe": true, "razorpay": true}
)

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:      {Status: http.StatusNotFound, Message: "Not found."},
	ErrNotRefundable: {Status: http.StatusConflict, Message: "Only a completed purchase can be refunded."},
	ErrNotReplayable: {Status: http.StatusConflict, Message: "That event was already applied, so there is nothing to replay."},
}, "Something went wrong.")

// Router mounts the owner-only payments endpoints.
type Router struct {
	pool *pgxpool.Pool
	svc  *Service
}

func NewRouter(pool *pgxpool.Pool, svc *Service) *Router { return &Router{pool: pool, svc: svc} }

// RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF). Super-admin only: refunds
// move money and replays re-run webhook side effects.
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/payments", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/purchases", rt.listPurchases)
		r.Get("/purchases/{purchaseID}", rt.getPurchase)
		r.Post("/purchases/{purchaseID}/refund", rt.refund)
		r.Get("/events", rt.listEvents)
		r.Post("/events/{eventID}/replay", rt.replay)
		r.Get("/revenue", rt.revenue)
	})
}

func (rt *Router) listPurchases(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := pagination.ParseParams(q)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	f := PurchaseFilter{Search: q.Get("search"), Status: q.Get("status"), Provider: q.Get("provider")}
	switch {
	case len(f.Search) > searchMax:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"search": "Search is too long."})
		return
	case f.Status != "" && !validStatuses[f.Status]:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Unknown status."})
		return
	case f.Provider != "" && !validProviders[f.Provider]:
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"provider": "Unknown provider."})
		return
	}
	page, err := rt.svc.ListPurchases(r.Context(), p, f)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) getPurchase(w http.ResponseWriter, r *http.Request) {
	d, err := rt.svc.GetPurchase(r.Context(), chi.URLParam(r, "purchaseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

func (rt *Router) refund(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Reason) > reasonMax {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reason": "Keep the reason under 500 characters."})
		return
	}
	res, err := rt.svc.Refund(r.Context(), claims.UserID, chi.URLParam(r, "purchaseID"), req.Reason)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (rt *Router) listEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := pagination.ParseParams(q)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
		return
	}
	filter := q.Get("filter")
	if filter != "" && filter != EventsFailed && filter != EventsDuplicate && filter != EventsAll {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"filter": "Unknown filter."})
		return
	}
	page, err := rt.svc.ListEvents(r.Context(), p, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) replay(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	res, err := rt.svc.Replay(r.Context(), claims.UserID, chi.URLParam(r, "eventID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (rt *Router) revenue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	granularity := q.Get("by")
	if granularity == "" {
		granularity = ByDay
	}
	if granularity != ByDay && granularity != ByWeek {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"by": "Choose day or week."})
		return
	}
	days := defaultDay
	if raw := q.Get("days"); raw != "" {
		n, ok := parseDays(raw)
		if !ok {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"days": "Choose between 1 and 366 days."})
			return
		}
		days = n
	}
	points, err := rt.svc.Revenue(r.Context(), granularity, days)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"by": granularity, "days": days, "items": points})
}
