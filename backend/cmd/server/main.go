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

	"github.com/mindforge/backend/internal/adaptive"
	"github.com/mindforge/backend/internal/aiusage"
	"github.com/mindforge/backend/internal/api"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/captures"
	"github.com/mindforge/backend/internal/codingpractice"
	"github.com/mindforge/backend/internal/cohort"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/courses"
	idb "github.com/mindforge/backend/internal/db"
	"github.com/mindforge/backend/internal/experiments"
	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/jobs/handlers"
	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labbuild"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/leetcode"
	"github.com/mindforge/backend/internal/meetings"
	"github.com/mindforge/backend/internal/mentoring"
	"github.com/mindforge/backend/internal/metrics"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/mindforge/backend/internal/orgdata"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/realtime"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/mindforge/backend/internal/session"
	"github.com/mindforge/backend/internal/subscriptions"
	"github.com/mindforge/backend/internal/webhooks"
	"github.com/mindforge/backend/internal/workspace"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/mailer"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/nayanjaiswal1/kit/secrets"
	"github.com/nayanjaiswal1/kit/storage"
	"github.com/redis/go-redis/v9"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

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
	metrics.RegisterJobQueue(pool)

	if cfg.ShouldSeedDev() {
		if err := db.SeedDev(ctx, pool); err != nil {
			slog.Warn("dev seed failed (non-fatal)", "error", err)
		} else {
			slog.Info("dev seed applied")
		}
	}

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		fatal("invalid REDIS_URL", err)
	}
	rdb := redis.NewClient(redisOpts)
	rdb.AddHook(metrics.App.RedisHook())
	if err := rdb.Ping(ctx).Err(); err != nil {
		fatal("failed to connect to redis", err)
	}
	defer rdb.Close()
	slog.Info("redis connected")

	cache := session.NewCache(rdb, pool)

	storageClient, err := storage.NewMinioClient(cfg.Storage())
	if err != nil {
		fatal("minio: init failed", err)
	}
	if err := storageClient.EnsureBucket(ctx); err != nil {
		fatal("minio: ensure bucket failed", err)
	}
	slog.Info("minio storage ready")

	privateStore, err := storage.NewPrivateMinioClient(cfg.Storage())
	if err != nil {
		fatal("minio: private client init failed", err)
	}
	if err := privateStore.EnsureBucket(ctx); err != nil {
		fatal("minio: ensure private bucket failed", err)
	}
	slog.Info("minio private bundle storage ready")

	videoStore, err := courses.NewVideoStore(ctx, cfg.Storage())
	if err != nil {
		fatal("minio: video client init failed", err)
	}

	aiPrices, err := aiusage.ParsePrices(cfg.LLMPrices, aiusage.Price{Input: cfg.LLMCostInputPerMTok, Output: cfg.LLMCostOutputPerMTok})
	if err != nil {
		fatal("ai: invalid LLM_PRICES", err)
	}
	aiUsage := aiusage.NewRecorder(pool, aiPrices, nil, cfg.LLMGlobalDailyBudgetUSD)

	aiProvider := llm.LLMProvider(llm.NewUsageProvider(llm.NewQuotaProvider(
		llm.NewProvider(cfg.LLMProvider, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMBaseURL),
		ratelimit.New(rdb), cfg.LLMUserMaxPerHour, cfg.LLMUserMaxPerDay), aiUsage, cfg.LLMProvider, cfg.LLMModel))
	slog.Info("ai provider configured", "provider", cfg.LLMProvider, "available", aiProvider.Available())
	embedder := llm.NewEmbedder(cfg.EmbedBaseURL, cfg.EmbedAPIKey, cfg.EmbedModel, cfg.EmbedDims)
	slog.Info("embedder configured", "enabled", embedder != nil, "model", cfg.EmbedModel)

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

	labsWarmPoolOverrides, err := labs.ParseWarmPoolOverrides(cfg.LabsWarmPoolOverrides)
	if err != nil {
		fatal("labs: invalid LABS_WARM_POOL_OVERRIDES", err)
	}
	if len(labsWarmPoolOverrides) > 0 {
		slog.Info("labs: warm pool overrides active", "overrides", cfg.LabsWarmPoolOverrides)
	}

	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		h, err := os.Hostname()
		if err != nil {
			instanceID = "unknown"
		} else {
			instanceID = h
		}
	}

	rewardsSvc := rewards.NewServiceFromPool(pool, rdb)
	go rewardsSvc.WarmLeaderboards(ctx)

	assessmentRepo := assessment.NewRepo(pool)

	coursesSvcForJobs := courses.NewService(courses.NewRepo(pool), storageClient, aiProvider, cfg, rewardsSvc, nil)
	coursesSvcForJobs.SetVideoStore(videoStore)

	jobsRegistry := jobs.NewRegistry()
	jobsRegistry.Register(courses.HandlerVideoSweep, courses.NewVideoSweep(coursesSvcForJobs))

	assessmentHandlerForJobs := assessment.New(pool, cfg, jobsRegistry, rewardsSvc, coursesSvcForJobs, nil, labsRuntime)

	gitlabVault, err := secrets.New(cfg.EncryptionKey, cfg.EncryptionKeyPrevious)
	if err != nil {
		fatal("gitlab: secrets vault init failed", err)
	}

	notificationsSvcForJobs := notifications.NewService(pool, jobsRegistry, notifications.DeliveryFrom(cfg))
	gitlabSvcForJobs := gitlab.NewService(pool, cfg, gitlabVault, jobsRegistry, notificationsSvcForJobs, aiProvider)

	workspaceSvcForJobs := workspace.NewService(workspace.Deps{Pool: pool, Cfg: cfg, Notif: notificationsSvcForJobs, AI: aiProvider, Gitlab: gitlabSvcForJobs, Jobs: jobsRegistry})
	gitlabSvcForJobs.SetWorkItemLinker(workspaceSvcForJobs)

	jobsRegistry.Register(handlers.HandlerEvalSubjective, handlers.NewEvalHandler(assessmentRepo, aiProvider, cfg, pool, rewardsSvc, coursesSvcForJobs))

	jobsRegistry.OnDead(handlers.HandlerEvalSubjective, handlers.NewEvalDeadHook(pool))
	mailer.SetLogoURL(cfg.FrontendURL)
	var emailSender mailer.Sender
	if cfg.BrevoAPIKey != "" {
		emailSender = mailer.NewBrevoAPISender(cfg.BrevoAPIKey, cfg.EmailFrom, cfg.EmailFromName)
	} else {
		emailSender = mailer.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.EmailFrom)
	}
	jobsRegistry.Register(handlers.HandlerEmailSend, handlers.NewEmailHandler(cfg, emailSender, pool, rdb))

	jobsRegistry.OnDead(handlers.HandlerEmailSend, handlers.NewEmailDeadHook(pool))
	if cfg.PushEnabled() {
		jobsRegistry.Register(notifications.PushSendHandler, notifications.NewPushSender(pool, cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject))
	}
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

	jobsRegistry.Register(handlers.HandlerPaymentReconcile, handlers.NewPaymentReconcileHandler(
		mentoring.NewService(mentoring.NewRepo(pool), nil, nil, nil, nil, nil, cfg),
		time.Duration(cfg.PaymentReconcileStaleMinutes)*time.Minute))
	jobsRegistry.Register(handlers.HandlerLabExpire, handlers.NewLabExpireHandler(pool, rdb, labsRuntime, notificationsSvcForJobs))
	jobsRegistry.Register(handlers.HandlerLabMonitorResources, handlers.NewLabMonitorHandler(pool, rdb, labsRuntime))
	jobsRegistry.Register(handlers.HandlerLabShareSweep, handlers.NewLabShareSweepHandler(
		labs.NewShareService(pool, rdb, authz.NewService(authz.NewRepo(pool), authz.NewCache(rdb)), privateStore, nil, "", "")))
	jobsRegistry.Register(handlers.HandlerLabCleanup, handlers.NewLabCleanupHandler(pool, labsRuntime))
	jobsRegistry.Register(orgdata.HandlerExport, orgdata.NewExportHandler(pool, privateStore))
	jobsRegistry.SetResumable(orgdata.HandlerExport)
	jobsRegistry.OnDead(orgdata.HandlerExport, orgdata.MarkFailedHook(pool))
	jobsRegistry.Register(meetings.HandlerSync, meetings.NewSyncer(meetings.NewService(pool, gitlabVault, cfg)))
	jobsRegistry.Register(webhooks.HandlerDeliver, webhooks.NewDeliverer(pool, gitlabVault))
	jobsRegistry.Register(orgdata.HandlerHousekeeping, orgdata.NewHousekeepingHandler(pool, privateStore))
	jobsRegistry.Register(handlers.HandlerLabBundleGC, handlers.NewLabBundleGCHandler(pool, privateStore))

	labBuildSvc := labbuild.New(pool, rdb, labsRuntime, privateStore,
		labs.NewService(labs.NewRepo(pool), labsRuntime, rdb, pool, nil, nil, nil, nil, nil, "", nil, privateStore),
		nil, labauthor.NewService(labauthor.NewRepo(pool), nil), jobsRegistry,
		labbuild.NewConfig(cfg))
	labBuildSvc.RegisterJobs(jobsRegistry)
	jobsRegistry.Register(handlers.HandlerLabResume, handlers.NewLabResumeHandler(
		labs.NewService(labs.NewRepo(pool), labsRuntime, rdb, pool, nil, nil, gitlabSvcForJobs, notificationsSvcForJobs, nil, cfg.LabTokenSecret, nil, privateStore)))
	jobsRegistry.Register(handlers.HandlerLabWarmPool, handlers.NewLabWarmPoolHandler(pool, labsRuntime, cfg.LabsWarmPoolGlobalMax, labsWarmPoolOverrides))
	jobsRegistry.Register(handlers.HandlerAssessmentExpire, handlers.NewAssessmentExpireHandler(assessmentHandlerForJobs))
	jobsRegistry.Register(codingpractice.HandlerContestFinalize, codingpractice.NewFinalizeHandler(pool, rdb, rewardsSvc, cfg))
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

	jobsRegistry.Register(experiments.HandlerCapture, experiments.NewCaptureHandler(cfg.PostHogAPIKey, cfg.PostHogHost))
	jobsRegistry.Register(billing.HandlerPayouts, billing.NewPayoutHandler(billing.NewService(pool, gitlabVault, cfg.PaymentsCurrency, cfg.FrontendURL)))
	subscriptionsForJobs := subscriptions.NewService(pool, payments.FromConfig(cfg), cfg.PaymentsCurrency, cfg.FrontendURL, cfg.DefaultOrgID)
	jobsRegistry.Register(subscriptions.HandlerSweep, subscriptions.NewSweepHandler(subscriptionsForJobs))
	jobsRegistry.Register(subscriptions.HandlerCancel, subscriptions.NewCancelHandler(subscriptionsForJobs))
	jobsRegistry.Register(cohort.HandlerMaintenance, cohort.NewMaintenanceHandler(cohort.NewService(pool, notificationsSvcForJobs)))
	jobsRegistry.Register(adaptive.HandlerRefresh, adaptive.NewRefreshHandler(adaptive.NewService(pool, coursesSvcForJobs)))
	jobsRegistry.Register(handlers.HandlerMonthlyReport, handlers.NewMonthlyReportHandler(pool, cfg, jobsRegistry))
	jobsRegistry.Register(handlers.HandlerCapturesProcess, handlers.NewCapturesProcessHandler(captures.NewProcessor(pool, storageClient, aiProvider, cfg)))

	jobsRegistry.Register(handlers.HandlerWorkspaceProjectInviteEmail, handlers.NewWorkspaceInviteEmailHandler(pool, cfg))
	jobsRegistry.Register(handlers.HandlerWorkspacePurge, handlers.NewWorkspacePurgeHandler(workspaceSvcForJobs))

	jobsRegistry.Register(handlers.HandlerWorkspaceBriefReminder, handlers.NewWorkspaceBriefReminderHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceDocReviewReminder, handlers.NewWorkspaceDocReviewReminderHandler(workspaceSvcForJobs))

	jobsRegistry.Register(handlers.HandlerWorkspaceGitlabSync, handlers.NewWorkspaceGitlabSyncHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceInactivitySweep, handlers.NewWorkspaceInactivitySweepHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceManagerDigest, handlers.NewWorkspaceManagerDigestHandler(workspaceSvcForJobs))

	jobsRegistry.Register(handlers.HandlerWorkspaceAIWeeklySummary, handlers.NewWorkspaceAIWeeklySummaryHandler(workspaceSvcForJobs))
	jobsRegistry.Register(handlers.HandlerWorkspaceAIWeeklySummaryProject, handlers.NewWorkspaceAIWeeklySummaryProjectHandler(workspaceSvcForJobs))

	jobsRegistry.Register(handlers.HandlerKnowledgeBackfill, handlers.NewKnowledgeBackfillHandler(pool))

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

	contentVerifier := contentrelease.NewVerifier(contentrelease.New(pool, privateStore).WithNotifier(notificationsSvcForJobs), labsRuntime, verify.QueueOptions{})
	verifierDone := make(chan struct{})
	go func() {
		defer close(verifierDone)
		contentVerifier.Run(workerCtx)
	}()

	events := realtime.NewHub(pool)
	go events.Run(workerCtx)
	router := api.NewRouter(events, cfg, pool, cache, rdb, storageClient, aiProvider, embedder, jobsRegistry, rewardsSvc, labsRuntime, privateStore, videoStore, contentVerifier)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,

		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout,

		IdleTimeout: 60 * time.Second,
	}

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
		{Handler: handlers.HandlerAnalytics, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},

		{Handler: handlers.HandlerOpsHealth, Schedule: "*/5 * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 30000},
		{Handler: handlers.HandlerOpsDigest, Schedule: "0 8 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerRetentionPurge, Schedule: "15 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},

		{Handler: handlers.HandlerPresenceRollup, Schedule: "5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},

		{Handler: handlers.HandlerLeetcodeSync, Schedule: "20 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerPaymentReconcile, Schedule: "*/15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerLabExpire, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 30000},
		{Handler: handlers.HandlerLabMonitorResources, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 55000},
		{Handler: handlers.HandlerLabShareSweep, Schedule: "* * * * *", Priority: jobs.PriorityNormal, TimeoutMS: 55000},
		{Handler: handlers.HandlerLabCleanup, Schedule: "*/10 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},

		{Handler: meetings.HandlerSync, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 210000},
		{Handler: webhooks.HandlerDeliver, Schedule: "* * * * *", Priority: jobs.PriorityNormal, TimeoutMS: 55000},
		{Handler: orgdata.HandlerHousekeeping, Schedule: "45 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerLabBundleGC, Schedule: "30 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerLabBuildGC, Schedule: "45 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerLabResume, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 210000},
		{Handler: handlers.HandlerLabWarmPool, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 210000},
		{Handler: handlers.HandlerAssessmentExpire, Schedule: "* * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 60000},
		{Handler: codingpractice.HandlerContestFinalize, Schedule: "* * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerMentorEscalate, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},
		{Handler: handlers.HandlerCalendarReminder, Schedule: "*/5 * * * *", Priority: jobs.PriorityHigh, TimeoutMS: 60000},
		{Handler: handlers.HandlerGitlabTokenRefresh, Schedule: "*/15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},

		{Handler: handlers.HandlerGitlabSyncMembers, Schedule: "*/30 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerGitlabPollSync, Schedule: "*/10 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 180000},

		{Handler: handlers.HandlerGitlabDeadlineSnapshot, Schedule: "*/5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerDigestNightly, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerSRSDailyFanout, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerWeeklyRecap, Schedule: "0 9 * * 0", Priority: jobs.PriorityBackground, TimeoutMS: 300000},

		{Handler: billing.HandlerPayouts, Schedule: "0 0 1 * *", Priority: jobs.PriorityNormal, TimeoutMS: 600000},
		{Handler: subscriptions.HandlerSweep, Schedule: "25 * * * *", Priority: jobs.PriorityNormal, TimeoutMS: 600000},
		{Handler: cohort.HandlerMaintenance, Schedule: "20 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
		{Handler: adaptive.HandlerRefresh, Schedule: "10 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerMonthlyReport, Schedule: "0 7 1 * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},

		{Handler: courses.HandlerVideoSweep, Schedule: "25 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 600000},
		{Handler: handlers.HandlerWorkspacePurge, Schedule: "0 4 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerWorkspaceBriefReminder, Schedule: "15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		{Handler: handlers.HandlerWorkspaceDocReviewReminder, Schedule: "30 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerWorkspaceInactivitySweep, Schedule: "0 3 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},
		{Handler: handlers.HandlerWorkspaceManagerDigest, Schedule: "0 8 * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},

		{Handler: handlers.HandlerWorkspaceAIWeeklySummary, Schedule: "0 6 * * 1", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerKnowledgePatterns, Schedule: "0 3 * * 1", Priority: jobs.PriorityBackground, TimeoutMS: 300000},

		{Handler: handlers.HandlerRoadmapStaleSweep, Schedule: "*/5 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 60000},

		{Handler: handlers.HandlerPathReminder, Schedule: "0 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 120000},

		{Handler: handlers.HandlerAssignmentReminder, Schedule: "15 * * * *", Priority: jobs.PriorityBackground, TimeoutMS: 300000},
	}
}

func fatal(msg string, err error) {
	slog.Error(msg, "error", err)
	os.Exit(1)
}
