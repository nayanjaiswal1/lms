package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/mailer"
)

// SendVerification sends the email-verification message: a 6-digit code to
// type on any device, and a link for one-tap verification. code may be empty
// for a job queued before codes existed; the email is then link-only.
// In local dev, logs to stdout instead of using SMTP unless `to` is in
// config.Config.DevEmailAllowlist (see Config.ShouldSendRealEmail).
func SendVerification(cfg *config.Config, to, token, code string) error {
	if !cfg.ShouldSendRealEmail(to) {
		// Neither the token nor the code is ever logged: logs are routinely
		// copied into tickets and chat, and both are credentials.
		slog.Info("DEV EMAIL: verification email suppressed (dev)", "to", to)
		return nil
	}
	link := cfg.FrontendURL + "/verify-email?token=" + token
	if code == "" {
		return sendSMTP(cfg, to, "Verify your MindForge account",
			"Click the link below to verify your email address:\n\n"+link+
				"\n\nThis link expires in 24 hours.")
	}
	body := "Your MindForge verification code is:\n\n    " + code +
		"\n\nEnter it on the verification page. It expires in 30 minutes." +
		"\n\nOr verify in one tap by opening this link:\n\n" + link +
		"\n\nThe link expires in 24 hours. If you did not create an account, ignore this email."
	return sendSMTP(cfg, to, code+" is your MindForge verification code", body)
}

// SendPasswordReset sends the password-reset link to the given address.
// In local dev, logs to stdout instead of using SMTP unless `to` is in
// config.Config.DevEmailAllowlist (see Config.ShouldSendRealEmail).
func SendPasswordReset(cfg *config.Config, to, token string) error {
	if !cfg.ShouldSendRealEmail(to) {
		// The token value is never logged: logs are routinely copied into
		// tickets and chat, and a reset token is a credential.
		slog.Info("DEV EMAIL: password-reset email suppressed (dev)", "to", to)
		return nil
	}
	subject := "Reset your MindForge password"
	link := cfg.FrontendURL + "/reset-password?token=" + token
	body := "Click the link below to reset your password:\n\n" + link +
		"\n\nThis link expires in 30 minutes. If you did not request a reset, ignore this email."
	return sendSMTP(cfg, to, subject, body)
}

// SendCalendarInvite emails the one-time accept link for a calendar event
// invite to the invited address. The token only ever travels by email, so
// the inviter cannot redeem it. In local dev it logs instead of using SMTP
// unless `to` is allow-listed (see Config.ShouldSendRealEmail).
func SendCalendarInvite(cfg *config.Config, to, eventTitle, token string) error {
	if !cfg.ShouldSendRealEmail(to) {
		slog.Info("DEV EMAIL: calendar invite suppressed (dev)", "to", to)
		return nil
	}
	subject := "You're invited to a MindForge calendar event"
	link := cfg.FrontendURL + "/calendar/invite/" + token
	body := "You have been invited to \"" + eventTitle + "\".\n\n" +
		"Sign in to MindForge with this email address, then open the link below to accept:\n\n" + link +
		"\n\nThis link expires in 7 days and only works for " + to + "."
	return sendSMTP(cfg, to, subject, body)
}

// DuplicateRegistrationMessage is the email sent to an existing account holder
// when someone attempts to register with their address. It is sent instead of
// revealing the account's existence in the registration API response
// (anti-enumeration). Delivered by the email.send queue
// (handlers.EmailHandler, type duplicate_registration).
func DuplicateRegistrationMessage(cfg *config.Config) (subject, body string) {
	subject = "You already have a MindForge account"
	body = "Someone just tried to create a MindForge account with this email address.\n\n" +
		"If this was you, you already have an account — simply sign in, or reset your " +
		"password at " + cfg.FrontendURL + "/forgot-password if you've forgotten it.\n\n" +
		"If this wasn't you, no action is needed; no new account was created."
	return subject, body
}

// PasskeyCloneAlertMessage notifies the user that a passkey sign-in produced a
// signature-counter regression — a signal (not proof) that the credential's
// private key may exist in more than one place. The login is allowed to
// proceed (see webauthn.go); this is advisory, mirroring the existing
// impossible-travel posture. Delivered by the email.send queue
// (type passkey_clone_alert).
func PasskeyCloneAlertMessage(cfg *config.Config) (subject, body string) {
	subject = "Unusual passkey activity on your MindForge account"
	body = "We noticed unusual activity from a passkey on your account, which can happen if " +
		"the passkey was copied or restored from a backup.\n\n" +
		"If this was you, no action is needed. If you don't recognize this, review your " +
		"passkeys at " + cfg.FrontendURL + "/settings/security and remove any you don't recognize."
	return subject, body
}

// SessionEvictedMessage tells the account owner that a new sign-in went over
// the session limit and signed out their least recently used session.
// Delivered by the email.send queue (type session_evicted).
func SessionEvictedMessage(cfg *config.Config) (subject, body string) {
	subject = "A MindForge session was signed out"
	body = "A new sign-in to your MindForge account reached your limit on signed-in sessions, " +
		"so the session used least recently was signed out.\n\n" +
		"If the new sign-in was you, no action is needed; sign in again on the other device " +
		"when you need it. If it was not you, reset your password at " +
		cfg.FrontendURL + "/forgot-password and review your sessions at " +
		cfg.FrontendURL + "/settings/security."
	return subject, body
}

// SendSecurityNotice tells the account owner that a credential changed, so a
// takeover is noticed. In development it logs instead of using SMTP.
func SendSecurityNotice(cfg *config.Config, to, change string) error {
	if !cfg.ShouldSendRealEmail(to) {
		slog.Info("DEV EMAIL: Security notice", "to", to, "change", change)
		return nil
	}
	subject := "Security change on your MindForge account"
	body := "Your MindForge account changed: " + change + ".\n\n" +
		"If this was you, no action is needed. If it was not, reset your password at " +
		cfg.FrontendURL + "/forgot-password and review your passkeys at " +
		cfg.FrontendURL + "/settings/security."
	return sendSMTP(cfg, to, subject, body)
}

// ─── internal ─────────────────────────────────────────────────────────────────

// sendSMTP delivers the email via cfg.BrevoAPIKey's HTTPS API when set
// (needed on hosts that block outbound SMTP ports, e.g. Render's free tier —
// see mailer.BrevoAPISender), otherwise falls back to mailer.SendRaw over
// SMTP. Either path bounds the delivery attempt to a fixed deadline and
// classifies a permanent rejection as such (see mailer.IsPermanent) — this
// package's callers don't carry a context of their own, so a fixed timeout is
// applied here rather than leaving the call unbounded like the old direct
// net/smtp.SendMail did.
func sendSMTP(cfg *config.Config, to, subject, body string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var err error
	if cfg.BrevoAPIKey != "" {
		err = mailer.SendViaBrevoAPI(ctx, cfg.BrevoAPIKey, cfg.EmailFrom, cfg.EmailFromName, to, subject, body)
	} else {
		msg := buildMessage(cfg.EmailFromHeader(), to, subject, body)
		err = mailer.SendRaw(ctx, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.EmailFrom, to, []byte(msg))
	}
	if err != nil {
		return fmt.Errorf("auth: send email to %s: %w", to, err)
	}
	return nil
}

func buildMessage(from, to, subject, body string) string {
	var sb strings.Builder
	sb.WriteString("From: " + from + "\r\n")
	sb.WriteString("To: " + to + "\r\n")
	sb.WriteString("Subject: " + subject + "\r\n")
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(body)
	return sb.String()
}
