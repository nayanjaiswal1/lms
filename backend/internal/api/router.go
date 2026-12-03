package api

import (
	"errors"
	"github.com/mindforge/backend/internal/accessrequests"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/aiusage"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/assignments"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/captures"
	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/clienterrors"
	"github.com/mindforge/backend/internal/codingpractice"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/digest"
	"github.com/mindforge/backend/internal/emaillog"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/feedback"
	"github.com/mindforge/backend/internal/focuswall"
	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/highlights"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/mindforge/backend/internal/impersonation"
	"github.com/mindforge/backend/internal/impersonation/impersonationapi"
	"github.com/mindforge/backend/internal/interviewexp"
	"github.com/mindforge/backend/internal/interviewprep"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labbuild"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/learnhub"
	"github.com/mindforge/backend/internal/leetcode"
	"github.com/mindforge/backend/internal/legal"
	"github.com/mindforge/backend/internal/library"
	"github.com/mindforge/backend/internal/mcpconnect"
	"github.com/mindforge/backend/internal/mentoring"
	"github.com/mindforge/backend/internal/messaging"
	"github.com/mindforge/backend/internal/metrics"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	kitmw "github.com/nayanjaiswal1/kit/middleware"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/moderation"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/onboarding"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/orgdata"
	"github.com/mindforge/backend/internal/orgreports"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/orgs"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/pagevisits"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/platformaudit/auditapi"
	"github.com/mindforge/backend/internal/platformorgs"
	"github.com/mindforge/backend/internal/platformoverview"
	"github.com/mindforge/backend/internal/platformpayments"
	"github.com/mindforge/backend/internal/platformstaff"
	"github.com/mindforge/backend/internal/platformusers"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/presence"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/profile"
	"github.com/mindforge/backend/internal/project"
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/revisionplan"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/mindforge/backend/internal/scim"
	"github.com/nayanjaiswal1/kit/secrets"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/sessions"
	"github.com/mindforge/backend/internal/sitestatus"
	"github.com/mindforge/backend/internal/skillgap"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/storage"
	"github.com/mindforge/backend/internal/systemdesign"
	"github.com/mindforge/backend/internal/tasks"
	"github.com/mindforge/backend/internal/tickets"
	"github.com/mindforge/backend/internal/timeline"
	"github.com/mindforge/backend/internal/useroverview"
	"github.com/mindforge/backend/internal/weeklyrecap"
	"github.com/mindforge/backend/internal/whatsnew"
	"github.com/mindforge/backend/internal/wiki"
	"github.com/mindforge/backend/internal/workspace"
	"github.com/redis/go-redis/v9"
)

// NewRouter builds and returns the chi Router with all middleware and routes wired.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool, cache *session.Cache, rdb *redis.Client, store storage.StorageClient, aiProvider ai.LLMProvider, embedder ai.Embedder, jobsRegistry *jobs.Registry, rewardsSvc *rewards.Service, labsRuntime labs.ContainerRuntime, labsPrivateStore storage.PrivateStore, contentVerifier *contentrelease.Verifier) http.Handler {
	r := chi.NewRouter()

	// ─── Global middleware ────────────────────────────────────────────────────
	// First, so the Recoverer and access log lines carry the request id too.
	r.Use(apimiddleware.RequestID)
	r.Use(chimiddleware.Recoverer)
	// Not chimiddleware.RealIP: that one believes X-Forwarded-For from any
	// caller, which lets a client directly reaching this service forge a fresh
	// rate-limit bucket per request. Ours honours forwarding headers only from
	// TRUSTED_PROXY_CIDRS.
	r.Use(apimiddleware.RealIP(cfg))
	r.Use(apimiddleware.RedactRequestURI)
	httputil.SetMaxJSONBody(cfg.MaxBodyBytes)
	r.Use(kitmw.SecureHeaders, kitmw.MaxBody(cfg.MaxBodyBytes))
	r.Use(chimiddleware.Logger)
	// No global chimiddleware.Timeout: it force-writes a 504 the instant its
	// deadline passes (see its own doc comment), which cut off
	// labs.Service.WaitForReadiness's SSE stream every 30s even while the lab
	// was still legitimately provisioning (nested-Docker labs need up to
	// ProvisionTimeoutSeconds=90s). Slow operations already bound themselves
	// with their own context timeout (LLMTimeout, EvalJobTimeout, this
	// package's per-request deadlines) — a blanket HTTP-layer timeout is
	// redundant for those and actively wrong for the one long-lived endpoint.
	r.Use(corsMiddleware(cfg))
	r.Use(metrics.Middleware)
	// Read-only maintenance mode: refuses writes from non-staff while the switch is on.
	r.Use(apimiddleware.Maintenance(cfg, cache, pool))

	// Unauthenticated surface outside /api/auth: per-IP budgets, shared across
	// each bucket so varying a path token or short code cannot dodge the limit.
	// Most specific prefix first. Webhooks are excluded (the gateway is the
	// caller and authenticates by signature).
	r.Use(apimiddleware.RateLimitPaths(rdb, []apimiddleware.PathLimit{
		{Prefix: "/oauth/register", Bucket: "oauth-register", Max: cfg.OAuthRegisterRateLimitMax, Window: cfg.OAuthRegisterRateLimitWindow},
		{Prefix: "/oauth/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/mcp/public", Bucket: "mcp-public", Max: cfg.PublicMCPRateLimitMax, Window: cfg.PublicRateLimitWindow},
		// Shared by everyone behind one AI vendor's addresses; the tight limit is per connection (mcpconnect).
		{Prefix: "/mcp", Bucket: "mcp", Max: cfg.PublicRateLimitMax * 10, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/client-errors", Bucket: "client-errors", Max: cfg.PublicRateLimitMax / 4, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/p/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/public/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/calendar/events.ics", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/certificates/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/invitations/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/profile/public/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/paths/discover", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/paths/catalog", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/gitlab/callback", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/.well-known/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
	}))

	// ─── Health check ─────────────────────────────────────────────────────────
	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, "ok")
	}
	// Bare path for k8s probes (backend.yaml), which hit the pod directly, bypassing the gateway.
	r.Get("/health", healthHandler)
	// Readiness also needs the database. Redis is left out on purpose: with one
	// replica, failing here on a Redis blip would take the whole site down.
	r.Get("/ready", readyHandler(pool.Ping))
	// Same handler under /api so it's reachable from outside the cluster too: the gateway only
	// forwards /api, /oauth, /.well-known and /mcp to the backend (httproute.yaml) — a bare /health
	// request falls through to the frontend's catch-all "/" route and never reaches this handler.
	r.Get("/api/health", healthHandler)
	// Which build is live. Under /api because the gateway only forwards /api, /oauth, /.well-known and /mcp to the
	// backend; public like /health and carries no secrets.
	r.Get("/api/version", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"version": cfg.AppVersion, "commit": cfg.AppCommit, "build": cfg.AppBuild, "built_at": cfg.AppBuiltAt})
	})

	// Public: the auth pages read it at request time (the site key is visible to browsers anyway).
	r.Get("/api/public/captcha", apimiddleware.CaptchaConfig(cfg))

	// ─── Metrics ──────────────────────────────────────────────────────────────
	// Self-hosted, Caddy only proxies /api/*, so this is reachable only inside
	// the docker network. On hosts that serve the container directly (Render)
	// it is public, so it needs a bearer token (METRICS_TOKEN) and stays
	// closed in production without one.
	r.Handle("/metrics", apimiddleware.RequireMetricsToken(cfg, metrics.Handler()))

	// ─── Handlers ─────────────────────────────────────────────────────────────
	// Secrets vault — created once and shared by auth (MFA secrets), gitlab
	// (credentials) and orgs (OIDC client secrets). cmd/server/main.go builds its
	// own instance for background jobs the same way.
	secretsVault, err := secrets.New(cfg.EncryptionKey, cfg.EncryptionKeyPrevious)
	if err != nil {
		slog.Error("api: secrets vault init failed", "error", err)
		os.Exit(1)
	}
	authHandler := auth.NewHandler(cfg, pool, cache, rdb, secretsVault)
	onboardingHandler := onboarding.NewHandler(pool)
	// Built early (before certificatesRouter below) purely so the public
	// profile can list a learner's certificates — same *pool-backed Repo
	// shape certificatesRouter constructs internally for its own routes.
	profileCertsRepo := certificates.NewRepo(pool)
	profileHandler := profile.New(pool, cfg, store, profileCertsRepo, aiProvider)

	// Courses service is built explicitly (rather than via courses.New) so its
	// *courses.Service can be shared with the assessment and labs handlers below —
	// they call it to complete a course module when a lab/assessment finishes,
	// which is the only path allowed to mark those module types "completed".
	coursesRepo := courses.NewRepo(pool)
	entitlementsRouter := entitlements.New(pool, cfg.DefaultOrgID)
	storageLedger := orgstorage.NewLedger(pool, entitlementsRouter.Service, cfg.DefaultOrgID)
	coursesSvc := courses.NewService(coursesRepo, store, aiProvider, cfg, rewardsSvc, storageLedger)

	// authz is built before mentoring so its *authz.Service can back the
	// mentoring.assign_tickets / mentoring.manage_reports permission guards.
	authzHandler := authz.New(pool, rdb, cache)
	groupsSvc := groups.NewService(pool, authzHandler.Service())

	// coupons is a leaf package (no dependency on courses or mentoring) —
	// built before both so its *coupons.Service can be handed to each
	// directly, no interface indirection needed on this edge.
	couponsRouter := coupons.New(pool)

	// paymentProviders registers whichever gateways have credentials
	// configured (Stripe/Razorpay), falling back to the local stub outside
	// production — see payments.FromConfig.
	paymentProviders := payments.FromConfig(cfg)

	// calendar is built before sessions (below) because a booked mentor
	// session is projected onto the org calendar through this exact
	// *calendar.Service instance — same sharing rule its own Router doc
	// comment describes for mcpconnect.
	calendarRouter := calendar.New(pool, authzHandler.Service(), cfg)

	// sessions is built before mentoring so sessionsRouter.Service (satisfying
	// mentoring.PackConfirmer) can be injected into it: mentoring owns the one
	// payment-webhook endpoint and fans a delivery out to whichever product it
	// belongs to. The dependency is one-way — sessions imports calendar,
	// payments, and authz, never mentoring.
	sessionsRouter := sessions.New(pool, calendarRouter.Service, paymentProviders, cfg, groupsSvc)

	// tickets owns the shared conversations/messages CRUD backing both
	// general support tickets (kind=support) and mentor-assignment tickets
	// (kind=mentorship) — built before mentoring so mentoringRouter can be
	// handed its repo and build mentorship-ticket creation on top of it
	// instead of duplicating the CRUD.
	ticketsRouter := tickets.New(pool, authzHandler.Service(), cfg)

	// mentoring is built before the courses handler so mentoringRouter.Service
	// (satisfying courses.CoursePurchaser) can be injected into it. mentoring
	// only needs *courses.Repo (for CreateEnrollmentTx), not the courses
	// handler, so there is no import cycle: mentoring -> courses, courses ->
	// (local interface only, no mentoring import).
	mentoringRouter := mentoring.New(pool, ticketsRouter.Repo, paymentProviders, couponsRouter.Service, coursesRepo, sessionsRouter.Service, authzHandler.Service(), cfg)

	coursesRouter := courses.NewHandler(coursesRepo, coursesSvc, mentoringRouter.Service, couponsRouter.Service, rdb, cfg, authzHandler.Service())

	groupsHandler := groups.NewHandler(groupsSvc, store)
	assessmentHandler := assessment.New(pool, cfg, jobsRegistry, rewardsSvc, coursesSvc, groupsSvc, labsRuntime)
	rewardsHandler := rewards.New(pool, rdb)
	messagingRouter := messaging.New(pool, authzHandler.Service(), groupsSvc)
	feedbackRouter := feedback.New(pool, mentoringRouter.Service)
	knowledgeSvc := knowledge.NewService(pool)
	practiceRouter := practice.New(pool, aiProvider, knowledgeSvc)
	interviewPrepRouter := interviewprep.New(pool, cfg, aiProvider, practiceRouter.Service, knowledgeSvc)

	orgPolicy := orgpolicy.NewStore(pool, rdb)
	orgsHandler := orgs.NewHandler(cfg, pool, cache, secretsVault, jobsRegistry, orgPolicy)
	srsRouter := srs.New(pool)
	srsRouter.SetReviewHook(knowledgeSvc.RecordCardReview)
	// A second *srs.Repo wrapping the same pool (NewRepo holds no state of its
	// own beyond the pool reference) so mistakes.Service and mcpconnect can
	// reach GetDueCardsBySource/ReviewCard without srsRouter needing to expose
	// its unexported repo field.
	srsRepo := srs.NewRepo(pool)
	srsRepo.OnReview = knowledgeSvc.RecordCardReview
	mistakesRepo := mistakes.NewRepo(pool)
	mistakesSvc := mistakes.NewService(mistakesRepo, pool, jobsRegistry, knowledgeSvc)
	mistakesRouter := mistakes.NewHandler(mistakesRepo, mistakesSvc)
	pathsRouter := paths.New(pool, jobsRegistry)
	// Anonymous community stats and the sign-in-free MCP for public paths (internal/presence).
	presenceSvc := paths.NewPresenceService(pool, rdb, cfg.PresenceIDSecret)
	pathsRouter.SetGuestForgetter(presenceSvc)
	entriesRouter := entries.New(pool, aiProvider)
	capturesRouter := captures.New(pool, store, jobsRegistry, cfg.CaptureStorageQuotaBytes)
	interviewExpRouter := interviewexp.New(pool)
	// Wiki — shares coursesRepo (read-only) with systemDesignRouter/wiki.New's
	// other callers, to validate course_id on space create and check
	// enrollment on course-linked spaces without a second query path.
	wikiRouter := wiki.New(pool, coursesRepo)
	highlightsRouter := highlights.New(pool, aiProvider, jobsRegistry)
	focusWallRouter := focuswall.New(pool)
	pageVisitsRouter := pagevisits.New(pool)
	habitRouter := habit.New(pool)
	systemDesignRouter := systemdesign.New(pool, coursesRepo, aiProvider)
	// mentoringRouter.Service backs both the mentor-manual-issue authorization
	// check (MentorAuthChecker) and the paid-course threshold-auto-issue check
	// (PurchaseChecker) — it already sits above coursesRepo, so no new import
	// cycle is introduced.
	certificatesRouter := certificates.New(pool, coursesRepo, assessment.NewExecutor(cfg), mentoringRouter.Service, mentoringRouter.Service)
	tasksRouter := tasks.New(pool)
	projectRouter := project.New(pool)
	activityRouter := activity.New(pool)
	weeklyRecapRouter := weeklyrecap.New(pool)
	learnHubHandler := learnhub.New(pool)
	skillGapHandler := skillgap.New(pool)
	featuresRouter := features.New(pool, entitlementsRouter.Service, rdb)
	pricingRouter := pricing.New(pool)
	whatsNewRouter := whatsnew.New(pool)
	accessRequestsRouter := accessrequests.New(pool, cfg)
	siteStatusRouter := sitestatus.New(pool)
	platformStaffRouter := platformstaff.New(pool)
	revisionPlanRouter := revisionplan.New(pool, jobsRegistry)

	// Legal — Terms/Privacy consent tracking, no permission gating (every
	// authenticated user manages only their own acceptance record).
	legalRouter := legal.New(pool)

	// Moderation — content-report queue, gated on content.moderate for the
	// staff side (authzHandler already built above).
	moderationRouter := moderation.New(pool, authzHandler.Service())

	// Privacy — self-service data export/account deletion. Constructs its own
	// authz.AdminRepo (stateless over pool) rather than threading authzHandler's
	// private one through, since account deletion calls AdminRepo.SetUserStatus
	// directly (bypassing AdminService's self-action guard — see
	// internal/privacy/service.go).
	privacyRouter := privacy.New(pool, cache, store, authHandler.VerifyStepUp)

	// AI Connector (MCP) — lets a student connect their own Claude/ChatGPT to
	// their account via OAuth 2.1+PKCE. Built with coursesRepo/coursesSvc (not
	// a fresh *courses.Repo) and interviewPrepRouter.Service/
	// systemDesignRouter.Service so its tools share the exact same
	// enrollment/authorization rules and daily plan rate limit as the
	// student-facing API.
	mcpConnectRouter := mcpconnect.New(cfg, pool, coursesRepo, coursesSvc, calendarRouter.Service, mistakesRepo, mistakesSvc, srsRepo, interviewPrepRouter.Service, authzHandler.Service(), featuresRouter.Service(), embedder, knowledgeSvc, ratelimit.New(rdb))

	// Notifications — generic, dependency-free in-app notification domain
	// (Batch 5). Built before gitlabRouter below so its *notifications.Service
	// can be passed into gitlab.New's peer-review/CI-alert notification calls
	// (service_checkpoint.go, service_webhook.go).
	notificationsRouter := notifications.NewRouter(pool, jobsRegistry)

	// GitLab integration — org-level installation (PAT or OAuth service
	// account) plus per-user OAuth+PKCE connections (Batch 1). Uses the same
	// secrets vault created above for orgs.
	gitlabRouter := gitlab.New(pool, cfg, secretsVault, jobsRegistry, notificationsRouter.Service, aiProvider, groupsSvc)

	// Project Workspaces (docs/project-workspace.md) — vague requirement →
	// share link → interests → team → work items. Its own orgs.InviteService
	// instance (stateless over pool+cfg) backs accept → project invite; the
	// authz.Service is the projects.oversee checker behind RequireProjectRole.
	workspaceRouter := workspace.New(workspace.Deps{
		Pool:     pool,
		Cfg:      cfg,
		Perms:    authzHandler.Service(),
		Invites:  orgs.NewInviteService(pool, cfg),
		Notif:    notificationsRouter.Service,
		AI:       aiProvider,
		Jobs:     jobsRegistry,
		Limiter:  ratelimit.New(rdb),
		Profile:  profile.NewRepo(pool),
		Calendar: calendarRouter.Service,
		// Gitlab (Phase 4) — GitLab provisioning (POST .../gitlab/provision)
		// and MR-reviewer sync call back into gitlabRouter.Service() directly.
		Gitlab: gitlabRouter.Service(),
		// Certificates (Phase 5) — project-completion certificate issuance
		// (POST .../certificates) reuses certificates.Service's additive
		// project-completion path rather than duplicating cert issuance here.
		Certificates: certificatesRouter.Service(),
	})
	// contract-phase3.md "Change request": a feature spec page edited after
	// its doc was approved reopens the doc gate. wiki can't import workspace
	// (workspace already imports wiki for CreatePageTx/CreateProjectSpaceTx),
	// so this late-bound hook is wired here, the one place that imports both.
	wiki.SetPageUpdateHook(workspaceRouter.Service().RequestDocChange)
	// Phase 4 (contract-phase4.md 4a) — the reverse direction: gitlab calling
	// into workspace to link a ticket key found in a commit/branch/MR. Wired
	// here (not only in cmd/server/main.go's job-only gitlabSvcForJobs) so a
	// request-path call that itself dispatches a webhook synchronously (there
	// isn't one today, but SetWorkItemLinker costs nothing to keep consistent
	// between both gitlab.Service instances) never sees a nil linker either.
	// The one that matters in production is main.go's — see that wiring's own
	// doc comment for why webhook ingest always runs as a background job.
	gitlabRouter.Service().SetWorkItemLinker(workspaceRouter.Service())

	// Browser crash reports from the error boundaries: public (errors happen
	// signed out too), no CSRF, body capped, per-IP limited above.
	r.With(kitmw.MaxBody(clienterrors.MaxBodyBytes)).Post("/api/client-errors",
		clienterrors.NewHandler(opsalert.NewService(pool, notifications.NewService(pool, jobsRegistry)), ratelimit.New(rdb)).Submit)

	// Public auth routes — no auth, no CSRF. Rate-limited per client IP to blunt
	// credential stuffing, token brute force, and email-trigger abuse.
	r.Route("/api/auth", func(r chi.Router) {
		r.Use(apimiddleware.RateLimit(rdb, cfg.AuthRateLimitMax, cfg.AuthRateLimitWindow))
		r.Use(kitmw.RequireJSON, kitmw.MaxBody(cfg.AuthMaxBodyBytes))

		captcha := apimiddleware.RequireCaptcha(cfg)
		r.With(captcha).Post("/register", authHandler.HandleRegister)
		r.With(captcha).Post("/login", authHandler.HandleLogin)
		r.Post("/mfa/verify", authHandler.HandleMFAVerify)
		r.Post("/mfa/enroll/begin", authHandler.HandleMFAEnrollBegin)
		r.Post("/mfa/enroll/finish", authHandler.HandleMFAEnrollFinish)

		// /refresh and /logout act on an existing session identified purely by
		// cookie, so they are exactly the shape a cross-site request forgery
		// targets — one to force a token rotation, the other to sign the user
		// out. SameSite=Lax already blocks the cross-site POST, but that leaves
		// the whole defence resting on a single cookie attribute; the CSRF token
		// makes it explicit. They stay outside the RequireAuth group because
		// both must work with an access token that has already expired.
		csrf := apimiddleware.RequireCSRF(cfg)
		r.With(csrf).Post("/refresh", authHandler.HandleRefresh)
		r.With(csrf).Post("/logout", authHandler.HandleLogout)

		r.Post("/verify-email", authHandler.HandleVerifyEmail)
		r.Post("/resend-verification", authHandler.HandleResendVerification)
		r.With(captcha).Post("/forgot-password", authHandler.HandleForgotPassword)
		r.Post("/reset-password", authHandler.HandleResetPassword)

		// CSRF token endpoint — issues a token for unauthenticated page loads
		r.Get("/csrf-token", authHandler.HandleCSRFToken)

		// Social / OAuth — browser-redirect flow, no JSON body, no CSRF needed
		r.Get("/accounts/device", authHandler.HandleDeviceAccounts)
		r.Get("/google", authHandler.HandleOAuthRedirect("google"))
		r.Get("/google/callback", authHandler.HandleOAuthCallback("google"))
		r.Get("/github", authHandler.HandleOAuthRedirect("github"))
		r.Get("/github/callback", authHandler.HandleOAuthCallback("github"))
		r.Post("/social/exchange", authHandler.HandleSocialExchange)

		// Passkey (WebAuthn) login — unauthenticated ceremony, identity is
		// established by the authenticator response itself.
		r.Post("/webauthn/login/begin", authHandler.HandleWebAuthnLoginBegin)
		r.Post("/webauthn/login/finish", authHandler.HandleWebAuthnLoginFinish)
	})

	// Public invitation preview — no auth required
	assessmentHandler.RegisterPublicRoutes(r)

	// Public profile routes — no auth required (public profile pages).
	profileHandler.RegisterPublicRoutes(r)

	// Public calendar routes — invite-accept link and personal ICS feed are
	// both authorized by their own token, not a session cookie.
	calendarRouter.RegisterPublicRoutes(r)

	// SCIM 2.0 — the org's IdP provisions members and groups; authorised by the
	// org's bearer token, not a session cookie.
	scimTokens := scim.NewTokens(pool)
	scimBaseURL := strings.TrimRight(cfg.FrontendURL, "/") + scim.Root
	scim.NewHandler(scim.NewService(pool, cache, authzHandler.Service().InvalidateUser, scimBaseURL), scimTokens, ratelimit.New(rdb)).RegisterRoutes(r)

	// Public course catalog — anonymous marketplace listing for the landing page.
	coursesRouter.RegisterPublicRoutes(r)

	// Public pricing — the / and /org landing pages' pricing sections, editable
	// by a platform admin at /platform/pricing without a redeploy.
	pricingRouter.RegisterPublicRoutes(r)

	// AI Connector (MCP) — discovery, dynamic client registration, the
	// authorize/token endpoints, and /mcp itself. None of these are
	// cookie-authenticated (see RegisterPublicRoutes' own comment).
	mcpConnectRouter.RegisterPublicRoutes(r)
	// Read-only MCP over public subjects: no OAuth, no identity.
	mcpconnect.NewPublic(presenceSvc, rdb).RegisterPublicRoutes(r)
	presence.NewHandler(presenceSvc).RegisterPublicRoutes(r, apimiddleware.OptionalAuth(cfg, cache))

	// GitLab OAuth callback — the gitlab_oauth_states row (matched by the
	// state param) must belong to the signed-in session user; the Lax session
	// cookie is sent on the top-level redirect back from the GitLab instance.
	gitlabRouter.RegisterPublicRoutes(r, apimiddleware.OptionalAuth(cfg, cache))

	// Public certificate verification — no auth, proof of access is the
	// cert_uuid itself.
	certificatesRouter.RegisterPublicRoutes(r)

	// Payment gateway webhooks — the gateway itself is the caller,
	// authenticated by its own signature scheme (see mentoring/handler_webhook.go),
	// never a session cookie.
	mentoringRouter.RegisterPublicRoutes(r)

	// Email provider delivery webhooks (Brevo) — authenticated by the shared
	// secret header, never a session; moves email_log forward and suppresses bounces.
	emaillog.NewWebhookHandler(emaillog.New(pool), cfg.BrevoWebhookSecret).RegisterPublicRoutes(r)

	// One-click digest unsubscribe — the signed token in the link is the
	// credential (mail clients POST it with no session).
	digest.NewUnsubscribeHandler(pool, cfg.DigestUnsubscribeSecret).RegisterPublicRoutes(r)

	// Payments config — the currency every *_cents amount is denominated in.
	// Public: the anonymous catalog renders prices before any session exists.
	payments.RegisterPublicRoutes(r, cfg)

	// Project Workspace share page + anonymous interest form — no auth, no
	// CSRF; rate-limited per IP/email/project inside the handler.
	workspaceRouter.RegisterPublicRoutes(r)

	// Request-access form and the sign-up mode read shown on /register.
	accessRequestsRouter.RegisterPublicRoutes(r)
	siteStatusRouter.RegisterPublicRoutes(r)

	// Public roadmap Discover gallery — anonymous browse of roadmaps (paths of kind
	// 'roadmap') their owners marked is_public, same pattern as the public course catalog.
	pathsRouter.RegisterPublicRoutes(r)

	// GET /api/paths/:slug/items works both signed in and anonymous — a tracked path or
	// an owner's roadmap, or anyone's is_public roadmap read-only, from the same URL (no
	// separate "public" path). See RegisterOptionalAuthRoutes.
	pathsRouter.RegisterOptionalAuthRoutes(r, apimiddleware.OptionalAuth(cfg, cache), authzHandler.Service())

	// Protected routes — RequireAuth + RequireCSRF on all mutations
	viewAsStore := impersonation.NewStore(pool, privacy.DeletionReason)
	requireAuth := apimiddleware.RequireAuth(cfg, cache, pool, viewAsStore)

	// GET /api/me: the caller plus ?include= parts in one call (see me.go). Dispatches
	// through the top-level router r, so it's registered on r, not a group.
	r.With(requireAuth).Get("/api/me", meHandler(r))

	r.Group(func(r chi.Router) {
		r.Use(requireAuth)
		r.Use(apimiddleware.RequireActiveOrg(pool))
		r.Use(apimiddleware.RequireOrgSecurity(orgPolicy, cache, pool))
		r.Use(apimiddleware.RequireCSRF(cfg))
		r.Use(apimiddleware.RateLimitUser(rdb, cfg.UserRateLimitMax, cfg.UserRateLimitWindow))
		r.Use(apimiddleware.LLMQuotaContext)

		r.Get("/api/auth/me", authHandler.HandleMe)
		impersonationapi.NewRouter(cfg, pool, viewAsStore).RegisterRoutes(r)
		r.Post("/api/auth/logout-all", authHandler.HandleLogoutAll)
		r.Get("/api/auth/sessions", authHandler.HandleSessionsList)
		r.Delete("/api/auth/sessions/{id}", authHandler.HandleSessionRevoke)
		r.Get("/api/auth/accounts", authHandler.HandleAccountsList)
		r.With(featuresRouter.RequireFeature("multi_account")).Post("/api/auth/accounts/switch", authHandler.HandleAccountSwitch)
		r.Post("/api/auth/accounts/signout-all", authHandler.HandleAccountsSignOutAll)
		r.Delete("/api/auth/accounts/{user_id}", authHandler.HandleAccountRemove)
		r.Post("/api/auth/change-password", authHandler.HandleChangePassword)
		r.Get("/api/auth/mfa", authHandler.HandleMFAStatus)
		r.Post("/api/auth/mfa/setup", authHandler.HandleMFASetup)
		r.Post("/api/auth/mfa/enable", authHandler.HandleMFAEnable)
		r.Post("/api/auth/mfa/disable", authHandler.HandleMFADisable)
		r.Post("/api/auth/mfa/recovery-codes", authHandler.HandleMFARecoveryRegenerate)

		// Passkey (WebAuthn) enrollment/management — the account must already
		// exist (created via password or OAuth) before a passkey can be added.
		r.Post("/api/auth/webauthn/register/begin", authHandler.HandleWebAuthnRegisterBegin)
		r.Post("/api/auth/webauthn/register/finish", authHandler.HandleWebAuthnRegisterFinish)
		r.Get("/api/auth/webauthn/credentials", authHandler.HandleWebAuthnCredentialsList)
		r.Patch("/api/auth/webauthn/credentials/{id}", authHandler.HandleWebAuthnCredentialRename)
		r.Delete("/api/auth/webauthn/credentials/{id}", authHandler.HandleWebAuthnCredentialDelete)

		r.Post("/api/user/onboarding", onboardingHandler.HandleSave)
		r.Get("/api/user/onboarding", onboardingHandler.HandleGet)

		// Groups — the org's group tree, members and mentors. Core structure,
		// so deliberately outside the Assessments and GitLab feature flags;
		// modules mount their own /api/groups/{groupID}/… routes.
		groupsHandler.Mount(r, authzHandler.Service())

		// Assessment & Evaluation Management System — question bank, assessments,
		// batches, assignment, attempts, anti-cheat, and analytics. Role guards are
		// applied per sub-group inside RegisterRoutes.
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("assessments"))
			assessmentHandler.RegisterRoutes(r, authzHandler.Service())
		})

		// Profile — authenticated routes (me, skills, avatar, admin user lookup).
		profileHandler.RegisterRoutes(r, authzHandler.Service())

		// Courses — course CRUD, sections, modules, enrollment, progress, AI outline.
		coursesRouter.RegisterRoutes(r)

		// Messaging — batch messages, reactions, FAQ management.
		messagingRouter.RegisterRoutes(r)

		// Feedback — post-completion ratings/comments for courses, assessments, labs, mentors,
		// plus experience reports (post-activity "did anything go wrong" capture).
		feedbackRouter.RegisterRoutes(r)

		// Tickets — shared support/mentorship ticket CRUD and messaging
		// (/api/tickets*); mount before mentoring's own routes since both
		// build on the same conversations/messages tables.
		ticketsRouter.RegisterRoutes(r)

		// Mentoring — mentor-ticket lifecycle (request/claim/assign/close/
		// change-request), mentor directory, mentor reports.
		mentoringRouter.RegisterRoutes(r)

		// Coupons — admin CRUD, gated by payments.manage_coupons.
		couponsRouter.RegisterRoutes(r, authzHandler.Service())

		// Practice — AI interview prep sessions and answer review.
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("practice_ai"))
			practiceRouter.RegisterRoutes(r, authzHandler.Service())

			// Interview Prep — paste a job title/JD, get a scored multi-round mock
			// test (conceptual round via practice, coding round self-contained).
			interviewPrepRouter.RegisterRoutes(r, authzHandler.Service())
		})

		// Orgs — multi-tenant org management, members, invites, domains, onboarding.
		orgsHandler.RegisterRoutes(r, authzHandler.Service())
		orgstorage.RegisterRoutes(r, storageLedger, authzHandler.Service())

		// Org data export (owner-only zip built by a job, expiring download) and history retention.
		orgdata.NewHandler(orgdata.NewService(pool, labsPrivateStore, jobsRegistry)).RegisterRoutes(r, authzHandler.Service())

		// SCIM token management (owner-only).
		scim.NewAdminHandler(scimTokens, scimBaseURL).RegisterRoutes(r, authzHandler.Service())

		// Org learner reports — progress table, CSV export, course funnel.
		orgreports.NewHandler(orgreports.NewService(pool), ratelimit.New(rdb)).RegisterRoutes(r, authzHandler.Service())

		// Course/path assignments with due dates, their report and the learner's own list.
		assignments.NewHandler(assignments.NewService(pool), ratelimit.New(rdb)).RegisterRoutes(r, authzHandler.Service())

		// SRS — spaced-repetition cards, daily review queue, SM-2 scheduling.
		srsRouter.RegisterRoutes(r, authzHandler.Service())

		// Mistakes — the Mistake & Progress Ledger: timestamped mistake events,
		// per-category trend summary, resolve. Spaced revision for these rides
		// the SRS engine above (source_type="mistake"), not a separate queue.
		mistakesRouter.RegisterRoutes(r, authzHandler.Service())

		// Paths — curated problem-list tracker: create/start a path, track
		// per-problem progress (todo/done/revisit).
		pathsRouter.RegisterRoutes(r, authzHandler.Service())

		// LeetCode sync — link a LeetCode account and mark its solved problems as solved elsewhere on every sheet.
		leetcode.New(pool, rdb).RegisterRoutes(r, authzHandler.Service())

		// Coding practice — LeetCode-style problems inside a course lesson.
		codingpractice.New(pool, rdb, coursesSvc, cfg).RegisterRoutes(r, authzHandler.Service())

		// Entries — learning journal (titled, categorised) and the one-page-a-day
		// diary with AI-detected habit/task mentions and Fix English.
		entriesRouter.RegisterRoutes(r, authzHandler.Service())

		// Knowledge Captures — screenshot/PDF/link inbox: extract, AI-classify
		// as a note or drillable question, dedup against the journal/SRS
		// cards, promote on review. See docs/captures.md.
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("captures"))
			capturesRouter.RegisterRoutes(r, authzHandler.Service())
		})

		// Interview Experiences — crowd-sourced company/position-tagged Q&A
		// board: multi-user continuation, nested discussion, voting. Unlike
		// every other domain, reads are platform-wide, not org-scoped.
		interviewExpRouter.RegisterRoutes(r, authzHandler.Service())

		// Wiki — spaces, pages, TipTap-editor content, versioning, comments,
		// templates, search. Gated on content.wiki; space delete additionally
		// requires the org admin role. Off by default per org (the "wiki" feature flag).
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("wiki"))
			wikiRouter.RegisterRoutes(r, authzHandler.Service())
		})

		// Knowledge memory page — clusters, points, batch edits. Off by default
		// per org (the knowledge_memory feature flag).
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature(knowledge.FeatureKey))
			knowledgeSvc.RegisterRoutes(r, authzHandler.Service(), practice.PermUse)
		})

		// What Now? — deterministic task-triage: capture, pick-now scoring,
		// plan-today, breakdown, stuck resolution, weekly recap. Also backs
		// the Linked Task Board (board/links/templates routes).
		tasksRouter.RegisterRoutes(r, authzHandler.Service())

		// Project — lightweight personal project list, used as a task_links
		// target on the Linked Task Board.
		projectRouter.RegisterRoutes(r)

		// Activity — read-only cross-domain timeline (module/course
		// completions, quiz attempts, MCP reflections, path problems solved,
		// lab completions, SM-2 card reviews) for the dashboard widget and
		// the /activity page.
		activityRouter.RegisterRoutes(r)

		// Weekly recap - the full week behind the Sunday email (content.srs).
		weeklyRecapRouter.RegisterRoutes(r, authzHandler.Service())

		// Learn hub — one cheap count per hub card (enrollments, roadmap
		// progress, prep plans, pending assessments, saved highlights, due
		// SRS cards, path progress, wiki spaces, interview-exp posts),
		// replacing 9 separate full-list fetches the /learn page used to make.
		learnHubHandler.RegisterRoutes(r)
		skillGapHandler.RegisterRoutes(r, authzHandler.Service())

		// Feature flags — resolves org-enabled features + per-user entitlements
		// for the current session (frontend's <AccessGate>/<FeatureFlagProvider>).
		featuresRouter.RegisterRoutes(r)
		// Org admin (owner/admin org role) grants/revokes a feature for one
		// member; platform admin (super_admin) turns a feature on/off for a
		// whole org.
		featuresRouter.RegisterOrgAdminRoutes(r, authzHandler.Service())
		featuresRouter.RegisterPlatformRoutes(r)

		// Entitlements — current account's quota usage (My Plan page), plus
		// the platform admin's plan-limits editor and tier-assignment
		// endpoints. The gate half of plan_limits is consumed inside
		// featuresRouter's Resolve, not exposed as its own read endpoint.
		entitlementsRouter.RegisterRoutes(r)
		entitlementsRouter.RegisterPlatformRoutes(r)

		// Pricing — platform admin (super_admin) edits the marketing pricing
		// tiers shown on the / and /org landing pages.
		pricingRouter.RegisterPlatformRoutes(r)

		// What's new — sidebar changelog feed (any authenticated user) plus the
		// platform admin's (super_admin) entry editor at /platform/whats-new.
		whatsNewRouter.RegisterRoutes(r)
		whatsNewRouter.RegisterPlatformRoutes(r)

		// Access requests — platform admin (super_admin) approves (queues an
		// org invite) or declines requests made while sign-ups are closed.
		accessRequestsRouter.RegisterPlatformRoutes(r)
		siteStatusRouter.RegisterPlatformRoutes(r)

		// Platform staff — the platform owner (super_admin) appoints and
		// removes platform admins.
		platformStaffRouter.RegisterPlatformRoutes(r)

		// Platform user support — the owner's cross-org account page: global
		// suspend, MFA reset, force sign-out, resend verification, erased accounts.
		platformusers.NewRouter(pool, platformusers.New(pool, cache, cfg.EmailVerificationTTL)).RegisterPlatformRoutes(r)

		// Platform org management — list, detail, suspend/restore, transfer
		// ownership, soft-delete with a grace period.
		platformorgs.NewRouter(pool, platformorgs.New(pool)).RegisterPlatformRoutes(r)

		// Platform payments — purchase search, failed/duplicate webhook events with a
		// safe replay, refunds through the org refund services, revenue by day/week.
		platformpayments.NewRouter(pool, platformpayments.New(pool,
			mentoringRouter.Service, platformpayments.RefundFunc(sessionsRouter.Service.RefundPack), mentoringRouter.Service,
			func(err error) bool { return errors.Is(err, mentoring.ErrNotReplayable) },
		)).RegisterPlatformRoutes(r)

		// Platform email — delivery log (resend failed), suppression list.
		emaillog.NewRouter(pool, emaillog.New(pool)).RegisterPlatformRoutes(r)

		// Platform AI usage — spend by day, model, feature and org, quota/budget hits,
		// and the owner's per-org monthly budgets.
		aiusage.NewRouter(pool, aiusage.NewService(pool)).RegisterPlatformRoutes(r)

		// Platform audit log — the owner's read-only view of every staff mutation.
		auditapi.New(pool).RegisterPlatformRoutes(r)

		// Platform overview — the /platform home rollup (queues, growth, owner-only ops health).
		platformoverview.New(pool).RegisterPlatformRoutes(r)

		// RBAC — permission catalogue, role CRUD, user-role assignment, audit log.
		authzHandler.RegisterRoutes(r)

		// User overview — cross-domain progress data (courses/activity/paths/
		// mistakes/habits/journal) for the admin user detail page. Reuses the
		// coursesRepo/mistakesRepo already built above and authzHandler's
		// *authz.Service for its permission gate; see internal/useroverview's
		// package doc for why this couldn't live inside internal/authz itself
		// (courses and journal both import authz, so authz importing them back
		// would be a cycle).
		useroverview.New(pool, authzHandler.Service(), coursesRepo).RegisterRoutes(r)

		// Job Management System — org job list/cancel/retry, admin stats, worker view.
		jobsHandler := jobs.NewHTTPHandler(pool, rdb, cfg, jobsRegistry)
		jobsHandler.RegisterRoutes(r, authzHandler.Service())
		opsalert.NewHTTPHandler(pool, opsalert.NewService(pool, notifications.NewService(pool, jobsRegistry))).RegisterRoutes(r)

		// Rewards — XP, badges, leaderboard.
		rewardsHandler.RegisterRoutes(r)

		// Highlights — in-content text selection, AI explain, revision saves, analytics.
		highlightsRouter.RegisterRoutes(r, authzHandler.Service())

		// Focus Wall — personal sticky-note corkboard.
		focusWallRouter.RegisterRoutes(r)

		// Page visits — the top-bar finder's personal Recent / Most visited lists.
		pageVisitsRouter.RegisterRoutes(r)

		// Habit Tracker — personal daily/weekly/monthly habits and check-offs.
		habitRouter.RegisterRoutes(r)

		// System Design — per-question Excalidraw whiteboard attempts, AI
		// clarifying-question chat, and AI feedback on course modules of
		// type='system_design'.
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("system_design"))
			systemDesignRouter.RegisterRoutes(r, authzHandler.Service())
		})

		// Certificates — course final test (MCQ + coding), grading, and
		// certificate issuance/verification.
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("certificates"))
			certificatesRouter.RegisterRoutes(r, authzHandler.Service())
		})

		// Labs — interactive sandboxed lab environments (terminal, code, guided, playground).
		// gitlabRouter.Service() is labs.New's Batch 3 RepoPreparer slot — built
		// above (before this call, same reasoning as the router.go's own
		// pre-existing gitlabRouter-before-labsHandler ordering) so a fresh
		// terminal auto-clones its team's repo when GitLab is configured; it's
		// never nil here since gitlab.Service always exists once an org has an
		// installation; it's still a nil-safe optional dependency to labs
		// itself (empty script -> skip) when no installation/connection exists.
		labsHandler := labs.New(pool, rdb, cfg.LabTokenSecret, "mindforge-labproxy", cfg.PistonURL, cfg.PistonTimeout, cfg.LabSnippetDailyLimit, cfg.LabsFreePoolMaxConcurrent, coursesSvc, labsRuntime, gitlabRouter.Service(), notificationsRouter.Service, entitlementsRouter.Service, aiProvider, labsPrivateStore, cfg.LabsGradeTimeout)
		labsHandler.RegisterRoutes(r, authzHandler.Service())
		labsHandler.RegisterAdminRoutes(r, authzHandler.Service())
		labsHandler.RegisterPlatformRoutes(r, cfg.LabsHostMonthlyCostPaise, cfg.LabsFreePoolMaxConcurrent)

		// Lab authoring — block library, recipe CRUD, composition validator and
		// AI ticket drafts (kind-agnostic engine; docs/debug-labs.md Part 2).
		labAuthorHandler := labauthor.New(pool, rdb, aiProvider, cfg)
		labAuthorHandler.RegisterRoutes(r, authzHandler.Service(), pool)

		// Library — "Add from library" course-builder search + one shared
		// insert path over labs/quizzes/notes (docs/debug-labs.md Part 3).
		// Reuses coursesRepo/labsHandler.Repo()/labsHandler.Service() rather
		// than standing up second copies; assessmentRepo is a fresh stateless
		// wrapper over the same pool (assessment.Repo carries no state of its
		// own beyond the pool, same as coursesRepo/labsRepo).
		libraryRouter := library.New(pool, coursesRepo, labsHandler.Repo(), labsHandler.Service(), assessment.NewRepo(pool))
		libraryRouter.RegisterRoutes(r, authzHandler.Service())

		// Build/verify/preview/publish endpoints of the same API; the render and
		// verify jobs themselves run in the worker (cmd/server/main.go).
		labBuildSvc := labbuild.New(pool, rdb, labsRuntime, labsPrivateStore, labsHandler.Service(), libraryRouter.Service(),
			labAuthorHandler.Service(), jobsRegistry,
			labbuild.NewConfig(cfg))
		labbuild.NewHandler(labBuildSvc).RegisterRoutes(r, authzHandler.Service())

		// Tenant content bundles — import, verify, pin, yank releases. The verifier
		// (built and run by cmd/server) uses the sandbox runtime of the labs; without
		// an isolated, disk-capped one verification 503s.
		contentrelease.NewHandler(contentVerifier.Service(), contentVerifier, rdb).
			RegisterRoutes(r, authzHandler.Service(), pool)

		// Calendar — events, RSVPs, recurring series, external invites, personal ICS feed.
		calendarRouter.RegisterRoutes(r)
		timeline.New(pool, calendarRouter.Service, knowledgeSvc).RegisterRoutes(r)

		// Mentor session booking — mentor availability, the bookable slot
		// grid, booking/cancel/reschedule with credit accounting, post-session
		// feedback and mentor notes, and the org's booking policy. Only the
		// admin surface is permission-gated; booking your own session is
		// authorized per-row inside the service.
		sessionsRouter.RegisterRoutes(r, authzHandler.Service())

		// Revision plan — AI-ranked weak topics built from a learner's actual
		// knowledge-check accuracy and lesson reflections in a completed course.
		revisionPlanRouter.RegisterRoutes(r)

		// AI Connector (MCP) — consent screen (details/approve/deny) and the
		// settings-page connection list/revoke, all called by our own frontend.
		mcpConnectRouter.RegisterRoutes(r)

		// GitLab integration — installation management (admin-only) and
		// per-user connect/status/disconnect (any org member).
		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("gitlab_integration"))
			gitlabRouter.RegisterRoutes(r, authzHandler.Service())
			workspaceRouter.RegisterGroupProjectRoutes(r, authzHandler.Service())
		})

		// Project Workspaces — every route resolves the caller's project role
		// live (workspace.RequireProjectRole); creation needs projects.create.
		workspaceRouter.RegisterRoutes(r, authzHandler.Service())

		// Notifications — generic in-app notifications: list, unread count,
		// mark read/read-all. Any authenticated member, row-scoped to their
		// own notifications.
		notificationsRouter.RegisterRoutes(r)

		// Legal — check/record Terms/Privacy consent.
		legalRouter.RegisterRoutes(r)

		// Privacy — export/delete-account.
		privacyRouter.RegisterRoutes(r)

		// Moderation — file/list/resolve content reports.
		moderationRouter.RegisterRoutes(r)
	})

	return r
}

// corsMiddleware sets CORS headers allowing the configured FRONTEND_URL origin
// (plus any CORS_EXTRA_ORIGINS) with credentials.  X-CSRF-Token is explicitly
// listed so browser JS can send it.
func corsMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (origin == cfg.FrontendURL || slices.Contains(cfg.CORSExtraOrigins, origin)) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
				w.Header().Set("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
