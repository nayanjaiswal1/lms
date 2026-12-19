package handlers

import "github.com/mindforge/backend/internal/jobs"

const (
	HandlerEvalSubjective      = "eval.subjective"
	HandlerEmailSend           = "email.send"
	HandlerBulkInvite          = "invite.bulk"
	HandlerLLM                 = jobs.HandlerLLM
	HandlerAnalytics           = "analytics.task"
	HandlerRetentionPurge      = "retention.purge"
	HandlerPresenceRollup      = "presence.rollup"
	HandlerLeetcodeSync        = "leetcode.sync"
	HandlerLeetcodeSyncUser    = "leetcode.sync_user"
	HandlerPaymentReconcile    = "payments.reconcile"
	HandlerMentorEscalate      = "mentoring.escalate_tickets"
	HandlerCalendarReminder    = "calendar.reminder"
	HandlerGroupImport         = "group_import.students"
	HandlerGitlabTokenRefresh  = "gitlab.token_refresh"
	HandlerGitlabProvisionTeam = "gitlab.provision_team"
	HandlerGitlabSyncMembers   = "gitlab.sync_members"
	HandlerGitlabIngestEvent   = "gitlab.ingest_event"
	HandlerGitlabCommitStats   = "gitlab.commit_stats"
	HandlerGitlabPollSync      = "gitlab.poll_sync"

	HandlerGitlabDeadlineSnapshot = "gitlab.deadline_snapshot"
	HandlerGitlabTemplateSync     = "gitlab.template_sync"
	HandlerGitlabOriginalityScan  = "gitlab.originality_scan"
	HandlerGitlabHandoff          = "gitlab.handoff"

	HandlerGitlabAIReviewMR = "gitlab.ai_review_mr"

	HandlerOpsHealth = "ops.health"
	HandlerOpsDigest = "ops.digest"

	HandlerDigestNightly = "digest.nightly"
	HandlerDigestUser    = "digest.user"

	HandlerSRSDailyFanout = "srs.daily_cards"
	HandlerSRSDailyUser   = "srs.daily_cards_user"

	HandlerKnowledgeBackfill     = "knowledge.backfill"
	HandlerKnowledgePatterns     = "knowledge.patterns"
	HandlerMistakeLabelsBackfill = "mistakes.labels_backfill"
	HandlerTopicNotesBackfill    = "topics.notes_backfill"

	HandlerWeeklyRecap     = "weekly_recap.fanout"
	HandlerWeeklyRecapUser = "weekly_recap.user"

	HandlerCapturesProcess = "captures.process"

	HandlerWorkspaceProjectInviteEmail = "workspace.project_invite_email"
	HandlerWorkspacePurge              = "workspace.purge_interests"
	HandlerWorkspaceBriefReminder      = "workspace.brief_reminder"
	HandlerWorkspaceDocReviewReminder  = "workspace.doc_review_reminder"

	HandlerWorkspaceGitlabSync      = "workspace.gitlab_sync"
	HandlerWorkspaceInactivitySweep = "workspace.inactivity_sweep"
	HandlerWorkspaceManagerDigest   = "workspace.manager_digest"

	HandlerWorkspaceAIWeeklySummary        = "workspace.ai_weekly_summary"
	HandlerWorkspaceAIWeeklySummaryProject = "workspace.ai_weekly_summary_project"

	HandlerRoadmapStaleSweep  = "roadmap.stale_sweep"
	HandlerPathReminder       = "paths.reminder"
	HandlerAssignmentReminder = "assignments.reminder"
)
