package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/mailer"
)

// GroupImportPayload is the JSON payload stored in jobs.payload for
// group_import.students jobs. The rows themselves live in
// group_member_details (status='pending') so the job stays small and re-runs
// safely if retried.
type GroupImportPayload struct {
	GroupID   string `json:"group_id"`
	InvitedBy string `json:"invited_by"`
}

// GroupImportHandler implements jobs.Handler for HandlerGroupImport jobs.
type GroupImportHandler struct {
	pool   *pgxpool.Pool
	cfg    *config.Config
	repo   *assessment.Repo
	groups *groups.Service
}

func NewGroupImportHandler(pool *pgxpool.Pool, cfg *config.Config) *GroupImportHandler {
	// AddStudents checks no permissions, so the service needs no authz instance.
	return &GroupImportHandler{pool: pool, cfg: cfg, repo: assessment.NewRepo(pool), groups: groups.NewService(pool, nil)}
}

func (h *GroupImportHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p GroupImportPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return fmt.Errorf("handlers.group_import: unmarshal payload: %w", err)
	}
	if p.GroupID == "" {
		return fmt.Errorf("handlers.group_import: payload missing group_id")
	}

	orgID, groupName, err := h.repo.GetGroupOrgAndName(ctx, p.GroupID)
	if err != nil {
		return fmt.Errorf("handlers.group_import: resolve group: %w", err)
	}

	pendingRows, err := h.repo.GetPendingImportRows(ctx, p.GroupID)
	if err != nil {
		return fmt.Errorf("handlers.group_import: load pending rows: %w", err)
	}
	if len(pendingRows) == 0 {
		return nil
	}

	emails := make([]string, len(pendingRows))
	fullNames := make(map[string]string, len(pendingRows))
	for i, row := range pendingRows {
		emails[i] = row.Email
		fullNames[row.Email] = row.FullName
	}

	activeUserIDs, err := h.repo.ActiveMemberUserIDs(ctx, orgID, emails)
	if err != nil {
		return fmt.Errorf("handlers.group_import: resolve active members: %w", err)
	}

	var existingEmails, existingUserIDs, inviteEmails []string
	for _, email := range emails {
		if userID, ok := activeUserIDs[email]; ok {
			existingEmails = append(existingEmails, email)
			existingUserIDs = append(existingUserIDs, userID)
		} else {
			inviteEmails = append(inviteEmails, email)
		}
	}

	if len(existingUserIDs) > 0 {
		h.processExistingMembers(ctx, orgID, p.GroupID, p.InvitedBy, existingEmails, existingUserIDs)
	}
	if len(inviteEmails) > 0 {
		h.processInvitees(ctx, orgID, p.GroupID, p.InvitedBy, groupName, job.ID, inviteEmails, fullNames)
	}

	authz.NewAuditRepo(h.pool).Write(ctx, orgID, p.InvitedBy, "group_import.completed", "group", p.GroupID,
		&authz.AuditDiff{After: map[string]int{
			"enrolled_existing": len(existingUserIDs),
			"invited":           len(inviteEmails),
		}},
	) //nolint:errcheck // audit logging is best-effort

	return nil
}

// processExistingMembers adds already-active org members directly to the
// group as students and enrolls them in the courses assigned to it or an
// ancestor, in one transaction. Failures are recorded on the affected rows
// rather than failing the whole job.
func (h *GroupImportHandler) processExistingMembers(ctx context.Context, orgID, groupID, invitedBy string, emails, userIDs []string) {
	if err := h.groups.AddStudents(ctx, orgID, groupID, invitedBy, userIDs); err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: add existing members", "group_id", groupID, "error", err)
		msg := err.Error()
		if markErr := h.repo.MarkImportRowStatus(ctx, groupID, emails, "failed", &msg); markErr != nil {
			slog.ErrorContext(ctx, "handlers.group_import: mark failed existing rows", "group_id", groupID, "error", markErr)
		}
		return
	}
	if err := h.repo.MarkImportRowStatus(ctx, groupID, emails, "enrolled_existing", nil); err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: mark enrolled rows", "group_id", groupID, "error", err)
	}
}

// processInvitees creates/refreshes group invitations for emails with no
// active org membership yet and emails the invite link. jobID tags the
// created rows so the invite history UI can group everyone invited by this
// job — a bulk Excel import or a single "invite new" — as one unit.
func (h *GroupImportHandler) processInvitees(ctx context.Context, orgID, groupID, invitedBy, groupName, jobID string, emails []string, fullNames map[string]string) {
	alreadyInvited, err := h.repo.ExistingInvitationEmails(ctx, groupID, emails)
	if err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: check existing invitations", "group_id", groupID, "error", err)
		return
	}

	tokens, err := h.repo.CreateGroupInvitations(ctx, orgID, groupID, invitedBy, emails, &jobID)
	if err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: create invitations", "group_id", groupID, "error", err)
		msg := err.Error()
		if markErr := h.repo.MarkImportRowStatus(ctx, groupID, emails, "failed", &msg); markErr != nil {
			slog.ErrorContext(ctx, "handlers.group_import: mark failed invite rows", "group_id", groupID, "error", markErr)
		}
		return
	}

	tokenByEmail := make(map[string]string, len(tokens))
	for _, t := range tokens {
		tokenByEmail[t.Email] = t.Token
	}

	var invitedEmails, resentEmails []string
	for _, email := range emails {
		token, ok := tokenByEmail[email]
		if !ok {
			continue
		}
		h.sendImportInviteEmail(email, fullNames[email], token, groupName)
		if alreadyInvited[email] {
			resentEmails = append(resentEmails, email)
		} else {
			invitedEmails = append(invitedEmails, email)
		}
	}

	if err := h.repo.MarkImportRowStatus(ctx, groupID, invitedEmails, "invited", nil); err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: mark invited rows", "group_id", groupID, "error", err)
	}
	if err := h.repo.MarkImportRowStatus(ctx, groupID, resentEmails, "resent", nil); err != nil {
		slog.ErrorContext(ctx, "handlers.group_import: mark resent rows", "group_id", groupID, "error", err)
	}
}

// sendImportInviteEmail delivers the group invite email for a bulk-imported
// student. Non-fatal: the invitation row exists regardless and can be
// resent manually from the group invitations list.
func (h *GroupImportHandler) sendImportInviteEmail(to, name, token, groupName string) {
	if !h.cfg.IsProd() {
		// The token value is never logged: logs are routinely copied into
		// tickets and chat, and an invite token is a credential.
		slog.Info("DEV EMAIL: group import invite suppressed (dev)", "to", to, "group", groupName)
		return
	}

	greeting := "Hi there"
	if name != "" {
		greeting = "Hi " + strings.SplitN(name, " ", 2)[0]
	}
	link := h.cfg.FrontendURL + "/invitations/accept?token=" + token
	subject := fmt.Sprintf("You've been invited to join %s on MindForge", groupName)
	body := greeting + ",\n\n" +
		"You've been added to \"" + groupName + "\" on MindForge.\n\n" +
		"Click the link below to accept your invitation:\n\n" + link + "\n\n" +
		"This invitation expires in 7 days. If you did not expect this email, no action is needed."

	// The Brevo API path is used when configured — needed on hosts that block
	// outbound SMTP ports (e.g. Render's free tier; see mailer.BrevoAPISender).
	if h.cfg.BrevoAPIKey != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := mailer.SendViaBrevoAPI(ctx, h.cfg.BrevoAPIKey, h.cfg.EmailFrom, h.cfg.EmailFromName, to, subject, body); err != nil {
			slog.Warn("handlers.group_import: send invite email", "to", to, "group", groupName, "error", err)
		}
		return
	}

	addr := h.cfg.SMTPHost + ":" + h.cfg.SMTPPort
	var smtpAuth smtp.Auth
	if h.cfg.SMTPUser != "" {
		smtpAuth = smtp.PlainAuth("", h.cfg.SMTPUser, h.cfg.SMTPPass, h.cfg.SMTPHost)
	}

	msg := buildInviteMessage(h.cfg.EmailFromHeader(), to, subject, body)
	if err := smtp.SendMail(addr, smtpAuth, h.cfg.EmailFrom, []string{to}, []byte(msg)); err != nil {
		slog.Warn("handlers.group_import: send invite email", "to", to, "group", groupName, "error", err)
	}
}
