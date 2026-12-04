package orgs

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/contentrelease"
	kitmw "github.com/nayanjaiswal1/kit/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/secrets"
)

const permManageMembers = "admin.manage_members"

// Handler wires all org-related HTTP handlers.
type Handler struct {
	cfg          *config.Config
	pool         *pgxpool.Pool
	orgSvc       *OrgService
	onboSvc      *OrgOnboardingService
	invSvc       *InviteService
	memSvc       *MemberService
	domSvc       *DomainService
	jobsRegistry *jobs.Registry
	authz        *authz.Service
	policy       *orgpolicy.Store
}

func NewHandler(cfg *config.Config, pool *pgxpool.Pool, cache *session.Cache, vault *secrets.Vault, jobsRegistry *jobs.Registry, policy *orgpolicy.Store) *Handler {
	return &Handler{
		cfg:          cfg,
		pool:         pool,
		orgSvc:       NewOrgService(pool, cfg, vault),
		onboSvc:      NewOrgOnboardingService(pool),
		invSvc:       NewInviteService(pool, cfg),
		memSvc:       NewMemberService(pool, cache),
		domSvc:       NewDomainService(pool),
		jobsRegistry: jobsRegistry,
		policy:       policy,
	}
}

// RegisterRoutes mounts all org routes. Callers must have already applied
// RequireAuth and RequireCSRF on the parent router.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	h.memSvc.invalidatePerms = authzSvc.InvalidateUser
	h.authz = authzSvc
	// Idempotency-Key only on the resource-creating POSTs.
	idem := apimiddleware.Idempotency(h.pool)

	r.With(idem).Post("/api/orgs", h.handleCreate)
	r.Get("/api/orgs/me", h.handleMe)
	r.Post("/api/orgs/switch", h.handleSwitch)
	r.With(idem).Post("/api/orgs/join", h.handleJoin)

	r.With(apimiddleware.RequirePlatformStaff(h.pool)).
		Get("/api/admin/orgs", h.handleAdminListOrgs)

	r.Route("/api/admin/change-requests", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformStaff(h.pool))
		r.Get("/", h.handleAdminListChangeRequests)
		r.Post("/{id}/approve", h.handleDecideChangeRequest(true))
		r.Post("/{id}/reject", h.handleDecideChangeRequest(false))
	})

	r.Route("/api/orgs/{id}", func(r chi.Router) {
		r.Use(apimiddleware.RequireOrgMember(h.pool))
		// Every check runs against the {id} org (RequireOrgMember's OrgCtx),
		// which is the org these handlers act on, not the JWT org.
		manageOrg := authz.RequireOrgCtxPermission(authzSvc, "admin.manage_org")
		manageMembers := authz.RequireOrgCtxPermission(authzSvc, permManageMembers)
		// Domains, sign-in and the AI connector decide who can get into the org
		// and how, so they are owner-only (the org_owner system role), not
		// every tenant_admin.
		manageSecurity := authz.RequireOrgCtxPermission(authzSvc, "admin.manage_security")

		// Listing members is read-only: view_members (mentors, instructors) is enough; edits stay manage_members.
		r.With(authz.RequireAnyPermission(authzSvc, permManageMembers, "admin.view_members")).Get("/members", h.handleListMembers)

		r.Get("/", h.handleGet)
		r.With(manageOrg).Patch("/", h.handleUpdate)
		r.With(manageSecurity).Post("/activate", h.handleActivate)

		r.Get("/onboarding", h.handleGetOnboarding)
		r.With(manageOrg).Patch("/onboarding", h.handleSaveOnboarding)

		r.With(manageSecurity).Get("/auth-config", h.handleGetAuthConfig)
		r.With(manageSecurity).Patch("/auth-config", h.handleUpdateAuthConfig)
		r.With(manageSecurity).Get("/auth-policy", h.handleGetAuthPolicy)
		r.With(manageSecurity).Put("/auth-policy", h.handlePutAuthPolicy)

		r.With(manageSecurity).Get("/ai-connector-config", h.handleGetAIConnectorConfig)
		r.With(manageSecurity).Patch("/ai-connector-config", h.handleUpdateAIConnectorConfig)

		r.With(manageOrg).Get("/content-approval", h.handleGetContentApproval)
		r.With(manageSecurity).Put("/content-approval", h.handlePutContentApproval)

		r.With(manageSecurity).Get("/change-requests", h.handleOrgListChangeRequests)
		r.With(manageSecurity).Delete("/change-requests/{rid}", h.handleOrgCancelChangeRequest)

		r.With(manageSecurity).Get("/domains", h.handleListDomains)
		r.With(manageSecurity, idem).Post("/domains", h.handleAddDomain)
		r.With(manageSecurity).Post("/domains/verify", h.handleVerifyDomain)
		r.With(manageSecurity).Post("/domains/{domainID}/auto-join", h.handleSetAutoJoin)
		r.With(manageSecurity).Delete("/domains/{domainID}", h.handleRemoveDomain)

		r.Group(func(r chi.Router) {
			r.Use(manageMembers)
			r.With(idem).Post("/invites/batch", h.handleBatchCreateInvites)
			r.Delete("/invites/batch", h.handleBatchRevokeInvites)
			r.Post("/invites/batch/resend", h.handleBatchResendInvites)
			r.With(idem).Post("/invites", h.handleCreateInvite)
			r.Get("/invites", h.handleListInvites)
			r.Post("/invites/{inviteID}/resend", h.handleResendInvite)
			r.Delete("/invites/{inviteID}", h.handleRevokeInvite)

			r.Patch("/members/{memberID}", h.handleUpdateMember)
			r.Delete("/members/{memberID}", h.handleRemoveMember)
		})

	})
}

// ─── org CRUD ─────────────────────────────────────────────────────────────────

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	var req CreateOrgRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	org, err := h.orgSvc.Create(r.Context(), claims.UserID, req)
	if err != nil {
		h.mapOrgError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, org)
}

func (h *Handler) handleMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	orgs, err := h.orgSvc.GetMyOrgs(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch organizations.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, orgs)
}

const (
	adminOrgsDefaultLimit = 50
	adminOrgsMaxLimit     = 100
)

// handleAdminListOrgs is the platform admin's cross-tenant org picker —
// ?search= filters by name/slug substring; ?limit=&cursor= paginate.
func (h *Handler) handleAdminListOrgs(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	limit := httputil.QueryLimit(r, adminOrgsDefaultLimit, adminOrgsMaxLimit)
	var afterID string
	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Invalid cursor.")
			return
		}
		afterID = string(raw)
	}

	orgs, err := h.orgSvc.ListAllOrgs(r.Context(), search, afterID, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list organizations.")
		return
	}
	nextCursor := ""
	if len(orgs) > limit {
		orgs = orgs[:limit]
		nextCursor = base64.RawURLEncoding.EncodeToString([]byte(orgs[limit-1].ID))
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": orgs, "next_cursor": nextCursor})
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	org, err := h.orgSvc.GetByID(r.Context(), orgCtx.OrgID, claims.UserID)
	if err != nil {
		h.mapOrgError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, org)
}

func (h *Handler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	var req UpdateOrgRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	org, err := h.orgSvc.Update(r.Context(), orgCtx.OrgID, claims.UserID, req)
	if err != nil {
		h.mapOrgError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, org)
}

func (h *Handler) handleActivate(w http.ResponseWriter, r *http.Request) {
	h.gate(w, r, gatedChange{
		kind:     kindOrgActivate,
		payload:  struct{}{},
		okStatus: http.StatusOK,
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return h.orgSvc.Activate(ctx, db, orgID, actorID)
		},
	})
}

func (h *Handler) handleSwitch(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	var req struct {
		OrgID string `json:"org_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.OrgID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "org_id is required.")
		return
	}

	summary, err := h.orgSvc.SwitchOrg(r.Context(), claims.UserID, req.OrgID)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			httputil.WriteError(w, http.StatusForbidden, "Not a member of that organization.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to switch organization.")
		return
	}

	// The target org's IP allowlist and MFA requirement apply before anyone
	// moves into it; otherwise the first request there would be refused.
	if claims.ViewAs == nil && h.policy != nil {
		code, err := h.policy.CheckAccess(r.Context(), summary.ID, claims.UserID, kitmw.ClientIP(r), time.Now())
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to switch organization.")
			return
		}
		if code != "" {
			httputil.WriteErrorCode(w, http.StatusForbidden, code, orgpolicy.Message(code))
			return
		}
	}

	if err := h.orgSvc.SaveActiveOrg(r.Context(), claims.UserID, summary.ID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to switch organization.")
		return
	}

	newToken, err := auth.CreateAccessToken(h.cfg, auth.Claims{
		UserID:         claims.UserID,
		OrgID:          summary.ID,
		OrgRole:        summary.Role,
		AuthMethod:     "switch",
		SessionVersion: claims.SessionVersion,
		SessionID:      claims.SessionID,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to issue access token.")
		return
	}

	auth.SetAccessCookie(w, h.cfg, newToken)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"org_id": summary.ID,
		"role":   summary.Role,
	})
}

func (h *Handler) handleJoin(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	var req JoinOrgRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" {
		httputil.WriteError(w, http.StatusBadRequest, "token is required.")
		return
	}

	inv, err := h.invSvc.Join(r.Context(), req, claims.UserID)
	if err != nil {
		switch err.Error() {
		case "invalid_token":
			httputil.WriteError(w, http.StatusBadRequest, "Invalid or malformed invite token.")
		case "invite_expired":
			httputil.WriteError(w, http.StatusGone, "This invite has expired.")
		case "invite_revoked":
			httputil.WriteError(w, http.StatusGone, "This invite has been revoked.")
		case "invite_already_accepted":
			httputil.WriteError(w, http.StatusConflict, "This invite has already been accepted.")
		case "invite_email_mismatch":
			httputil.WriteError(w, http.StatusForbidden, "This invite was sent to a different email address. Sign in with that email to accept it.")
		case "membership_suspended":
			httputil.WriteError(w, http.StatusForbidden, "Your membership in this organization is suspended.")
		case "invite_inviter_unauthorized":
			httputil.WriteError(w, http.StatusGone, "This invite is no longer valid. Ask for a new one.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to join organization.")
		}
		return
	}
	// Join may re-activate a membership and change its label, so a cached
	// permission set for (user, org) would be stale.
	h.memSvc.invalidatePermissions(r.Context(), claims.UserID, inv.OrgID)
	httputil.WriteJSON(w, http.StatusOK, inv)
}

// ─── onboarding ───────────────────────────────────────────────────────────────

func (h *Handler) handleGetOnboarding(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	state, err := h.onboSvc.GetState(r.Context(), orgCtx.OrgID)
	if err != nil {
		h.mapOrgError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, state)
}

func (h *Handler) handleSaveOnboarding(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}
	_ = claims

	stepStr := r.URL.Query().Get("step")
	step, err := strconv.Atoi(stepStr)
	if err != nil || step < 1 || step > 4 {
		httputil.WriteError(w, http.StatusBadRequest, "step query param must be 1–4.")
		return
	}

	var req SaveOnboardingRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	state, err := h.onboSvc.SaveStep(r.Context(), orgCtx.OrgID, step, req)
	if err != nil {
		switch err.Error() {
		case "invalid_slug", "reserved_slug", "invalid_name", "invalid_org_type":
			httputil.WriteError(w, http.StatusUnprocessableEntity, err.Error())
		case ErrSSOProviderUnavailable.Error():
			httputil.WriteErrorCode(w, http.StatusUnprocessableEntity, "sso_provider_unavailable", ssoUnavailableMsg)
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to save onboarding step.")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, state)
}

// ─── auth config ─────────────────────────────────────────────────────────────

func (h *Handler) handleGetAuthConfig(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	cfg, err := loadAuthConfig(r.Context(), h.pool, orgCtx.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load auth configuration.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cfg)
}

func (h *Handler) handleUpdateAuthConfig(w http.ResponseWriter, r *http.Request) {
	var p authConfigPayload
	if !httputil.DecodeJSON(w, r, &p) {
		return
	}
	if err := validateSSOProvider(p.SSOProvider); err != nil {
		httputil.WriteErrorCode(w, http.StatusUnprocessableEntity, "sso_provider_unavailable", ssoUnavailableMsg)
		return
	}
	h.gate(w, r, gatedChange{
		kind:     kindAuthConfig,
		payload:  p,
		okStatus: http.StatusOK,
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return applyAuthConfig(ctx, db, orgID, actorID, p)
		},
	})
}

// ─── AI connector config ───────────────────────────────────────────────────

// handleGetAIConnectorConfig reads the org's AI Connector (MCP) on/off
// switch. Unlike auth config, no row is seeded at org creation, so a missing
// row means "never toggled" — defaults to enabled, matching
// features.Repo.OrgAIConnectorEnabled's same default.
func (h *Handler) handleGetAIConnectorConfig(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	repo := NewRepo(h.pool, nil)
	settings, err := repo.GetAIConnectorSettings(r.Context(), orgCtx.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load AI connector configuration.")
		return
	}

	enabled := true
	if settings.Enabled != nil {
		enabled = *settings.Enabled
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"enabled": enabled})
}

func (h *Handler) handleUpdateAIConnectorConfig(w http.ResponseWriter, r *http.Request) {
	var p aiConnectorPayload
	if !httputil.DecodeJSON(w, r, &p) {
		return
	}
	h.gate(w, r, gatedChange{
		kind:     kindAIConnector,
		payload:  p,
		okStatus: http.StatusOK,
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return applyAIConnector(ctx, db, orgID, actorID, p)
		},
	})
}

// ─── domains ──────────────────────────────────────────────────────────────────

func (h *Handler) handleListDomains(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}

	domains, err := h.domSvc.List(r.Context(), orgCtx.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list domains.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, domains)
}

func (h *Handler) handleAddDomain(w http.ResponseWriter, r *http.Request) {
	var req AddDomainRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	h.gate(w, r, gatedChange{
		kind:     kindDomainAdd,
		payload:  domainAddPayload{AddDomainRequest: req, Target: strings.ToLower(strings.TrimSpace(req.Domain))},
		okStatus: http.StatusCreated,
		validate: func() error { return validateAddDomain(req) },
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return h.domSvc.Add(ctx, db, orgID, actorID, req)
		},
	})
}

func (h *Handler) handleVerifyDomain(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}

	var req VerifyDomainRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.DomainID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "domain_id is required.")
		return
	}

	domain, err := h.domSvc.Verify(r.Context(), orgCtx.OrgID, req.DomainID)
	if err != nil {
		switch err.Error() {
		case "dns_record_not_found":
			httputil.WriteError(w, http.StatusUnprocessableEntity, "The DNS TXT record was not found yet. It can take a few minutes to propagate.")
		case "domain_already_verified":
			httputil.WriteError(w, http.StatusConflict, "This domain is already verified by another organization.")
		default:
			h.mapOrgError(w, err)
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, domain)
}

func (h *Handler) handleSetAutoJoin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	p := domainAutoJoinPayload{Target: chi.URLParam(r, "domainID"), Enabled: req.Enabled}
	h.gate(w, r, gatedChange{
		kind:     kindDomainAutoJoin,
		payload:  p,
		okStatus: http.StatusOK,
		validate: func() error { return validateDomainTarget(p.Target) },
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return h.domSvc.SetAutoJoin(ctx, db, orgID, p.Target, p.Enabled)
		},
	})
}

func (h *Handler) handleRemoveDomain(w http.ResponseWriter, r *http.Request) {
	p := domainRemovePayload{Target: chi.URLParam(r, "domainID")}
	h.gate(w, r, gatedChange{
		kind:     kindDomainRemove,
		payload:  p,
		okStatus: http.StatusNoContent,
		validate: func() error { return validateDomainTarget(p.Target) },
		apply: func(ctx context.Context, db dbx, orgID, actorID string) (any, error) {
			return nil, h.domSvc.Remove(ctx, db, orgID, p.Target)
		},
	})
}

// ─── invites ──────────────────────────────────────────────────────────────────

func (h *Handler) handleCreateInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	var req CreateInviteRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	inv, token, err := h.invSvc.Create(r.Context(), orgCtx.OrgID, claims.UserID, orgCtx.CallerRole, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "You cannot invite someone with an equal or higher role.")
		case errors.Is(err, ErrAlreadyMember):
			httputil.WriteError(w, http.StatusConflict, "already_member")
		case errors.Is(err, ErrInvitePending):
			httputil.WriteError(w, http.StatusConflict, "invite_pending")
		case err.Error() == "invalid_email":
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Invalid email address.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to create invite.")
		}
		return
	}

	if err := h.invSvc.SendEmail(r.Context(), inv, token); err != nil {
		slog.Error("orgs: create invite: queue email", "invite_id", inv.ID, "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Invite created but the email could not be queued. Resend it from the invites list.")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]any{
		"invite": inv,
		"token":  token,
	})
}

func (h *Handler) handleListInvites(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	status := r.URL.Query().Get("status")
	cursor := r.URL.Query().Get("cursor")
	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)

	page, err := h.invSvc.List(r.Context(), orgCtx.OrgID, status, cursor, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list invites.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) handleResendInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	inviteID := chi.URLParam(r, "inviteID")
	inv, token, err := h.invSvc.Resend(r.Context(), orgCtx.OrgID, claims.UserID, orgCtx.CallerRole, inviteID)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "Invite not found.")
		case errors.Is(err, ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "You cannot resend this invite.")
		case errors.Is(err, ErrInvalidStatus):
			httputil.WriteError(w, http.StatusConflict, "Invite has already been accepted or revoked.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to resend invite.")
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"invite": inv,
		"token":  token,
	})
}

func (h *Handler) handleRevokeInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	inviteID := chi.URLParam(r, "inviteID")
	if err := h.invSvc.Revoke(r.Context(), orgCtx.OrgID, claims.UserID, inviteID, orgCtx.CallerRole); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "Invite not found.")
		case errors.Is(err, ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "You cannot revoke this invite.")
		case errors.Is(err, ErrInvalidStatus):
			httputil.WriteError(w, http.StatusConflict, "Invite has already been accepted or revoked.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to revoke invite.")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleBatchCreateInvites(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	var req struct {
		Emails []string `json:"emails"`
		Role   string   `json:"role"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Role == "" {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "role is required.")
		return
	}
	if len(req.Emails) == 0 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "emails must not be empty.")
		return
	}

	// Deduplicate and validate emails.
	seen := make(map[string]struct{}, len(req.Emails))
	var validEmails []string
	var skipped []SkippedInvite

	for _, raw := range req.Emails {
		email := strings.ToLower(strings.TrimSpace(raw))
		if _, dup := seen[email]; dup {
			skipped = append(skipped, SkippedInvite{Email: raw, Reason: "duplicate"})
			continue
		}
		seen[email] = struct{}{}

		atIdx := strings.Index(email, "@")
		if atIdx <= 0 || !strings.Contains(email[atIdx+1:], ".") {
			skipped = append(skipped, SkippedInvite{Email: raw, Reason: "invalid_email"})
			continue
		}
		validEmails = append(validEmails, email)
	}

	// Batch-check already-members.
	if len(validEmails) > 0 {
		memberRows, err := h.pool.Query(r.Context(),
			`SELECT u.email FROM org_members m
			 JOIN users u ON u.id = m.user_id
			 WHERE m.org_id = $1 AND m.status = 'active' AND u.email = ANY($2)`,
			orgCtx.OrgID, validEmails,
		)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to check existing members.")
			return
		}
		alreadyMembers := make(map[string]struct{})
		for memberRows.Next() {
			var email string
			if scanErr := memberRows.Scan(&email); scanErr != nil {
				memberRows.Close()
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to check existing members.")
				return
			}
			alreadyMembers[email] = struct{}{}
		}
		memberRows.Close()
		if err := memberRows.Err(); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to check existing members.")
			return
		}

		filtered := validEmails[:0]
		for _, email := range validEmails {
			if _, isMember := alreadyMembers[email]; isMember {
				skipped = append(skipped, SkippedInvite{Email: email, Reason: "already_member"})
			} else {
				filtered = append(filtered, email)
			}
		}
		validEmails = filtered
	}

	// Chunk valid emails into groups of 50 and enqueue one job per chunk.
	const chunkSize = 50
	queued := 0
	jobCount := 0
	for i := 0; i < len(validEmails); i += chunkSize {
		end := i + chunkSize
		if end > len(validEmails) {
			end = len(validEmails)
		}
		chunk := validEmails[i:end]

		payload := struct {
			OrgID     string   `json:"org_id"`
			InviterID string   `json:"inviter_id"`
			Emails    []string `json:"emails"`
			Role      string   `json:"role"`
		}{
			OrgID:     orgCtx.OrgID,
			InviterID: claims.UserID,
			Emails:    chunk,
			Role:      req.Role,
		}

		_, err := jobs.Enqueue(r.Context(), h.pool, h.jobsRegistry, jobs.EnqueueParams{
			Handler:   "invite.bulk",
			Priority:  jobs.PriorityLow,
			Payload:   payload,
			OrgID:     &orgCtx.OrgID,
			CreatedBy: &claims.UserID,
		})
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to enqueue invite job.")
			return
		}
		queued += len(chunk)
		jobCount++
	}

	if skipped == nil {
		skipped = []SkippedInvite{}
	}
	httputil.WriteJSON(w, http.StatusAccepted, BatchCreateResult{
		Queued:   queued,
		JobCount: jobCount,
		Skipped:  skipped,
	})
}

func (h *Handler) handleBatchRevokeInvites(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	var req struct {
		InviteIDs []string `json:"invite_ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.InviteIDs) == 0 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "invite_ids must not be empty.")
		return
	}
	if len(req.InviteIDs) > 200 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "invite_ids must not exceed 200 entries.")
		return
	}

	count, err := h.invSvc.BatchRevoke(r.Context(), orgCtx.OrgID, claims.UserID, req.InviteIDs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to revoke invites.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]int{"revoked": count})
}

func (h *Handler) handleBatchResendInvites(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	var req struct {
		InviteIDs []string `json:"invite_ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.InviteIDs) == 0 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "invite_ids must not be empty.")
		return
	}
	if len(req.InviteIDs) > 50 {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "invite_ids must not exceed 50 entries.")
		return
	}

	items, err := h.invSvc.BatchResend(r.Context(), orgCtx.OrgID, claims.UserID, orgCtx.CallerRole, req.InviteIDs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to resend invites.")
		return
	}

	type responseItem struct {
		InviteID string `json:"invite_id"`
		Email    string `json:"email"`
	}
	out := make([]responseItem, 0, len(items))
	for _, item := range items {
		out = append(out, responseItem{InviteID: item.InviteID, Email: item.Email})
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"resent_count": len(out),
		"invites":      out,
	})
}

// ─── members ──────────────────────────────────────────────────────────────────

// handleListMembers returns the full member rows to manage_members holders; a
// view_members-only caller (mentor, instructor) gets the directory view with
// no email, status or join date.
func (h *Handler) handleListMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}
	canManage, err := h.authz.HasPermission(r.Context(), claims.UserID, orgCtx.OrgID, permManageMembers)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify permissions.")
		return
	}

	cursor := r.URL.Query().Get("cursor")
	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)

	page, err := h.memSvc.List(r.Context(), orgCtx.OrgID, cursor, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to list members.")
		return
	}
	if !canManage {
		httputil.WriteJSON(w, http.StatusOK, page.directory())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) handleUpdateMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	memberID := chi.URLParam(r, "memberID")
	var req UpdateMemberRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	member, err := h.memSvc.Update(r.Context(), orgCtx.OrgID, claims.UserID, orgCtx.CallerRole, memberID, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "Member not found.")
		case errors.Is(err, ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "You cannot modify this member.")
		case errors.Is(err, ErrLastOwner):
			httputil.WriteError(w, http.StatusConflict, "last_owner")
		case err.Error() == "invalid_status":
			httputil.WriteError(w, http.StatusUnprocessableEntity, "Invalid status value.")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to update member.")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, member)
}

func (h *Handler) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	orgCtx, ok := apimiddleware.GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return
	}

	memberID := chi.URLParam(r, "memberID")
	if err := h.memSvc.Remove(r.Context(), orgCtx.OrgID, claims.UserID, orgCtx.CallerRole, memberID); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "Member not found.")
		case errors.Is(err, ErrForbidden):
			httputil.WriteError(w, http.StatusForbidden, "You cannot remove this member.")
		case errors.Is(err, ErrLastOwner):
			httputil.WriteError(w, http.StatusConflict, "last_owner")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "Failed to remove member.")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ─── error mapping ────────────────────────────────────────────────────────────

func (h *Handler) mapOrgError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSlugTaken):
		httputil.WriteError(w, http.StatusConflict, "slug_taken")
	case errors.Is(err, ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, ErrForbidden):
		httputil.WriteError(w, http.StatusForbidden, "Forbidden.")
	case errors.Is(err, ErrLastOwner):
		httputil.WriteError(w, http.StatusConflict, "last_owner")
	case errors.Is(err, ErrAlreadyMember):
		httputil.WriteError(w, http.StatusConflict, "already_member")
	case errors.Is(err, ErrInvitePending):
		httputil.WriteError(w, http.StatusConflict, "invite_pending")
	case errors.Is(err, ErrOnboardingIncomplete):
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Onboarding must be completed before activating.")
	case errors.Is(err, ErrInvalidStatus):
		httputil.WriteError(w, http.StatusConflict, "Operation not allowed in the current org status.")
	case err.Error() == "invalid_slug":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Slug must be 3–63 characters, lowercase alphanumeric and hyphens.")
	case err.Error() == "reserved_slug":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "That slug is reserved.")
	case err.Error() == "invalid_name":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Name must be 2–100 characters.")
	case err.Error() == "invalid_org_type":
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Invalid organisation type.")
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "An unexpected error occurred.")
	}
}

// handleGetContentApproval reads whether tenant course releases need approval before being served.
func (h *Handler) handleGetContentApproval(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	mode, err := NewRepo(h.pool, nil).GetContentApproval(r.Context(), orgCtx.OrgID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load content approval setting.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"content_approval": mode})
}

// handlePutContentApproval switches the gate. It only gates new activations,
// pins and track-latest picks; content already served keeps being served.
func (h *Handler) handlePutContentApproval(w http.ResponseWriter, r *http.Request) {
	orgCtx, ok := apimiddleware.OrgCtxOr403(w, r)
	if !ok {
		return
	}
	var req struct {
		ContentApproval string `json:"content_approval"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.ContentApproval != contentrelease.ApprovalRequired && req.ContentApproval != contentrelease.ApprovalOff {
		httputil.WriteError(w, http.StatusBadRequest, "content_approval must be \"required\" or \"off\".")
		return
	}
	if err := NewRepo(h.pool, nil).UpsertContentApproval(r.Context(), orgCtx.OrgID, req.ContentApproval); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to save content approval setting.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"content_approval": req.ContentApproval})
}
