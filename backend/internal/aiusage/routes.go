package aiusage

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
)

const (
	maxDays     = 366
	defaultDays = 30
)

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound: {Status: http.StatusNotFound, Message: "Not found."},
}, "Something went wrong.")

// Router mounts the platform AI usage endpoints.
type Router struct {
	pool *pgxpool.Pool
	svc  *Service
}

func NewRouter(pool *pgxpool.Pool, svc *Service) *Router { return &Router{pool: pool, svc: svc} }

// RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
// authenticated group (RequireAuth + RequireCSRF). Platform staff read; only the
// platform owner changes budgets, since a budget switches AI off for an org.
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/ai-usage", func(r chi.Router) {
		r.With(apimiddleware.RequirePlatformStaff(rt.pool)).Get("/", rt.overview)
		r.With(apimiddleware.RequirePlatformStaff(rt.pool)).Get("/orgs", rt.orgs)
		r.With(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin)).
			Put("/orgs/{orgID}/budget", rt.setBudget)
	})
}

func parseDays(r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("days")
	if raw == "" {
		return defaultDays, true
	}
	n, err := strconv.Atoi(raw)
	return n, err == nil && n >= 1 && n <= maxDays
}

func (rt *Router) overview(w http.ResponseWriter, r *http.Request) {
	days, ok := parseDays(r)
	if !ok {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"days": "Days must be between 1 and 366."})
		return
	}
	rep, err := rt.svc.Overview(r.Context(), days)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rep)
}

func (rt *Router) orgs(w http.ResponseWriter, r *http.Request) {
	days, ok := parseDays(r)
	if !ok {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"days": "Days must be between 1 and 366."})
		return
	}
	items, err := rt.svc.ByOrg(r.Context(), days)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (rt *Router) setBudget(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	var req struct {
		// MonthlyBudgetUSD null removes the budget.
		MonthlyBudgetUSD *float64 `json:"monthly_budget_usd"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	var micros *int64
	if v := req.MonthlyBudgetUSD; v != nil {
		if math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0.01 || *v > maxBudgetMicro/microsPerUSD {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity,
				map[string]string{"monthly_budget_usd": "Enter an amount between $0.01 and $1,000,000, or clear it for no limit."})
			return
		}
		m := int64(math.Round(*v * microsPerUSD))
		micros = &m
	}
	err := rt.svc.SetBudget(r.Context(), claims.UserID, chi.URLParam(r, "orgID"), micros)
	if errors.Is(err, ErrInvalidBudget) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"monthly_budget_usd": "Invalid budget."})
		return
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
