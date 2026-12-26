package api

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"

	kitmetrics "github.com/nayanjaiswal1/kit/metrics"

	"github.com/mindforge/backend/internal/accessrequests"
	"github.com/mindforge/backend/internal/adaptive"
	"github.com/mindforge/backend/internal/aidraft"
	"github.com/mindforge/backend/internal/cohort"
	"github.com/mindforge/backend/internal/subscriptions"
	"github.com/mindforge/backend/internal/tutor"
	"github.com/nayanjaiswal1/kit/captcha"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/activity"

	"github.com/mindforge/backend/internal/aiusage"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/assignments"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/captures"
	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/clienterrors"
	"github.com/mindforge/backend/internal/codesim"
	"github.com/mindforge/backend/internal/codingpractice"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/discussions"
	"github.com/mindforge/backend/internal/emaillog"
	"github.com/mindforge/backend/internal/embedcache"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/experiments"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/feedback"
	"github.com/mindforge/backend/internal/focuswall"
	"github.com/mindforge/backend/internal/geo"
	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/highlights"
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
	"github.com/mindforge/backend/internal/meetings"
	"github.com/mindforge/backend/internal/mentoring"
	"github.com/mindforge/backend/internal/messaging"
	"github.com/mindforge/backend/internal/metrics"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/moderation"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/onboarding"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/orgdata"
	"github.com/mindforge/backend/internal/orgpolicy"
	"github.com/mindforge/backend/internal/orgreports"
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
	"github.com/mindforge/backend/internal/ppp"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/presence"
	"github.com/mindforge/backend/internal/pricing"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/mindforge/backend/internal/profile"
	"github.com/mindforge/backend/internal/project"
	"github.com/mindforge/backend/internal/qbank"
	"github.com/mindforge/backend/internal/realtime"
	"github.com/mindforge/backend/internal/revisionplan"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/mindforge/backend/internal/scim"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/sessions"
	"github.com/mindforge/backend/internal/sitestatus"
	"github.com/mindforge/backend/internal/skillgap"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/systemdesign"
	"github.com/mindforge/backend/internal/tasks"
	"github.com/mindforge/backend/internal/tickets"
	"github.com/mindforge/backend/internal/timeline"
	"github.com/mindforge/backend/internal/tutormemory"
	"github.com/mindforge/backend/internal/useroverview"
	"github.com/mindforge/backend/internal/webhooks"
	"github.com/mindforge/backend/internal/weeklyrecap"
	"github.com/mindforge/backend/internal/whatsnew"
	"github.com/mindforge/backend/internal/wiki"
	"github.com/mindforge/backend/internal/workspace"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/llm"
	kitmw "github.com/nayanjaiswal1/kit/middleware"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/nayanjaiswal1/kit/secrets"
	"github.com/nayanjaiswal1/kit/storage"
	"github.com/redis/go-redis/v9"
)

const samlMaxBodyBytes = 512 << 10

func NewRouter(events *realtime.Hub, cfg *config.Config, pool *pgxpool.Pool, cache *session.Cache, rdb *redis.Client, store storage.StorageClient, aiProvider llm.LLMProvider, embedder llm.Embedder, jobsRegistry *jobs.Registry, rewardsSvc *rewards.Service, labsRuntime labs.ContainerRuntime, labsPrivateStore storage.PrivateStore, videoStore courses.VideoStore, contentVerifier *contentrelease.Verifier) http.Handler {
	r := chi.NewRouter()
	r.NotFound(httputil.NotFound)
	r.MethodNotAllowed(httputil.MethodNotAllowed)

	r.Use(kitmw.RequestID)
	r.Use(chimiddleware.Recoverer)
	country, err := geo.Middleware(cfg.TrustedCountryHeader, cfg.TrustedProxyCIDRs)
	if err != nil {
		slog.Error("router: TRUSTED_PROXY_CIDRS", "error", err)
		os.Exit(1)
	}
	r.Use(country)
	edgeIP, err := apimiddleware.TrustedClientIPHeader(cfg.TrustedClientIPHeader, cfg.TrustedProxyCIDRs)
	if err != nil {
		slog.Error("router: TRUSTED_PROXY_CIDRS", "error", err)
		os.Exit(1)
	}
	r.Use(edgeIP)
	realIP, err := kitmw.RealIP(cfg.TrustedProxyCIDRs)
	if err != nil {
		slog.Error("router: TRUSTED_PROXY_CIDRS", "error", err)
		os.Exit(1)
	}
	r.Use(realIP)
	r.Use(apimiddleware.RedactRequestURI)
	httputil.SetMaxJSONBody(cfg.MaxBodyBytes)
	r.Use(kitmw.SecureHeaders, kitmw.MaxBody(cfg.MaxBodyBytes))
	r.Use(chimiddleware.Logger)

	r.Use(corsMiddleware(cfg))
	r.Use(metrics.App.Middleware)

	r.Use(apimiddleware.Maintenance(cfg, cache, pool))

	r.Use(apimiddleware.RateLimitPaths(rdb, []apimiddleware.PathLimit{
		{Prefix: "/oauth/register", Bucket: "oauth-register", Max: cfg.OAuthRegisterRateLimitMax, Window: cfg.OAuthRegisterRateLimitWindow},
		{Prefix: "/oauth/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/mcp/public", Bucket: "mcp-public", Max: cfg.PublicMCPRateLimitMax, Window: cfg.PublicRateLimitWindow},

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
		{Prefix: meetings.CallbackPath, Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/api/gitlab/callback", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
		{Prefix: "/.well-known/", Bucket: "public", Max: cfg.PublicRateLimitMax, Window: cfg.PublicRateLimitWindow},
	}))

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, "ok")
	}

	r.Get("/health", healthHandler)

	r.Get("/ready", readyHandler(pool.Ping))

	r.Get("/api/health", healthHandler)

	r.Get("/api/version", func(w http.ResponseWriter, r *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"version": cfg.AppVersion, "commit": cfg.AppCommit, "build": cfg.AppBuild, "built_at": cfg.AppBuiltAt})
	})

	cohort.New(cohort.NewService(pool, nil), nil).RegisterPublicRoutes(r)
	r.Get("/api/public/captcha", captcha.SiteKeyHandler(cfg.TurnstileSiteKey))

	r.Handle("/metrics", kitmw.RequireBearer(cfg.MetricsToken, cfg.IsLocalDev(), kitmetrics.Handler()))

	secretsVault, err := secrets.New(cfg.EncryptionKey, cfg.EncryptionKeyPrevious)
	if err != nil {
		slog.Error("api: secrets vault init failed", "error", err)
		os.Exit(1)
	}
	authHandler := auth.NewHandler(cfg, pool, cache, rdb, secretsVault)
	onboardingHandler := onboarding.NewHandler(pool)

	profileCertsRepo := certificates.NewRepo(pool)
	profileHandler := profile.New(pool, cfg, store, profileCertsRepo, aiProvider)

	coursesRepo := courses.NewRepo(pool)
	entitlementsRouter := entitlements.New(pool, cfg.DefaultOrgID)
	storageLedger := orgstorage.NewLedger(pool, entitlementsRouter.Service, cfg.DefaultOrgID)
	coursesSvc := courses.NewService(coursesRepo, store, aiProvider, cfg, rewardsSvc, storageLedger)
	coursesSvc.SetVideoStore(videoStore)
	coursesSvc.SetEmbeddings(embedcache.New(pool, embedder, cfg.EmbedModel, cfg.EmbedDims))

	authzHandler := authz.New(pool, rdb, cache)
	groupsSvc := groups.NewService(pool, authzHandler.Service())

	couponsRouter := coupons.New(pool)

	paymentProviders := payments.FromConfig(cfg)
	paymentProviders.SetRouting(payments.RouteFrom(pool))

	calendarRouter := calendar.New(pool, authzHandler.Service(), cfg)

	sessionsRouter := sessions.New(pool, calendarRouter.Service, paymentProviders, cfg, groupsSvc)
	meetingsSvc := meetings.NewService(pool, secretsVault, cfg)
	meetingsHandler := meetings.NewHandler(meetingsSvc)
	sessionsRouter.Service.SetMeetings(meetingsSvc)

	ticketsRouter := tickets.New(pool, authzHandler.Service(), cfg)

	mentoringRouter := mentoring.New(pool, ticketsRouter.Repo, paymentProviders, couponsRouter.Service, coursesRepo, sessionsRouter.Service, authzHandler.Service(), cfg)
	regionalPricing := ppp.NewService(pool)
	billingSvc := billing.NewService(pool, secretsVault, cfg.PaymentsCurrency, cfg.FrontendURL)
	mentoringRouter.Service.SetBilling(billingSvc)
	sessionsRouter.Service.SetBilling(billingSvc)
	billingHandler := billing.NewHandler(billingSvc, authzHandler.Service(), ratelimit.New(rdb), coursesRepo.EnrollTx)
	billingHandler.RegisterPublicRoutes(r)
	subscriptionsSvc := subscriptions.NewService(pool, paymentProviders, cfg.PaymentsCurrency, cfg.FrontendURL, cfg.DefaultOrgID)
	mentoringRouter.Service.SetSubscriptions(subscriptionsSvc)
	subscriptionsHandler := subscriptions.NewHandler(subscriptionsSvc, authzHandler.Service(), ratelimit.New(rdb))
	subscriptionsHandler.RegisterPublicRoutes(r)
	mentoringRouter.Service.SetPricing(regionalPricing)
	coursesSvc.SetPricing(regionalPricing)

	coursesRouter := courses.NewHandler(coursesRepo, coursesSvc, mentoringRouter.Service, couponsRouter.Service, rdb, cfg, authzHandler.Service())

	groupsHandler := groups.NewHandler(groupsSvc, store, storageLedger)
	assessmentHandler := assessment.New(pool, cfg, jobsRegistry, rewardsSvc, coursesSvc, groupsSvc, labsRuntime)
	rewardsHandler := rewards.New(pool, rdb)
	limiter := ratelimit.New(rdb)
	messagingRouter := messaging.New(pool, authzHandler.Service(), groupsSvc)
	feedbackRouter := feedback.New(pool, mentoringRouter.Service)
	knowledgeSvc := knowledge.NewService(pool)
	practiceRouter := practice.New(pool, aiProvider, knowledgeSvc)
	interviewPrepRouter := interviewprep.New(pool, cfg, aiProvider, practiceRouter.Service, knowledgeSvc)
	qbankRouter := qbank.New(pool, cfg, aiProvider, practiceRouter.Service, knowledgeSvc)

	orgPolicy := orgpolicy.NewStore(pool, rdb)
	orgsHandler := orgs.NewHandler(cfg, pool, cache, secretsVault, jobsRegistry, orgPolicy)
	srsRouter := srs.New(pool)
	srsRouter.SetReviewHook(knowledgeSvc.RecordCardReview)

	srsRepo := srs.NewRepo(pool)
	srsRepo.OnReview = knowledgeSvc.RecordCardReview
	mistakesRepo := mistakes.NewRepo(pool)
	mistakesSvc := mistakes.NewService(mistakesRepo, pool, jobsRegistry, knowledgeSvc)
	mistakesRouter := mistakes.NewHandler(mistakesRepo, mistakesSvc)
	notificationsRouter := notifications.NewRouter(pool, jobsRegistry, notifications.DeliveryFrom(cfg))
	sessionsRouter.Service.SetNotifications(notificationsRouter.Service)
	pathsRouter := paths.New(pool, jobsRegistry, rewardsSvc, notificationsRouter.Service)

	presenceSvc := paths.NewPresenceService(pool, rdb, cfg.PresenceIDSecret)
	pathsRouter.SetGuestForgetter(presenceSvc)
	entriesRouter := entries.New(pool, aiProvider)
	capturesRouter := captures.New(pool, store, jobsRegistry, cfg.CaptureStorageQuotaBytes)
	interviewExpRouter := interviewexp.New(pool)

	wikiRouter := wiki.New(pool, coursesRepo)
	highlightsRouter := highlights.New(pool, aiProvider, jobsRegistry)
	focusWallRouter := focuswall.New(pool)
	pageVisitsRouter := pagevisits.New(pool)
	habitRouter := habit.New(pool)
	systemDesignRouter := systemdesign.New(pool, coursesRepo, aiProvider)
	tutorMemory := tutormemory.NewService(pool, jobsRegistry)
	systemDesignRouter.Service.SetMemory(tutorMemory)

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

	legalRouter := legal.New(pool)

	moderationRouter := moderation.New(pool, authzHandler.Service())

	privacyRouter := privacy.New(pool, cache, store, authHandler.VerifyStepUp)

	mcpConnectRouter := mcpconnect.New(cfg, pool, coursesRepo, coursesSvc, calendarRouter.Service, mistakesRepo, mistakesSvc, srsRepo, interviewPrepRouter.Service, qbankRouter.Service, authzHandler.Service(), featuresRouter.Service(), embedder, knowledgeSvc, ratelimit.New(rdb), rewardsSvc)

	gitlabRouter := gitlab.New(pool, cfg, secretsVault, jobsRegistry, notificationsRouter.Service, aiProvider, groupsSvc)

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

		Gitlab: gitlabRouter.Service(),

		Certificates: certificatesRouter.Service(),
	})

	wiki.SetPageUpdateHook(workspaceRouter.Service().RequestDocChange)

	gitlabRouter.Service().SetWorkItemLinker(workspaceRouter.Service())

	r.With(kitmw.MaxBody(clienterrors.MaxBodyBytes)).Post("/api/client-errors",
		clienterrors.NewHandler(opsalert.NewService(pool, notifications.NewService(pool, jobsRegistry, notifications.DeliveryFrom(cfg))), ratelimit.New(rdb)).Submit)

	r.Route("/api/auth", func(r chi.Router) {
		r.Use(apimiddleware.RateLimit(rdb, cfg.AuthRateLimitMax, cfg.AuthRateLimitWindow))
		r.With(kitmw.MaxBody(samlMaxBodyBytes)).Post("/sso/{slug}/acs", authHandler.HandleSAMLACS)

		r.Group(func(r chi.Router) {
			r.Use(kitmw.RequireJSON, kitmw.MaxBody(cfg.AuthMaxBodyBytes))

			captchaGate := captcha.Require(cfg.Captcha())
			r.With(captchaGate).Post("/register", authHandler.HandleRegister)
			r.With(captchaGate).Post("/login", authHandler.HandleLogin)
			r.Post("/mfa/verify", authHandler.HandleMFAVerify)
			r.Post("/mfa/enroll/begin", authHandler.HandleMFAEnrollBegin)
			r.Post("/mfa/enroll/finish", authHandler.HandleMFAEnrollFinish)

			csrf := kitmw.RequireCSRF(cfg.CookieSecret)
			r.With(csrf).Post("/refresh", authHandler.HandleRefresh)
			r.With(csrf).Post("/logout", authHandler.HandleLogout)

			r.Post("/verify-email", authHandler.HandleVerifyEmail)
			r.Post("/resend-verification", authHandler.HandleResendVerification)
			r.With(captchaGate).Post("/forgot-password", authHandler.HandleForgotPassword)
			r.Post("/reset-password", authHandler.HandleResetPassword)

			r.Get("/csrf-token", authHandler.HandleCSRFToken)

			r.With(apimiddleware.OptionalAuth(cfg, cache)).Get("/accounts/device", authHandler.HandleDeviceAccounts)
			r.Get("/google", authHandler.HandleOAuthRedirect("google"))
			r.Get("/google/callback", authHandler.HandleOAuthCallback("google"))
			r.Get("/github", authHandler.HandleOAuthRedirect("github"))
			r.Get("/github/callback", authHandler.HandleOAuthCallback("github"))
			r.Get("/linkedin", authHandler.HandleOAuthRedirect("linkedin"))
			r.Get("/linkedin/callback", authHandler.HandleOAuthCallback("linkedin"))
			r.Post("/social/exchange", authHandler.HandleSocialExchange)
			r.Get("/sso/start", authHandler.HandleSSOStart)
			r.Get("/sso/{slug}/login", authHandler.HandleSSOLogin)
			r.Get("/sso/{slug}/callback", authHandler.HandleSSOCallback)
			r.Get("/sso/{slug}/metadata", authHandler.HandleSAMLMetadata)

			r.Post("/webauthn/login/begin", authHandler.HandleWebAuthnLoginBegin)
			r.Post("/webauthn/login/finish", authHandler.HandleWebAuthnLoginFinish)
		})
	})

	assessmentHandler.RegisterPublicRoutes(r)

	profileHandler.RegisterPublicRoutes(r)

	calendarRouter.RegisterPublicRoutes(r)

	scimTokens := scim.NewTokens(pool)
	scimBaseURL := strings.TrimRight(cfg.FrontendURL, "/") + scim.Root
	scim.NewHandler(scim.NewService(pool, cache, authzHandler.Service().InvalidateUser, scimBaseURL), scimTokens, ratelimit.New(rdb)).RegisterRoutes(r)

	coursesRouter.RegisterPublicRoutes(r)

	pricingRouter.RegisterPublicRoutes(r)

	mcpConnectRouter.RegisterPublicRoutes(r)

	mcpconnect.NewPublic(presenceSvc, rdb).RegisterPublicRoutes(r)
	presence.NewHandler(presenceSvc).RegisterPublicRoutes(r, apimiddleware.OptionalAuth(cfg, cache))

	meetingsHandler.RegisterPublicRoutes(r, apimiddleware.OptionalAuth(cfg, cache))
	gitlabRouter.RegisterPublicRoutes(r, apimiddleware.OptionalAuth(cfg, cache))

	certificatesRouter.RegisterPublicRoutes(r)

	mentoringRouter.RegisterPublicRoutes(r)

	emaillog.NewWebhookHandler(emaillog.New(pool), cfg.BrevoWebhookSecret).RegisterPublicRoutes(r)

	notifications.NewUnsubscribeHandler(pool, cfg.DigestUnsubscribeSecret).RegisterPublicRoutes(r)

	payments.RegisterPublicRoutes(r, cfg)

	workspaceRouter.RegisterPublicRoutes(r)

	accessRequestsRouter.RegisterPublicRoutes(r)
	siteStatusRouter.RegisterPublicRoutes(r)

	pathsRouter.RegisterPublicRoutes(r)

	pathsRouter.RegisterOptionalAuthRoutes(r, apimiddleware.OptionalAuth(cfg, cache), authzHandler.Service())

	viewAsStore := impersonation.NewStore(pool, privacy.DeletionReason)
	requireAuth := apimiddleware.RequireAuth(cfg, cache, pool, viewAsStore)

	r.With(requireAuth).Get("/api/me", meHandler(r))

	r.Group(func(r chi.Router) {
		r.Use(requireAuth)
		r.Use(apimiddleware.RequireActiveOrg(pool))
		r.Use(apimiddleware.RequireOrgSecurity(orgPolicy, cache, pool))
		r.Use(kitmw.RequireCSRF(cfg.CookieSecret))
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

		r.Post("/api/auth/webauthn/register/begin", authHandler.HandleWebAuthnRegisterBegin)
		r.Post("/api/auth/webauthn/register/finish", authHandler.HandleWebAuthnRegisterFinish)
		r.Get("/api/auth/webauthn/credentials", authHandler.HandleWebAuthnCredentialsList)
		r.Patch("/api/auth/webauthn/credentials/{id}", authHandler.HandleWebAuthnCredentialRename)
		r.Delete("/api/auth/webauthn/credentials/{id}", authHandler.HandleWebAuthnCredentialDelete)

		r.Post("/api/user/onboarding", onboardingHandler.HandleSave)
		r.Get("/api/user/onboarding", onboardingHandler.HandleGet)

		groupsHandler.Mount(r, authzHandler.Service())

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("assessments"))
			assessmentHandler.RegisterRoutes(r, authzHandler.Service())
		})

		profileHandler.RegisterRoutes(r, authzHandler.Service())

		coursesRouter.RegisterRoutes(r)

		messagingRouter.RegisterRoutes(r)
		realtime.New(events, pool, limiter).RegisterRoutes(r)
		aidraft.New(aidraft.NewService(pool, aiProvider, assessment.NewExecutor(cfg)), authzHandler.Service(), limiter).RegisterRoutes(r)
		billingHandler.RegisterRoutes(r)
		subscriptionsHandler.RegisterRoutes(r)
		subscriptionsHandler.RegisterPlatformRoutes(r, apimiddleware.RequirePlatformRole(pool, apimiddleware.PlatformRoleSuperAdmin))
		experimentsHandler := experiments.NewHandler(experiments.New(pool, experiments.NewSink(cfg.PostHogAPIKey, cfg.CookieSecret)))
		experimentsHandler.RegisterRoutes(r)
		experimentsHandler.RegisterPlatformRoutes(r, apimiddleware.RequirePlatformRole(pool, apimiddleware.PlatformRoleSuperAdmin))
		billingHandler.RegisterPlatformRoutes(r, apimiddleware.RequirePlatformRole(pool, apimiddleware.PlatformRoleSuperAdmin))
		cohort.New(cohort.NewService(pool, notificationsRouter.Service), groupsSvc).RegisterRoutes(r)
		adaptive.New(adaptive.NewService(pool, coursesSvc)).RegisterRoutes(r, authzHandler.Service())
		discussions.New(pool, notificationsRouter.Service, authzHandler.Service(), limiter).RegisterRoutes(r)

		feedbackRouter.RegisterRoutes(r)

		ticketsRouter.RegisterRoutes(r)

		mentoringRouter.RegisterRoutes(r)

		couponsRouter.RegisterRoutes(r, authzHandler.Service())
		regionalPricing.RegisterRoutes(r, authzHandler.Service())
		codesim.NewService(pool).RegisterRoutes(r, authzHandler.Service())

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("practice_ai"))
			practiceRouter.RegisterRoutes(r, authzHandler.Service())

			r.Group(func(r chi.Router) {
				r.Use(featuresRouter.RequireFeature("interview_prep"))
				interviewPrepRouter.RegisterRoutes(r, authzHandler.Service())
			})
		})

		qbankRouter.RegisterRoutes(r, authzHandler.Service(), featuresRouter.RequireFeature("practice_ai"))

		orgsHandler.RegisterRoutes(r, authzHandler.Service())
		orgstorage.RegisterRoutes(r, storageLedger, authzHandler.Service())

		webhooks.New(pool, secretsVault).RegisterRoutes(r, authzHandler.Service())
		meetingsHandler.RegisterRoutes(r, authzHandler.Service())

		orgdata.NewHandler(orgdata.NewService(pool, labsPrivateStore, jobsRegistry)).RegisterRoutes(r, authzHandler.Service())

		scim.NewAdminHandler(scimTokens, scimBaseURL).RegisterRoutes(r, authzHandler.Service())

		orgreports.NewHandler(orgreports.NewService(pool), ratelimit.New(rdb)).RegisterRoutes(r, authzHandler.Service())

		assignments.NewHandler(assignments.NewService(pool), ratelimit.New(rdb)).RegisterRoutes(r, authzHandler.Service())

		srsRouter.RegisterRoutes(r, authzHandler.Service())

		mistakesRouter.RegisterRoutes(r, authzHandler.Service())

		pathsRouter.RegisterRoutes(r, authzHandler.Service())

		leetcode.New(pool, rdb).RegisterRoutes(r, authzHandler.Service())

		codingpractice.New(pool, rdb, coursesSvc, rewardsSvc, cfg).RegisterRoutes(r, authzHandler.Service())

		entriesRouter.RegisterRoutes(r, authzHandler.Service())

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("captures"))
			capturesRouter.RegisterRoutes(r, authzHandler.Service())
		})

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("interview_exp"))
			interviewExpRouter.RegisterRoutes(r, authzHandler.Service())
		})

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("wiki"))
			wikiRouter.RegisterRoutes(r, authzHandler.Service())
		})

		knowledgeSvc.RegisterDaysRoute(r, authzHandler.Service(), practice.PermUse)

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature(knowledge.FeatureKey))
			knowledgeSvc.RegisterRoutes(r, authzHandler.Service(), practice.PermUse)
			knowledgeSvc.RegisterPathRoutes(r, authzHandler.Service(), practice.PermUse)
		})

		tasksRouter.RegisterRoutes(r, authzHandler.Service())

		projectRouter.RegisterRoutes(r)

		activityRouter.RegisterRoutes(r)

		weeklyRecapRouter.RegisterRoutes(r, authzHandler.Service())

		learnHubHandler.RegisterRoutes(r)
		skillGapHandler.RegisterRoutes(r, authzHandler.Service())

		featuresRouter.RegisterRoutes(r)

		featuresRouter.RegisterOrgAdminRoutes(r, authzHandler.Service())
		featuresRouter.RegisterPlatformRoutes(r)

		entitlementsRouter.RegisterRoutes(r)
		entitlementsRouter.RegisterPlatformRoutes(r)

		pricingRouter.RegisterPlatformRoutes(r)

		whatsNewRouter.RegisterRoutes(r)
		whatsNewRouter.RegisterPlatformRoutes(r)

		accessRequestsRouter.RegisterPlatformRoutes(r)
		siteStatusRouter.RegisterPlatformRoutes(r)

		platformStaffRouter.RegisterPlatformRoutes(r)

		platformusers.NewRouter(pool, platformusers.New(pool, cache, cfg.EmailVerificationTTL)).RegisterPlatformRoutes(r)

		platformorgs.NewRouter(pool, platformorgs.New(pool, cache, authzHandler.Service().InvalidateUser)).RegisterPlatformRoutes(r)

		platformpayments.NewRouter(pool, platformpayments.New(pool,
			mentoringRouter.Service, platformpayments.RefundFunc(sessionsRouter.Service.RefundPack), mentoringRouter.Service,
			func(err error) bool { return errors.Is(err, mentoring.ErrNotReplayable) },
		)).RegisterPlatformRoutes(r)

		emaillog.NewRouter(pool, emaillog.New(pool)).RegisterPlatformRoutes(r)

		aiusage.NewRouter(pool, aiusage.NewService(pool)).RegisterPlatformRoutes(r)

		auditapi.New(pool).RegisterPlatformRoutes(r)

		platformoverview.New(pool).RegisterPlatformRoutes(r)

		authzHandler.RegisterRoutes(r)
		r.With(featuresRouter.RequireFeature("role_switch")).Get("/api/me/roles", authzHandler.HandleGetMyRoles)
		r.With(featuresRouter.RequireFeature("role_switch")).Put("/api/me/active-role", authzHandler.HandleSetActiveRole)

		useroverview.New(pool, authzHandler.Service(), coursesRepo).RegisterRoutes(r)

		jobsHandler := jobs.NewHTTPHandler(pool, rdb, cfg, jobsRegistry)
		jobsHandler.RegisterRoutes(r, authzHandler.Service())
		opsalert.NewHTTPHandler(pool, opsalert.NewService(pool, notifications.NewService(pool, jobsRegistry, notifications.DeliveryFrom(cfg)))).RegisterRoutes(r)

		rewardsHandler.RegisterRoutes(r)

		highlightsRouter.RegisterRoutes(r, authzHandler.Service())

		focusWallRouter.RegisterRoutes(r)

		pageVisitsRouter.RegisterRoutes(r)

		habitRouter.RegisterRoutes(r)

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("system_design"))
			systemDesignRouter.RegisterRoutes(r, authzHandler.Service())
		})

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("certificates"))
			certificatesRouter.RegisterRoutes(r, authzHandler.Service())
		})

		labsHandler := labs.New(pool, rdb, cfg.LabTokenSecret, "mindforge-labproxy", cfg.PistonURL, cfg.PistonTimeout, cfg.LabSnippetDailyLimit, cfg.LabsFreePoolMaxConcurrent, coursesSvc, labsRuntime, gitlabRouter.Service(), notificationsRouter.Service, entitlementsRouter.Service, aiProvider, labsPrivateStore, cfg.LabsGradeTimeout)
		labsHandler.RegisterRoutes(r, authzHandler.Service())
		labsHandler.RegisterAdminRoutes(r, authzHandler.Service())
		labsHandler.RegisterPlatformRoutes(r, cfg.LabsHostMonthlyCostPaise, cfg.LabsFreePoolMaxConcurrent)

		labAuthorHandler := labauthor.New(pool, rdb, aiProvider, cfg)
		labAuthorHandler.RegisterRoutes(r, authzHandler.Service(), pool)

		libraryRouter := library.New(pool, coursesRepo, labsHandler.Repo(), labsHandler.Service(), assessment.NewRepo(pool))
		libraryRouter.RegisterRoutes(r, authzHandler.Service())

		labBuildSvc := labbuild.New(pool, rdb, labsRuntime, labsPrivateStore, labsHandler.Service(), libraryRouter.Service(),
			labAuthorHandler.Service(), jobsRegistry,
			labbuild.NewConfig(cfg))
		labbuild.NewHandler(labBuildSvc).RegisterRoutes(r, authzHandler.Service())

		contentrelease.NewHandler(contentVerifier.Service(), contentVerifier, rdb).
			RegisterRoutes(r, authzHandler.Service(), pool)

		calendarRouter.RegisterRoutes(r)
		timeline.New(pool, calendarRouter.Service, knowledgeSvc).RegisterRoutes(r)

		sessionsRouter.RegisterRoutes(r, authzHandler.Service())
		tutor.NewHandler(tutor.NewService(pool, sessionsRouter.Service)).RegisterRoutes(r, authzHandler.Service())

		revisionPlanRouter.RegisterRoutes(r)

		mcpConnectRouter.RegisterRoutes(r)

		r.Group(func(r chi.Router) {
			r.Use(featuresRouter.RequireFeature("gitlab_integration"))
			gitlabRouter.RegisterRoutes(r, authzHandler.Service())
			workspaceRouter.RegisterGroupProjectRoutes(r, authzHandler.Service())
		})

		workspaceRouter.RegisterRoutes(r, authzHandler.Service())

		notificationsRouter.RegisterRoutes(r)

		legalRouter.RegisterRoutes(r)

		privacyRouter.RegisterRoutes(r)
		tutorMemory.RegisterRoutes(r)

		moderationRouter.RegisterRoutes(r)
	})

	return r
}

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
