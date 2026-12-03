package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/mindforge/backend/db"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/aiusage"
	"github.com/mindforge/backend/internal/api"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/captures"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
	idb "github.com/mindforge/backend/internal/db"
	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/jobs/handlers"
	"github.com/mindforge/backend/internal/orgdata"
	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labbuild"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/leetcode"
	"github.com/mindforge/backend/internal/mailer"
	"github.com/mindforge/backend/internal/mentoring"
	"github.com/mindforge/backend/internal/metrics"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/nayanjaiswal1/kit/secrets"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/storage"
	"github.com/mindforge/backend/internal/workspace"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load .env in development; silently skip if the file is absent (production).
	_ = godotenv.Load()

	cfg := config.Load()

	// ─── Database ────────────────────────────────────────────────────────────
	ctx := context.Background()
	pool, err := idb.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		fatal("failed to connect to database", err)
	}
	defer pool.Close()
	slog.Info("database connected")

	if err := db.RunMigrations(ctx, pool); err != nil {
		fatal("migrations failed", err)
	}
	slog.Info("migrations up to date")

	// `server migrate`: the backend pod's migrate initContainer applies schema changes before the pod serves traffic.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return
	}
	if len(os.Args) > 1 {
		if handled, err := runErasureCmd(ctx, os.Args[1], pool, cfg); handled {
			if err != nil {
				fatal("erasure command failed", err)
			}
			return
		}
	}
	metrics.RegisterBackupAge(pool)

	if cfg.ShouldSeedDev() {
		if err := db.SeedDev(ctx, pool); err != nil {
			slog.Warn("dev seed failed (non-fatal)", "error", err)
		} else {
			slog.Info("dev seed applied")
		}
	}

	// ─── Redis ───────────────────────────────────────────────────────────────
	// REDIS_URL is a full URL (redis://host:port/db, or rediss:// for TLS), so it
	// must be parsed into Options — passing it as Addr (host:port) fails with
	// "too many colons in address".
	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		fatal("invalid REDIS_URL", err)
	}
	rdb := redis.NewClient(redisOpts)
	rdb.AddHook(metrics.RedisHook{})
	if err := rdb.Ping(ctx).Err(); err != nil {
		fatal("failed to connect to redis", err)
	}
	defer rdb.Close()
	slog.Info("redis connected")

	cache := session.NewCache(rdb, pool)

	// ─── Storage (MinIO) ──────────────────────────────────────────────────────
	storageClient, err := storage.NewMinioClient(cfg)
	if err != nil {
		fatal("minio: init failed", err)
	}
	if err := storageClient.EnsureBucket(ctx); err != nil {
		fatal("minio: ensure bucket failed", err)
	}
	slog.Info("minio storage ready")

	// Private bundle store (docs/debug-labs.md §B5): lab-kind workspace/
	// grader bundles never go through storageClient above — that bucket is
	// deliberately public-read for browser-served assets, and a grader
	// bundle contains hidden tests + reference fixes that must never be
	// reachable by URL. See storage.PrivateStore / PrivateMinioClient.
	privateStore, err := storage.NewPrivateMinioClient(cfg)
	if err != nil {
		fatal("minio: private client init failed", err)
	}
	if err := privateStore.EnsureBucket(ctx); err != nil {
		fatal("minio: ensure private bucket failed", err)
	}
	slog.Info("minio private bundle storage ready")

	// ─── AI Provider ─────────────────────────────────────────────────────────
	aiPrices, err := aiusage.ParsePrices(cfg.LLMPrices, aiusage.Price{Input: cfg.LLMCostInputPerMTok, Output: cfg.LLMCostOutputPerMTok})
	if err != nil {
		fatal("ai: invalid LLM_PRICES", err)
	}
	aiUsage := aiusage.NewRecorder(pool, aiPrices, nil) // budget alerts are wired once opsalert exists, below
	// Usage wraps the quota so a call the quota rejects is still recorded as a quota hit.
	aiProvider := ai.LLMProvider(ai.NewUsageProvider(ai.NewQuotaProvider(
		ai.NewProvider(cfg.LLMProvider, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMBaseURL),
		ratelimit.New(rdb), cfg.LLMUserMaxPerHour, cfg.LLMUserMaxPerDay), aiUsage, cfg.LLMProvider, cfg.LLMModel))
	slog.Info("ai provider configured", "provider", cfg.LLMProvider, "available", aiProvider.Available())
	embedder := ai.NewEmbedder(cfg.EmbedBaseURL, cfg.EmbedAPIKey, cfg.EmbedModel, cfg.EmbedDims)
	slog.Info("embedder configured", "enabled", embedder != nil, "model", cfg.EmbedModel)

	// ─── Lab Sandbox Runtime ───────────────────────────────────────────────────
	// Built once and shared by the labs HTTP handler (api.NewRouter) and the
	// reaper job handlers below, so a Kubernetes deploy constructs exactly one
	// in-cluster client rather than one per consumer.
	//
	labsImageProfiles, err := labs.ResolveImageProfiles(cfg.LabsImageProfiles, cfg.LabsNestedDockerRuntime, cfg.LabsNestedDockerRuntimeClass)
	if err != nil {
		fatal("labs: invalid LABS_IMAGE_PROFILES", err)
	}

	labs.SetCleanRoomMaxConcurrent(cfg.LabsCleanRoomMaxConcurrent)
	var labsRuntime labs.ContainerRuntime
	switch cfg.LabsRuntime {
	case "kubernetes":
		labsRuntime, err = labs.NewKubernetesContainerService(cfg.LabsK8sNamespace, labsImageProfiles, cfg.LabsImageRegistry,
			labs.RequestPct{CPU: cfg.LabsValidationCPURequestPct, Memory: cfg.LabsValidationMemoryRequestPct},
			labs.RequestPct{CPU: cfg.LabsSessionCPURequestPct, Memory: 100}, cfg.LabsPodUnschedulableGrace, cfg.LabsSessionUnschedulableGrace)
		if err != nil {
			fatal("labs: kubernetes runtime init failed", err)
		}
		slog.Info("labs: kubernetes runtime ready", "namespace", cfg.LabsK8sNamespace, "image_registry", cfg.LabsImageRegistry)
	default:
		if cfg.LabsAgentURL != "" {
			// Production: the Docker socket lives on a separate lab host behind
			// the mTLS lab agent; this process never talks to a Docker daemon.
			agent, agentErr := labs.NewAgentClient(labs.AgentClientConfig{
				URL: cfg.LabsAgentURL, CAFile: cfg.LabsAgentCAFile, CertFile: cfg.LabsAgentCertFile, KeyFile: cfg.LabsAgentKeyFile,
			}, labsImageProfiles)
			if agentErr != nil {
				fatal("labs: lab agent init failed", agentErr)
			}
			labsRuntime = agent
			slog.Info("labs: lab agent runtime ready", "url", cfg.LabsAgentURL)
			break
		}
		dockerRuntime := labs.NewDockerContainerService(labsImageProfiles)
		dockerRuntime.SetHardening(
			labs.RuntimeLimits{PidsLimit: cfg.LabsPidsLimit, StorageQuota: cfg.LabsStorageQuotaEnabled},
			labs.NetworkPolicy{PerSession: cfg.LabsNetworkPerSession, Internal: cfg.LabsNetworkInternal, ProxyContainer: cfg.LabsProxyContainer})
		labsRuntime = dockerRuntime
		slog.Info("labs: docker runtime ready")
	}
	if len(labsImageProfiles) > 0 {
		slog.Info("labs: image profiles enabled", "images", cfg.LabsImageProfiles)
	}

	// Fatal rather than "log and carry on": an operator who typo'd an override
	// they set to stop warming a misbehaving image must not be left believing
	// it took effect while the planner keeps warming it.
	labsWarmPoolOverrides, err := labs.ParseWarmPoolOverrides(cfg.LabsWarmPoolOverrides)
	if err != nil {
		fatal("labs: invalid LABS_WARM_POOL_OVERRIDES", err)
	}
	if len(labsWarmPoolOverrides) > 0 {
		slog.Info("labs: warm pool overrides active", "overrides", cfg.LabsWarmPoolOverrides)
	}

	// ─── Instance ID ─────────────────────────────────────────────────────────
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		h, err := os.Hostname()
		if err != nil {
			instanceID = "unknown"
		} else {
			instanceID = h
		}
	}

	// ─── Rewards ──────────────────────────────────────────────────────────────
	rewardsSvc := rewards.NewServiceFromPool(pool, rdb)
	go rewardsSvc.WarmLeaderboards(ctx)

	// ─── Job Management System ────────────────────────────────────────────────
	assessmentRepo := assessment.NewRepo(pool)
	// A standalone courses.Service instance for the eval worker — it holds no
	// in-process state beyond shared pointers (pool, store, ai, rewards), so
	// constructing it separately from api.NewRouter's own instance is safe.
	coursesSvcForJobs := courses.NewService(courses.NewRepo(pool), storageClient, aiProvider, cfg, rewardsSvc, nil)

	jobsRegistry := jobs.NewRegistry()

	// A standalone assessment.Handler for the expire-attempts reaper — like
	// coursesSvcForJobs above, constructed separately from api.NewRouter's own
	// instance since it holds no in-process state beyond shared pointers. It has
	// no groups.Service: the reaper never scopes by group.
	assessmentHandlerForJobs := assessment.New(pool, cfg, jobsRegistry, rewardsSvc, coursesSvcForJobs, nil, labsRuntime)

	// A standalone secrets.Vault + gitlab.Service for the token-refresh job —
	// like assessmentHandlerForJobs above, built separately from
	// api.NewRouter's own instance since a Vault holds no state beyond its
	// derived AES key, so constructing a second one here is safe as long as
	// both derive from the same cfg.EncryptionKey.
	gitlabVault, err := secrets.New(cfg.EncryptionKey, cfg.EncryptionKeyPrevious)
	if err != nil {
		fatal("gitlab: secrets vault init failed", err)
	}
	// A standalone notifications.Service for the same reason — it holds no
	// state beyond shared pointers (pool, jobsRegistry), so a second instance
	// alongside api.NewRouter's own is safe. gitlab.ingest_event (registered
	// below) is the job that needs it: Batch 5's checkpoint/peer-review
	// notifications fire from inside webhook ingest, which runs here.
	notificationsSvcForJobs := notifications.NewService(pool, jobsRegistry)
	gitlabSvcForJobs := gitlab.NewService(pool, cfg, gitlabVault, jobsRegistry, notificationsSvcForJobs, aiProvider)

	// A standalone workspace.Service for the daily purge job, the two Phase 3
	// reminder jobs, and Phase 4's inactivity_sweep/manager_digest/gitlab_sync
	// jobs below — Notif and (Phase 4) Gitlab/Jobs are wired in, but
	// Perms/Invites/AI/Limiter/Calendar stay nil since none of these jobs'
	// code paths touch them (those live on the request-path Service built in
	// internal/api/router.go instead). gitlabSvcForJobs is the same instance
	// HandlerGitlabIngestEvent runs webhook dispatch through, so wiring the
	// WorkItemLinker here — not only on the request-path gitlabRouter.Service()
	// in router.go — is what actually makes ticket-key linking fire in
	// production (webhook ingest always runs as a background job).
	// AI is wired here too (Phase 5's workspace.ai_weekly_summary_project job
	// is the one workspace job that spends an AI call) — Limiter/Perms/
	// Certificates stay unset since no job path uses them (the manager-
	// triggered rate limit and certificate issuance are both request-path
	// only, contract-phase5.md's own split between the HTTP and cron paths).
	workspaceSvcForJobs := workspace.NewService(workspace.Deps{Pool: pool, Cfg: cfg, Notif: notificationsSvcForJobs, AI: aiProvider, Gitlab: gitlabSvcForJobs, Jobs: jobsRegistry})
	gitlabSvcForJobs.SetWorkItemLinker(workspaceSvcForJobs)

	jobsRegistry.Register(handlers.HandlerEvalSubjective, handlers.NewEvalHandler(assessmentRepo, aiProvider, cfg, pool, rewardsSvc, coursesSvcForJobs))
	// Fires once, exactly when an eval.subjective job permanently dies, instead
	// of a separate cron job polling for the same condition after the fact —
	// see Registry.OnDead / DeadLetterHook.
	jobsRegistry.OnDead(handlers.HandlerEvalSubjective, handlers.NewEvalDeadHook(pool))
	mailer.SetLogoURL(cfg.FrontendURL)
	var emailSender mailer.Sender
	if cfg.BrevoAPIKey != "" {
		emailSender = mailer.NewBrevoAPISender(cfg.BrevoAPIKey, cfg.EmailFrom, cfg.EmailFromName)
	} else {
		emailSender = mailer.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.EmailFrom)
	}
	jobsRegistry.Register(handlers.HandlerEmailSend, handlers.NewEmailHandler(cfg, emailSender, pool, rdb))
	// A dead email.send job otherwise leaves only last_error on the jobs row;
	// the hook turns it into a structured, alertable log line.
	jobsRegistry.OnDead(handlers.HandlerEmailSend, handlers.NewEmailDeadHook(pool))
	jobsRegistry.Register(handlers.HandlerBulkInvite, handlers.NewInviteHandler(pool, cfg))
	jobsRegistry.OnDead(handlers.HandlerBulkInvite, handlers.NewInviteDeadHook(pool))
	jobsRegistry.Register(handlers.HandlerLLM, handlers.NewLLMHandler(pool, aiProvider, cfg))
	jobsRegistry.OnDead(handlers.HandlerLLM, handlers.NewRoadmapDeadHook(pool))
	jobsRegistry.Register(handlers.HandlerRoadmapStaleSweep, handlers.NewRoadmapStaleSweepHandler(pool))
	jobsRegistry.Register(handlers.HandlerPathReminder, handlers.NewPathReminderHandler(pool, notificationsSvcForJobs, cfg))
	jobsRegistry.Register(handlers.HandlerAssignmentReminder, handlers.NewAssignmentReminderHandler(pool, notificationsSvcForJobs))
	jobsRegistry.Register(handlers.HandlerAnalytics, handlers.NewAnalyticsHandler(pool))
	jobsRegistry.Register(handlers.HandlerRetentionPurge, handlers.NewRetentionPurgeHandler(pool, cfg))
	handlers.RegisterLeetcodeSync(jobsRegistry, pool, leetcode.NewService(pool))
	jobsRegistry.Register(handlers.HandlerPresenceRollup, handlers.NewPresenceRollupHandler(paths.NewPresenceService(pool, rdb, cfg.PresenceIDSecret)))
	// ReconcilePayments only reads through the repo, so the other deps stay nil.
	jobsRegistry.Register(handlers.HandlerPaymentReconcile, handlers.NewPaymentReconcileHandler(
		mentoring.NewService(mentoring.NewRepo(pool), nil, nil, nil, nil, nil, cfg),
		time.Duration(cfg.PaymentReconcileStaleMinutes)*time.Minute))
	jobsRegistry.Register(handlers.HandlerLabExpire, handlers.NewLabExpireHandler(pool, rdb, labsRuntime, notificationsSvcForJobs))
	jobsRegistry.Register(handlers.HandlerLabMonitorResources, handlers.NewLabMonitorHandler(pool, rdb, labsRuntime))
	jobsRegistry.Register(handlers.HandlerLabCleanup, handlers.NewLabCleanupHandler(pool, labsRuntime))
	jobsRegistry.Register(orgdata.HandlerExport, orgdata.NewExportHandler(pool, privateStore))
	jobsRegistry.SetResumable(orgdata.HandlerExport)
	jobsRegistry.OnDead(orgdata.HandlerExport, orgdata.MarkFailedHook(pool))
	jobsRegistry.Register(orgdata.HandlerHousekeeping, orgdata.NewHousekeepingHandler(pool, privateStore))
	jobsRegistry.Register(handlers.HandlerLabBundleGC, handlers.NewLabBundleGCHandler(pool, privateStore))
	// Lab-authoring build pipeline (internal/labbuild): render + verify a recipe's
	// variants in validation sandboxes, GC old builds. The
	// labs.Service here is only used for clean-room grading; library is unused
	// (worker-side publishing never places a lab).
	labBuildSvc := labbuild.New(pool, rdb, labsRuntime, privateStore,
		labs.NewService(labs.NewRepo(pool), labsRuntime, rdb, pool, nil, nil, nil, nil, nil, "", nil, privateStore),
		nil, labauthor.NewService(labauthor.NewRepo(pool), nil), jobsRegistry,
		labbuild.NewConfig(cfg))
	labBuildSvc.RegisterJobs(jobsRegistry)
	jobsRegistry.Register(handlers.HandlerLabWarmPool, handlers.NewLabWarmPoolHandler(pool, labsRuntime, cfg.LabsWarmPoolGlobalMax, labsWarmPoolOverrides))
	jobsRegistry.Register(handlers.HandlerAssessmentExpire, handlers.NewAssessmentExpireHandler(assessmentHandlerForJobs))
	jobsRegistry.Register(handlers.HandlerMentorEscalate, handlers.NewMentorEscalationHandler(pool, cfg))
	jobsRegistry.Register(handlers.HandlerCalendarReminder, handlers.NewCalendarReminderHandler(pool, cfg))
	jobsRegistry.Register(handlers.HandlerGroupImport, handlers.NewGroupImportHandler(pool, cfg))
	jobsRegistry.Register(handlers.HandlerGitlabTokenRefresh, handlers.NewGitlabTokenRefreshHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabProvisionTeam, handlers.NewGitlabProvisionTeamHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabSyncMembers, handlers.NewGitlabSyncMembersHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabIngestEvent, handlers.NewGitlabIngestEventHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabCommitStats, handlers.NewGitlabCommitStatsHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabPollSync, handlers.NewGitlabPollSyncHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabDeadlineSnapshot, handlers.NewGitlabDeadlineSnapshotHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabTemplateSync, handlers.NewGitlabTemplateSyncHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabOriginalityScan, handlers.NewGitlabOriginalityScanHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabHandoff, handlers.NewGitlabHandoffHandler(gitlabSvcForJobs))
	jobsRegistry.Register(handlers.HandlerGitlabAIReviewMR, handlers.NewGitlabAIReviewMRHandler(gitlabSvcForJobs))
	opsAlertSvc := opsalert.NewService(pool, notificationsSvcForJobs)
	aiUsage.SetAlerts(opsAlertSvc)
	jobsRegistry.OnAnyDead(opsAlertSvc.OnJobDead)
	jobsRegistry.Register(handlers.HandlerOpsHealth, handlers.NewOpsHealthHandler(pool, cfg, opsAlertSvc))
	jobsRegistry.Register(handlers.HandlerOpsDigest, handlers.NewOpsDigestHandler(pool, opsAlertSvc))
	jobsRegistry.Register(handlers.HandlerDigestNightly, handlers.NewDigestNightlyHandler(pool))
	jobsRegistry.Register(handlers.HandlerDigestUser, handlers.NewDigestUserHandler(pool, aiProvider, cfg, jobsRegistry))
	jobsRegistry.Register(handlers.HandlerSRSDailyFanout, handlers.NewSRSDailyFanoutHandler(pool))
	jobsRegistry.Register(handlers.HandlerSRSDailyUser, handlers.NewSRSDailyUserHandler(pool, aiProvider, cfg))
	jobsRegistry.Register(handlers.HandlerWeeklyRecap, handlers.NewWeeklyRecapHandler(pool))
	jobsRegistry.Register(handlers.HandlerWeeklyRecapUser, handlers.NewWeeklyRecapUserHandler(pool, cfg, jobsRegistry))
	// Knowledge Captures — extract + AI-structure a screenshot/PDF/link into
	// a journal note or SRS flashcard candidate (internal/captures).
	jobsRegistry.Register(handlers.HandlerCapturesProcess, handlers.NewCapturesProcessHandler(captures.NewProcessor(pool, storageClient, aiProvider, cfg)))
	// Project Workspace (internal/workspace) Phase 1.
	jobsRegistry.Register(handlers.HandlerWorkspaceProjectInviteEmail, handlers.NewWorkspaceInviteEmailHandler(pool, cfg))
	jobsRegistry.Register(handlers.HandlerWorkspacePurge, handlers.NewWorkspacePurgeHandler(workspaceSvcForJobs))
	// Project Workspace Phase 3 (contract-phase3.md's Jobs section).
	jobsRegistry.Register(handlers.HandlerWorkspaceBriefReminder, handlers.NewWorkspaceBriefReminderHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceDocReviewReminder, handlers.NewWorkspaceDocReviewReminderHandler(workspaceSvcForJobs))
	// Project Workspace Phase 4 (contract-phase4.md's Jobs sections).
	jobsRegistry.Register(handlers.HandlerWorkspaceGitlabSync, handlers.NewWorkspaceGitlabSyncHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceInactivitySweep, handlers.NewWorkspaceInactivitySweepHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceManagerDigest, handlers.NewWorkspaceManagerDigestHandler(workspaceSvcForJobs))
	// Project Workspace Phase 5 (contract-phase5.md's Jobs section).
	jobsRegistry.Register(handlers.HandlerWorkspaceAIWeeklySummary, handlers.NewWorkspaceAIWeeklySummaryHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceAIWeeklySummaryProject, handlers.NewWorkspaceAIWeeklySummaryProjectHandler(workspaceSvcForJobs))

	jobsRegistry.Register(handlers.HandlerKnowledgeBackfill, handlers.NewKnowledgeBackfillHandler(pool))
	// One-time: the fixed idempotency key makes this a no-op on every later boot.
	backfillKey, backfillTimeoutMS := handlers.KnowledgeBackfillIdemKey, 30*60*1000
	if _, err := jobs.Enqueue(ctx, pool, jobsRegistry, jobs.EnqueueParams{
		Handler: handlers.HandlerKnowledgeBackfill, Priority: jobs.PriorityBackground, IdempotencyKey: &backfillKey,
		TimeoutMS: &backfillTimeoutMS,
	}); err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		fatal("enqueue knowledge backfill", err)
	}

	jobsRegistry.Register(handlers.HandlerKnowledgePatterns, handlers.NewKnowledgePatternsHandler(pool))
	jobsRegistry.Register(handlers.HandlerMistakeLabelsBackfill, handlers.NewMistakeLabelsBackfillHandler(pool))
	labelsKey := handlers.MistakeLabelsBackfillIdemKey
	if _, err := jobs.Enqueue(ctx, pool, jobsRegistry, jobs.EnqueueParams{
		Handler: handlers.HandlerMistakeLabelsBackfill, Priority: jobs.PriorityBackground, IdempotencyKey: &labelsKey,
		TimeoutMS: &backfillTimeoutMS,
	}); err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		fatal("enqueue mistake labels backfill", err)
	}

	cronDefs := cronJobs()

	workerCtx, workerCancel := context.WithCancel(ctx)
	defer workerCancel()

	workerPool := jobs.NewWorkerPool(pool, rdb, jobsRegistry, cfg, instanceID)
	scheduler := jobs.NewScheduler(pool, rdb, cfg, jobsRegistry, instanceID, cronDefs)

	workersDone := make(chan struct{})
	go func() {
		defer close(workersDone)
		workerPool.Start(workerCtx)
	}()
	go scheduler.Start(workerCtx)

	// Tenant bundle verification: a DB-backed queue, so the worker loop runs in
	// every replica and stops with the other workers on shutdown.
	contentVerifier := contentrelease.NewVerifier(contentrelease.New(pool, privateStore).WithNotifier(notificationsSvcForJobs), labsRuntime, verify.QueueOptions{})
	verifierDone := make(chan struct{})
	go func() {
		defer close(verifierDone)
		contentVerifier.Run(workerCtx)
	}()

	// ─── Router ──────────────────────────────────────────────────────────────
	router := api.NewRouter(cfg, pool, cache, rdb, storageClient, aiProvider, embedder, jobsRegistry, rewardsSvc, labsRuntime, privateStore, contentVerifier)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
		// ReadHeaderTimeout, not ReadTimeout: net/http's ReadTimeout leaves a
		// read deadline on the connection, so its background disconnect-watcher
		// fails at that deadline and cancels r.Context() mid-handler. That
		// aborted every request running past 15s (a lab Check) with
		// "context canceled", even though the client was still waiting.
		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout,
		// No WriteTimeout: it's a hard deadline on the whole response, which
		// kills long-lived SSE streams (labs.Service.WaitForReadiness) after
		// 30s even when the client is still legitimately waiting — every
		// handler that can run long already bounds itself via request context
		// (see ProvisionTimeoutSeconds).
		IdleTimeout: 60 * time.Second,
	}

	// ─── Graceful shutdown ────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		slog.Info("server starting", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fatal("server error", err)
		}
	}()

	<-quit
	slog.Info("shutdown signal received, draining connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fatal("graceful shutdown failed", err)
	}
	// Stop claiming verification jobs; running ones are failed and can be re-queued.
	workerCancel()
	deadline := time.After(10 * time.Second)
	for _, done := range []<-chan struct{}{verifierDone, workersDone} {
		select {
		case <-done:
		case <-deadline:
			slog.Warn("background workers did not stop in time; unfinished jobs will be reclaimed")
			deadline = time.After(0)
		}
	}

	slog.Info("server stopped cleanly")
}

func cronJobs() []jobs.CronJobDef {
	return []jobs.CronJobDef{
		// Due flashcards ride along in the digest.nightly email (internal/digest);
		// there is no separate review-reminder cron entry.
		{Handler: handlers.HandlerAnalytics, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		// Job-system health checks and the daily dead-job digest (internal/opsalert).
		{Handler: handlers.HandlerOpsHealth, Schedule: "*/5 * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 30000},
		{Handler: handlers.HandlerOpsDigest, Schedule: "0 8 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerRetentionPurge, Schedule: "15 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		// Community stats of public pages: unique visitors per day/month, learner snapshot, guest-row retention.
		{Handler: handlers.HandlerPresenceRollup, Schedule: "5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		// LeetCode auto-sync: one leetcode.sync_user job per account not synced in 6h (handlers.LeetcodeSyncHandler).
		{Handler: handlers.HandlerLeetcodeSync, Schedule: "20 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerPaymentReconcile, Schedule: "*/15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerLabExpire, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 30000},
		{Handler: handlers.HandlerLabMonitorResources, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 55000},
		{Handler: handlers.HandlerLabCleanup, Schedule: "*/10 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		// Expires old org data exports and applies each org's history retention.
		{Handler: orgdata.HandlerHousekeeping, Schedule: "45 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerLabBundleGC, Schedule: "30 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Fail stuck in-flight builds (no live render/verify job), then delete
		// failed/superseded unpublished builds after 30 days. Hourly so a stuck
		// build is reported within the hour. (Platform recipes are verified in CI
		// and imported on deploy: `coursegen blocks import`, no cron.)
		{Handler: handlers.HandlerLabBuildGC, Schedule: "45 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// TimeoutMS must clear labs.ProvisionTimeoutSeconds (180s): converge's
		// scale-up goroutines give each warm start that same budget a cold-
		// started session gets (a slow image pull or setup_script — e.g. a
		// web-app lab's dev-server cold start — can legitimately need most of
		// it), and Tick's wg.Wait() blocks the whole job until every
		// outstanding goroutine returns. A shorter job timeout than that
		// budget doesn't stop the goroutine (Go has no forced-cancel), but it
		// does make the scheduler log every slow-but-successful warm attempt
		// as a job timeout and can trigger an overlapping next-minute tick.
		// (Nested-Docker images are excluded from the warm pool entirely —
		// ImageProfile.SkipPreWarm — so they are not what this margin is for.)
		{Handler: handlers.HandlerLabWarmPool, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 210000},
		{Handler: handlers.HandlerAssessmentExpire, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 60000},
		{Handler: handlers.HandlerMentorEscalate, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerCalendarReminder, Schedule: "*/5 * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 60000},
		{Handler: handlers.HandlerGitlabTokenRefresh, Schedule: "*/15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		// provision_team is triggered by assignment-publish/team-create, not
		// cron — no entry here for it. sync_members' 30-min sweep is the
		// self-healing reconciliation pass for any roster change a per-team
		// enqueue somehow missed.
		{Handler: handlers.HandlerGitlabSyncMembers, Schedule: "*/30 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// ingest_event is triggered per webhook delivery, not cron — no entry
		// here for it. poll_sync is the self-healing pull for webhook_mode='poll'
		// installs or any team whose hook has gone silent.
		{Handler: handlers.HandlerGitlabPollSync, Schedule: "*/10 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 180000},
		// deadline_snapshot is the only Batch 6 job on a cron: past-due
		// checkpoints need to get their HEAD snapshot without a human
		// triggering it. template_sync/originality_scan/handoff are all
		// instructor/student-triggered actions — no cron entry for them.
		{Handler: handlers.HandlerGitlabDeadlineSnapshot, Schedule: "*/5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Hourly, not a fixed daily time: digestSendHourLocal (handlers/
		// digest_nightly.go) is evaluated per-user against their own
		// timezone, so an hourly tick is what actually gives every
		// timezone its own local 21:00 from one cron entry.
		{Handler: handlers.HandlerDigestNightly, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Hourly for the same reason: srsDailyHourLocal is checked per user.
		{Handler: handlers.HandlerSRSDailyFanout, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Weekly recap fan-out: Sunday 09:00 UTC for everyone (no per-user local
		// hour - see handlers/weekly_recap.go).
		{Handler: handlers.HandlerWeeklyRecap, Schedule: "0 9 * * 0", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		// Project Workspace daily purge (contract-phase1.md Jobs section):
		// expire invited-but-unresolved interests, then delete/scrub stale
		// ones (02 §4.7). project_invite_email has no cron entry — it's
		// enqueued per accept, not scheduled.
		{Handler: handlers.HandlerWorkspacePurge, Schedule: "0 4 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Project Workspace Phase 3 reminders (contract-phase3.md's Jobs
		// section): both hourly, offset from the top of the hour so they don't
		// stack with the digest/analytics jobs also on "0 * * * *".
		{Handler: handlers.HandlerWorkspaceBriefReminder, Schedule: "15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		{Handler: handlers.HandlerWorkspaceDocReviewReminder, Schedule: "30 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Project Workspace Phase 4 (contract-phase4.md's Jobs sections).
		// gitlab_sync has no cron entry — it's enqueued per pending reviewer
		// sync failure (service_gitlab.go), not scheduled.
		{Handler: handlers.HandlerWorkspaceInactivitySweep, Schedule: "0 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		{Handler: handlers.HandlerWorkspaceManagerDigest, Schedule: "0 8 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		// Project Workspace Phase 5 (contract-phase5.md's Jobs section):
		// Monday 06:00 fan-out, one per-project job per active project.
		// ai_weekly_summary_project has no cron entry of its own — it's
		// enqueued per project by the fan-out above, not scheduled directly.
		{Handler: handlers.HandlerWorkspaceAIWeeklySummary, Schedule: "0 6 * * 1", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Monday 03:00 UTC: weekly learning patterns snapshot (recurring errors, repeat misses, idle subjects).
		{Handler: handlers.HandlerKnowledgePatterns, Schedule: "0 3 * * 1", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		// Backstop for roadmaps left in "generating" by a lost generation job.
		{Handler: handlers.HandlerRoadmapStaleSweep, Schedule: "*/5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		// Hourly: each user's remind_time hour is matched against their own timezone.
		{Handler: handlers.HandlerPathReminder, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		// Hourly: due-soon and overdue notices for course/path assignments (deduped per learner, so a re-run sends none twice).
		{Handler: handlers.HandlerAssignmentReminder, Schedule: "15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
	}
}

func fatal(msg string, err error) {
	slog.Error(msg, "error", err)
	os.Exit(1)
}
