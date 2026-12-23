package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/emaillog"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/orgs"
	"github.com/nayanjaiswal1/kit/mailer"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/redis/go-redis/v9"
)

const (
	emailTypeAuthVerify            = "auth_verify"
	emailTypePasswordReset         = "password_reset"
	emailTypeEvalComplete          = "eval_complete"
	emailTypeNotification          = "notification"
	emailTypeOrgInvite             = "org_invite"
	emailTypeDuplicateRegistration = "duplicate_registration"
	emailTypePasskeyCloneAlert     = "passkey_clone_alert"
	emailTypeSessionEvicted        = "session_evicted"
)

const (
	inviteEmailSubject        = "You've been invited to join an organization on MindForge"
	evalCompleteSubjectPrefix = "Your assessment has been evaluated — "
)

const (
	inviteEmailPending = "pending"
	inviteEmailSent    = "sent"
	inviteEmailFailed  = "failed"
)

const (
	quotaMinuteWindow = time.Minute
	quotaDayWindow    = 24 * time.Hour
	quotaKeyPrefix    = "email:org:"

	minDeferral = time.Second

	maxEmailErrorLen = 500
)

func classifyErr(raw, formatted error) error {
	if mailer.IsPermanent(raw) {
		return jobs.Permanent(formatted)
	}
	return formatted
}

func truncateErr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func NewEmailDeadHook(pool *pgxpool.Pool) jobs.DeadLetterHook {
	return func(ctx context.Context, job jobs.Job) {
		var p EmailPayload
		if err := json.Unmarshal(job.Payload, &p); err != nil {
			slog.Error("email.send dead hook: unmarshal payload", "job_id", job.ID, "error", err)
			return
		}
		lastErr := ""
		if job.LastError != nil {
			lastErr = *job.LastError
		}
		slog.Error("email.send permanently failed — exhausted retries or hit a permanent SMTP rejection",
			"job_id", job.ID, "email_type", p.Type, "to", p.To, "org_id", job.OrgID, "last_error", lastErr)
		if p.Type == emailTypeOrgInvite {
			id, _ := p.TemplateData["invite_id"].(string)
			setInviteEmailStatus(ctx, pool, id, inviteEmailFailed, truncateErr(lastErr, maxEmailErrorLen))
		}
	}
}

type EmailPayload struct {
	Type         string         `json:"type"`
	To           string         `json:"to"`
	ToName       string         `json:"to_name"`
	TemplateData map[string]any `json:"template_data"`

	MessageID string `json:"message_id,omitempty"`
	InReplyTo string `json:"in_reply_to,omitempty"`
}

type EmailHandler struct {
	cfg     *config.Config
	sender  mailer.Sender
	pool    *pgxpool.Pool
	limiter *ratelimit.Limiter
	breaker *mailer.Breaker
	orgRepo *orgs.Repo

	elog *emaillog.Log
}

func NewEmailHandler(cfg *config.Config, sender mailer.Sender, pool *pgxpool.Pool, rdb *redis.Client) *EmailHandler {
	h := &EmailHandler{
		cfg:     cfg,
		sender:  sender,
		pool:    pool,
		limiter: ratelimit.New(rdb),
		breaker: mailer.NewBreaker(rdb, cfg.EmailBreakerThreshold, cfg.EmailBreakerCooldown),
		orgRepo: orgs.NewRepo(pool, nil),
	}
	if pool != nil {
		h.elog = emaillog.New(pool)
	}
	return h
}

func (h *EmailHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p EmailPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return fmt.Errorf("handlers.email: unmarshal payload: %w", err)
	}
	if p.Type == "" {
		return fmt.Errorf("handlers.email: payload missing type")
	}
	if p.To == "" {
		return fmt.Errorf("handlers.email: payload missing to")
	}

	if addr, err := mail.ParseAddress(p.To); err != nil || addr.Address != p.To {
		bad := fmt.Errorf("handlers.email: malformed recipient address %q", p.To)
		h.markInviteFailed(ctx, p, bad)
		return jobs.Permanent(bad)
	}

	logID, suppressed, err := h.beginLog(ctx, job, p)
	if err != nil {
		return err
	}
	if suppressed {
		h.scrubToken(ctx, job.ID)
		return nil
	}

	if remaining := h.breaker.Remaining(ctx); remaining > 0 {
		return jobs.RetryAfter(fmt.Errorf("handlers.email: send circuit open, pausing sends for %s", remaining.Round(time.Second)), remaining)
	}
	if job.OrgID != nil {
		if wait, window := h.checkOrgQuota(ctx, *job.OrgID); wait > 0 {
			return jobs.RetryAfter(fmt.Errorf("handlers.email: org %s %s email quota exceeded", *job.OrgID, window), wait)
		}
	}

	msgID, err := h.deliver(ctx, p)
	h.breaker.Record(ctx, err)
	if mailer.IsThrottle(err) {
		return jobs.RetryAfter(err, h.cfg.EmailThrottleBackoff)
	}
	h.finishLog(ctx, logID, msgID, err)
	if permErr := new(jobs.PermanentError); errors.As(err, &permErr) {
		h.markInviteFailed(ctx, p, err)
	}
	if err == nil {
		h.scrubToken(ctx, job.ID)
	}
	return err
}

func emailCategory(p EmailPayload) string {
	if p.Type == emailTypeNotification {
		if hdrs, ok := p.TemplateData["headers"].(map[string]any); ok {
			if _, has := hdrs[notifications.HeaderListUnsubscribe]; has {
				return emaillog.CategoryMarketing
			}
		}
	}
	return emaillog.CategoryTransactional
}

func logSubject(cfg *config.Config, p EmailPayload) string {
	switch p.Type {
	case emailTypeAuthVerify:
		return auth.VerifyEmailSubject
	case emailTypePasswordReset:
		return auth.PasswordResetSubject
	case emailTypeEvalComplete:
		title, _ := p.TemplateData["assessment_title"].(string)
		return evalCompleteSubjectPrefix + title
	case emailTypeOrgInvite:
		return inviteEmailSubject
	case emailTypeDuplicateRegistration:
		subject, _ := auth.DuplicateRegistrationMessage(cfg)
		return subject
	case emailTypePasskeyCloneAlert:
		subject, _ := auth.PasskeyCloneAlertMessage(cfg)
		return subject
	case emailTypeSessionEvicted:
		subject, _ := auth.SessionEvictedMessage(cfg)
		return subject
	}
	subject, _ := p.TemplateData["subject"].(string)
	return subject
}

func (h *EmailHandler) beginLog(ctx context.Context, job jobs.Job, p EmailPayload) (logID string, suppressed bool, err error) {
	if h.elog == nil {
		return "", false, nil
	}
	subject := logSubject(h.cfg, p)
	category := emailCategory(p)
	logID, err = h.elog.Begin(ctx, emaillog.Entry{
		JobID: job.ID, OrgID: job.OrgID, To: p.To, Category: category, TemplateKey: p.Type, Subject: truncateErr(subject, maxEmailErrorLen),
	})
	if err != nil {
		return "", false, fmt.Errorf("handlers.email: %w", err)
	}
	reason, err := h.elog.SuppressionReason(ctx, job.OrgID, p.To, category)
	if err != nil {
		return "", false, fmt.Errorf("handlers.email: %w", err)
	}
	if reason == "" {
		return logID, false, nil
	}
	if err := h.elog.MarkSuppressed(ctx, logID, reason); err != nil {
		return "", false, fmt.Errorf("handlers.email: %w", err)
	}
	h.markInviteFailed(ctx, p, fmt.Errorf("recipient is suppressed (%s)", reason))
	slog.InfoContext(ctx, "handlers.email: recipient suppressed, not sending", "email_type", p.Type, "reason", reason)
	return logID, true, nil
}

func (h *EmailHandler) finishLog(ctx context.Context, logID, msgID string, sendErr error) {
	if h.elog == nil || logID == "" {
		return
	}
	var err error
	if sendErr != nil {
		err = h.elog.MarkFailed(ctx, logID, sendErr.Error())
	} else {
		provider := "smtp"
		if h.cfg.BrevoAPIKey != "" {
			provider = "brevo"
		}
		err = h.elog.MarkSent(ctx, logID, provider, msgID)
	}
	if err != nil {
		slog.ErrorContext(ctx, "handlers.email: update delivery log", "log_id", logID, "error", err)
	}
}

func (h *EmailHandler) scrubToken(ctx context.Context, jobID string) {
	if _, err := h.pool.Exec(ctx,
		`UPDATE jobs SET payload = payload #- '{template_data,token}' WHERE id = $1`, jobID,
	); err != nil {
		slog.WarnContext(ctx, "handlers.email: scrub delivered token", "job_id", jobID, "error", err)
	}
}

func (h *EmailHandler) checkOrgQuota(ctx context.Context, orgID string) (time.Duration, string) {
	perMin, perDay := h.cfg.EmailOrgMaxPerMinute, h.cfg.EmailOrgMaxPerDay
	if s, err := h.orgRepo.GetJobsSettings(ctx, orgID); err != nil {
		slog.WarnContext(ctx, "handlers.email: read org quota override, using defaults", "org_id", orgID, "error", err)
	} else {
		if s.EmailMaxPerMinute != nil {
			perMin = *s.EmailMaxPerMinute
		}
		if s.EmailMaxPerDay != nil {
			perDay = *s.EmailMaxPerDay
		}
	}

	if ok, wait := h.limiter.Allow(ctx, quotaKeyPrefix+"day:"+orgID, perDay, quotaDayWindow); !ok {
		return max(wait, minDeferral), "daily"
	}
	if ok, wait := h.limiter.Allow(ctx, quotaKeyPrefix+"min:"+orgID, perMin, quotaMinuteWindow); !ok {
		return max(wait, minDeferral), "per-minute"
	}
	return 0, ""
}

func (h *EmailHandler) deliver(ctx context.Context, p EmailPayload) (string, error) {
	var msgID string
	switch p.Type {
	case emailTypeAuthVerify:
		token, _ := p.TemplateData["token"].(string)
		if token == "" {
			return "", fmt.Errorf("handlers.email: auth_verify requires template_data.token")
		}

		code, _ := p.TemplateData["code"].(string)
		if err := auth.SendVerification(h.cfg, p.To, token, code); err != nil {
			return "", classifyErr(err, fmt.Errorf("handlers.email: send verification (to=%s): %w", p.To, err))
		}

	case emailTypePasswordReset:
		token, _ := p.TemplateData["token"].(string)
		if token == "" {
			return "", fmt.Errorf("handlers.email: password_reset requires template_data.token")
		}
		if err := auth.SendPasswordReset(h.cfg, p.To, token); err != nil {
			return "", classifyErr(err, fmt.Errorf("handlers.email: send password reset (to=%s): %w", p.To, err))
		}

	case emailTypeEvalComplete:
		title, _ := p.TemplateData["assessment_title"].(string)
		attemptID, _ := p.TemplateData["attempt_id"].(string)
		id, err := h.sendEvalComplete(ctx, p.To, p.ToName, title, attemptID)
		if err != nil {
			return "", classifyErr(err, fmt.Errorf("handlers.email: send eval complete (to=%s): %w", p.To, err))
		}
		msgID = id

	case emailTypeNotification:
		subject, _ := p.TemplateData["subject"].(string)
		body, _ := p.TemplateData["body"].(string)
		if subject == "" || body == "" {
			slog.WarnContext(ctx, "handlers.email: notification missing subject or body, skipping",
				"to", p.To)
			return "", nil
		}
		headers := map[string]string{}

		if extra, ok := p.TemplateData["headers"].(map[string]any); ok {
			for k, v := range extra {
				if s, ok := v.(string); ok {
					headers[k] = s
				}
			}
		}
		if p.MessageID != "" {
			headers["Message-Id"] = p.MessageID
		}
		if p.InReplyTo != "" {
			headers["In-Reply-To"] = p.InReplyTo
			headers["References"] = p.InReplyTo
		}
		if len(headers) == 0 {
			headers = nil
		}
		id, err := h.sender.Send(ctx, p.To, subject, body, headers)
		if err != nil {
			return "", classifyErr(err, fmt.Errorf("handlers.email: send notification (to=%s): %w", p.To, err))
		}
		msgID = id

	case emailTypeOrgInvite:
		token, _ := p.TemplateData["token"].(string)
		role, _ := p.TemplateData["role"].(string)
		if token == "" || role == "" {
			return "", fmt.Errorf("handlers.email: org_invite requires template_data.token and role")
		}
		if h.cfg.ShouldSendRealEmail(p.To) {
			subject, body := inviteEmailContent(h.cfg, role, token)
			id, err := h.sender.Send(ctx, p.To, subject, body, nil)
			if err != nil {
				return "", classifyErr(err, fmt.Errorf("handlers.email: send org invite (to=%s): %w", p.To, err))
			}
			msgID = id
		} else {
			slog.Info("DEV EMAIL: org invite suppressed (dev)", "to", p.To)
		}
		id, _ := p.TemplateData["invite_id"].(string)
		setInviteEmailStatus(ctx, h.pool, id, inviteEmailSent, "")

	case emailTypeDuplicateRegistration:
		return h.sendAccountNotice(ctx, p, "Duplicate registration attempt", auth.DuplicateRegistrationMessage)

	case emailTypePasskeyCloneAlert:
		return h.sendAccountNotice(ctx, p, "Passkey clone warning", auth.PasskeyCloneAlertMessage)

	case emailTypeSessionEvicted:
		return h.sendAccountNotice(ctx, p, "Session signed out", auth.SessionEvictedMessage)

	default:
		return "", fmt.Errorf("handlers.email: unknown email type: %s", p.Type)
	}

	return msgID, nil
}

func (h *EmailHandler) sendAccountNotice(ctx context.Context, p EmailPayload, devLabel string, msg func(*config.Config) (string, string)) (string, error) {
	if !h.cfg.ShouldSendRealEmail(p.To) {
		slog.Info("DEV EMAIL: "+devLabel, "to", p.To)
		return "", nil
	}
	subject, body := msg(h.cfg)
	id, err := h.sender.Send(ctx, p.To, subject, body, nil)
	if err != nil {
		return "", classifyErr(err, fmt.Errorf("handlers.email: send %s (to=%s): %w", p.Type, p.To, err))
	}
	return id, nil
}

func inviteEmailContent(cfg *config.Config, role, token string) (subject, body string) {
	subject = inviteEmailSubject
	link := cfg.FrontendURL + "/orgs/join?token=" + token
	body = "You have been invited to join an organization on MindForge as " + role + ".\n\n" +
		"Click the link below to accept your invitation:\n\n" + link + "\n\n" +
		"This invitation expires in 7 days. If you did not expect this email, no action is needed."
	return subject, body
}

func setInviteEmailStatus(ctx context.Context, pool *pgxpool.Pool, inviteID, status, errMsg string) {
	if pool == nil || inviteID == "" {
		return
	}
	var e *string
	if errMsg != "" {
		e = &errMsg
	}
	if _, err := pool.Exec(ctx,
		`UPDATE org_invites SET email_status = $2, email_error = $3, updated_at = now() WHERE id = $1`,
		inviteID, status, e,
	); err != nil {
		slog.ErrorContext(ctx, "handlers.email: update invite email status", "invite_id", inviteID, "status", status, "error", err)
	}
}

func (h *EmailHandler) markInviteFailed(ctx context.Context, p EmailPayload, cause error) {
	if p.Type != emailTypeOrgInvite {
		return
	}
	id, _ := p.TemplateData["invite_id"].(string)
	setInviteEmailStatus(ctx, h.pool, id, inviteEmailFailed, truncateErr(cause.Error(), maxEmailErrorLen))
}

func (h *EmailHandler) sendEvalComplete(ctx context.Context, to, toName, assessmentTitle, attemptID string) (string, error) {
	if !h.cfg.ShouldSendRealEmail(to) {
		slog.Info("DEV EMAIL: Eval complete",
			"to", to, "to_name", toName,
			"assessment_title", assessmentTitle, "attempt_id", attemptID)
		return "", nil
	}
	subject := evalCompleteSubjectPrefix + assessmentTitle
	link := h.cfg.FrontendURL + "/assessments/attempts/" + attemptID
	greeting := "Hi"
	if toName != "" {
		greeting = "Hi " + toName
	}
	body := greeting + ",\n\n" +
		"Your submission for \"" + assessmentTitle + "\" has been evaluated.\n\n" +
		"View your results here:\n" + link + "\n\n" +
		"The MindForge Team"
	return h.sender.Send(ctx, to, subject, body, nil)
}
