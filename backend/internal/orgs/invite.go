package orgs

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/config"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	emailSendHandler  = "email.send"
	emailPriorityHigh = 2
	inviteEmailType   = "org_invite"
)

type InviteService struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

func NewInviteService(pool *pgxpool.Pool, cfg *config.Config) *InviteService {
	return &InviteService{pool: pool, cfg: cfg}
}

func (s *InviteService) Create(ctx context.Context, orgID, actorUserID, actorRole string, req CreateInviteRequest) (*Invite, string, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" {
		return nil, "", fmt.Errorf("invalid_email")
	}
	if !CanGrantRole(actorRole, req.Role) {
		return nil, "", ErrForbidden
	}

	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(
		     SELECT 1 FROM org_members m
		     JOIN users u ON u.id = m.user_id
		     WHERE m.org_id = $1 AND u.email = $2 AND m.status = 'active'
		 )`,
		orgID, req.Email,
	).Scan(&exists)
	if err != nil {
		return nil, "", fmt.Errorf("orgs: create invite: check membership: %w", err)
	}
	if exists {
		return nil, "", ErrAlreadyMember
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	var inv Invite
	err = s.pool.QueryRow(ctx,
		`INSERT INTO org_invites (org_id, email, role, invited_by_user_id, token_hash, expires_at)
		 VALUES ($1, $2, $3, $4, 'pending', $5)
		 RETURNING id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, email_status, email_error`,
		orgID, req.Email, req.Role, actorUserID, expiresAt,
	).Scan(
		&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedByID,
		&inv.ExpiresAt, &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &inv.EmailStatus, &inv.EmailError,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, "", ErrInvitePending
		}
		return nil, "", fmt.Errorf("orgs: create invite: insert: %w", err)
	}

	rawToken, err := generateRawToken()
	if err != nil {
		_, _ = s.pool.Exec(ctx, `DELETE FROM org_invites WHERE id = $1`, inv.ID)
		return nil, "", fmt.Errorf("orgs: create invite: generate token: %w", err)
	}
	deliverableToken := inv.ID + ":" + rawToken
	tokenHash := hashInviteToken(deliverableToken)

	if _, err := s.pool.Exec(ctx,
		`UPDATE org_invites SET token_hash = $1 WHERE id = $2`,
		tokenHash, inv.ID,
	); err != nil {
		_, _ = s.pool.Exec(ctx, `DELETE FROM org_invites WHERE id = $1`, inv.ID)
		return nil, "", fmt.Errorf("orgs: create invite: set token hash: %w", err)
	}

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorUserID,
		Action:      "invite.created",
		TargetType:  "invite",
		TargetID:    &inv.ID,
		AfterState:  map[string]string{"email": inv.Email, "role": inv.Role},
	})

	return &inv, deliverableToken, nil
}

func (s *InviteService) Resend(ctx context.Context, orgID, actorUserID, actorRole, inviteID string) (*Invite, string, error) {
	var inv Invite
	err := s.pool.QueryRow(ctx,
		`SELECT id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, email_status, email_error
		 FROM org_invites WHERE id = $1 AND org_id = $2`,
		inviteID, orgID,
	).Scan(
		&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedByID,
		&inv.ExpiresAt, &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &inv.EmailStatus, &inv.EmailError,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("orgs: resend invite: fetch: %w", err)
	}
	if inv.RevokedAt != nil || inv.AcceptedAt != nil {
		return nil, "", ErrInvalidStatus
	}
	if !CanGrantRole(actorRole, inv.Role) {
		return nil, "", ErrForbidden
	}

	rawToken, err := generateRawToken()
	if err != nil {
		return nil, "", fmt.Errorf("orgs: resend invite: generate token: %w", err)
	}
	deliverableToken := inviteID + ":" + rawToken
	tokenHash := hashInviteToken(deliverableToken)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("orgs: resend invite: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	newExpiry := time.Now().Add(7 * 24 * time.Hour)
	err = tx.QueryRow(ctx,
		`UPDATE org_invites
		 SET token_hash = $1, expires_at = $2, email_status = 'pending', email_error = NULL, updated_at = now()
		 WHERE id = $3 AND org_id = $4
		 RETURNING id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, email_status, email_error`,
		tokenHash, newExpiry, inviteID, orgID,
	).Scan(
		&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedByID,
		&inv.ExpiresAt, &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &inv.EmailStatus, &inv.EmailError,
	)
	if err != nil {
		return nil, "", fmt.Errorf("orgs: resend invite: update: %w", err)
	}
	if err := enqueueInviteEmail(ctx, tx, &inv, deliverableToken, tokenHash); err != nil {
		return nil, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, "", fmt.Errorf("orgs: resend invite: commit: %w", err)
	}

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorUserID,
		Action:      "invite.resent",
		TargetType:  "invite",
		TargetID:    &inv.ID,
	})

	return &inv, deliverableToken, nil
}

func (s *InviteService) SendEmail(ctx context.Context, inv *Invite, token string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgs: send invite email: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := enqueueInviteEmail(ctx, tx, inv, token, hashInviteToken(token)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("orgs: send invite email: commit: %w", err)
	}
	return nil
}

func enqueueInviteEmail(ctx context.Context, tx pgx.Tx, inv *Invite, token, tokenHash string) error {
	payload, err := json.Marshal(map[string]any{
		"type": inviteEmailType,
		"to":   inv.Email,
		"template_data": map[string]any{
			"token":     token,
			"role":      inv.Role,
			"invite_id": inv.ID,
		},
	})
	if err != nil {
		return fmt.Errorf("orgs: marshal invite email payload: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, org_id)
		 VALUES ($1, 'queued', $2, $3, $4, $5)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		emailSendHandler, emailPriorityHigh, payload, inviteEmailType+":"+tokenHash, inv.OrgID,
	); err != nil {
		return fmt.Errorf("orgs: enqueue invite email (invite=%s): %w", inv.ID, err)
	}
	return nil
}

func (s *InviteService) List(ctx context.Context, orgID, status, cursor string, limit int) (*InvitePage, error) {
	filter := inviteStatusFilter(status)

	var total int
	if err := s.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM org_invites WHERE org_id = $1 "+filter,
		orgID,
	).Scan(&total); err != nil {
		return nil, fmt.Errorf("orgs: list invites: count: %w", err)
	}

	cursorCreatedAt, cursorID, err := pagination.DecodeCursor(cursor, "orgs")
	if err != nil {
		cursor = ""
	}

	var rows pgx.Rows
	if cursor == "" {
		rows, err = s.pool.Query(ctx,
			"SELECT id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, email_status, email_error "+
				"FROM org_invites WHERE org_id = $1 "+filter+
				" ORDER BY created_at ASC, id ASC LIMIT $2",
			orgID, limit+1,
		)
	} else {
		rows, err = s.pool.Query(ctx,
			"SELECT id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, email_status, email_error "+
				"FROM org_invites WHERE org_id = $1 "+filter+
				" AND (created_at, id) > ($2, $3) ORDER BY created_at ASC, id ASC LIMIT $4",
			orgID, cursorCreatedAt, cursorID, limit+1,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: list invites: %w", err)
	}
	defer rows.Close()

	var invites []Invite
	for rows.Next() {
		var inv Invite
		if err := rows.Scan(
			&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedByID,
			&inv.ExpiresAt, &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &inv.EmailStatus, &inv.EmailError,
		); err != nil {
			return nil, fmt.Errorf("orgs: list invites: scan: %w", err)
		}
		invites = append(invites, inv)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("orgs: list invites: rows: %w", err)
	}

	page := &InvitePage{Invites: invites, Total: total}
	if len(invites) == 0 {
		page.Invites = []Invite{}
	}
	if len(invites) > limit {
		page.Invites = invites[:limit]
		last := page.Invites[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func inviteStatusFilter(status string) string {
	switch status {
	case "accepted":
		return "AND accepted_at IS NOT NULL"
	case "revoked":
		return "AND revoked_at IS NOT NULL"
	case "expired":
		return "AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at <= now()"
	case "all":
		return ""
	default:
		return "AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()"
	}
}

func (s *InviteService) Revoke(ctx context.Context, orgID, actorUserID, inviteID, actorRole string) error {
	var inv Invite
	err := s.pool.QueryRow(ctx,
		`SELECT id, role, revoked_at, accepted_at FROM org_invites WHERE id = $1 AND org_id = $2`,
		inviteID, orgID,
	).Scan(&inv.ID, &inv.Role, &inv.RevokedAt, &inv.AcceptedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("orgs: revoke invite: fetch: %w", err)
	}
	if inv.RevokedAt != nil || inv.AcceptedAt != nil {
		return ErrInvalidStatus
	}
	if !CanGrantRole(actorRole, inv.Role) {
		return ErrForbidden
	}

	if _, err := s.pool.Exec(ctx,
		`UPDATE org_invites SET revoked_at = now(), revoke_reason = 'manual', updated_at = now()
		 WHERE id = $1 AND org_id = $2`,
		inviteID, orgID,
	); err != nil {
		return fmt.Errorf("orgs: revoke invite: update: %w", err)
	}

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorUserID,
		Action:      "invite.revoked",
		TargetType:  "invite",
		TargetID:    &inviteID,
	})
	return nil
}

func (s *InviteService) BatchRevoke(ctx context.Context, orgID, actorUserID string, inviteIDs []string) (int, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE org_invites
		 SET revoked_at = now(), revoke_reason = 'manual', updated_at = now()
		 WHERE id = ANY($1) AND org_id = $2 AND accepted_at IS NULL AND revoked_at IS NULL`,
		inviteIDs, orgID,
	)
	if err != nil {
		return 0, fmt.Errorf("orgs: batch revoke invites: %w", err)
	}
	count := int(tag.RowsAffected())
	if count > 0 {
		writeAuditLog(ctx, s.pool, auditEntry{
			OrgID:       orgID,
			ActorUserID: &actorUserID,
			Action:      "invite.batch_revoked",
			TargetType:  "invite",
			AfterState:  map[string]any{"count": count},
		})
	}
	return count, nil
}

func (s *InviteService) BatchResend(ctx context.Context, orgID, actorUserID, actorRole string, inviteIDs []string) ([]BatchResendItem, error) {
	results := make([]BatchResendItem, 0, len(inviteIDs))
	for _, inviteID := range inviteIDs {
		inv, token, err := s.Resend(ctx, orgID, actorUserID, actorRole, inviteID)
		if err != nil {
			if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidStatus) {
				slog.WarnContext(ctx, "orgs: batch resend: skipping invite",
					"invite_id", inviteID, "reason", err)
				continue
			}
			return nil, fmt.Errorf("orgs: batch resend invites: %w", err)
		}
		results = append(results, BatchResendItem{
			InviteID: inv.ID,
			Email:    inv.Email,
			Token:    token,
		})
	}
	return results, nil
}

func (s *InviteService) Join(ctx context.Context, req JoinOrgRequest, userID string) (*Invite, error) {
	parts := strings.SplitN(req.Token, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("invalid_token")
	}
	inviteID := parts[0]
	rawHex := parts[1]

	expectedHash := hashInviteToken(inviteID + ":" + rawHex)

	var inv Invite
	var storedHash string
	err := s.pool.QueryRow(ctx,
		`SELECT id, org_id, email, role, invited_by_user_id, expires_at, accepted_at, revoked_at, created_at, token_hash
		 FROM org_invites WHERE id = $1`,
		inviteID,
	).Scan(
		&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.InvitedByID,
		&inv.ExpiresAt, &inv.AcceptedAt, &inv.RevokedAt, &inv.CreatedAt, &storedHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("invalid_token")
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: join: fetch invite: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(expectedHash)) != 1 {
		return nil, fmt.Errorf("invalid_token")
	}
	if time.Now().After(inv.ExpiresAt) {
		return nil, fmt.Errorf("invite_expired")
	}
	if inv.RevokedAt != nil {
		return nil, fmt.Errorf("invite_revoked")
	}
	if inv.AcceptedAt != nil {
		return nil, fmt.Errorf("invite_already_accepted")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("orgs: join: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var now time.Time
	err = tx.QueryRow(ctx,
		`UPDATE org_invites
		 SET accepted_at = now(), accepted_by_user_id = $2, updated_at = now()
		 WHERE id = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()
		 RETURNING accepted_at`,
		inv.ID, userID,
	).Scan(&now)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("invite_already_accepted")
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: join: mark accepted: %w", err)
	}

	var matches bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND email_verified AND lower(email) = lower($2))`,
		userID, inv.Email,
	).Scan(&matches); err != nil {
		return nil, fmt.Errorf("orgs: join: check invite email: %w", err)
	}
	if !matches {
		return nil, fmt.Errorf("invite_email_mismatch")
	}

	var inviterRole string
	if err := tx.QueryRow(ctx,
		`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 AND status = 'active'`,
		inv.OrgID, inv.InvitedByID,
	).Scan(&inviterRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("invite_inviter_unauthorized")
		}
		return nil, fmt.Errorf("orgs: join: lookup inviter: %w", err)
	}
	if !CanGrantRole(inviterRole, inv.Role) {
		return nil, fmt.Errorf("invite_inviter_unauthorized")
	}

	projectLinked, err := inviteHasProjectInterests(ctx, tx, inv.ID)
	if err != nil {
		return nil, err
	}

	var prevRole string
	if err := tx.QueryRow(ctx,
		`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 FOR UPDATE`,
		inv.OrgID, userID,
	).Scan(&prevRole); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("orgs: join: lookup existing member: %w", err)
	}

	var effectiveRole string
	if err := tx.QueryRow(ctx,
		`INSERT INTO org_members (org_id, user_id, role, status)
		 VALUES ($1, $2, $3, 'active')
		 ON CONFLICT (org_id, user_id)
		 DO UPDATE SET role = CASE WHEN org_members.status = 'active' THEN org_members.role ELSE EXCLUDED.role END,
		               status = 'active', updated_at = now()
		 WHERE org_members.status <> 'suspended'
		 RETURNING role`,
		inv.OrgID, userID, inv.Role,
	).Scan(&effectiveRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("membership_suspended")
		}
		return nil, fmt.Errorf("orgs: join: upsert member: %w", err)
	}

	if err := sysrole.Sync(ctx, tx, inv.OrgID, userID, effectiveRole, prevRole); err != nil {
		return nil, fmt.Errorf("orgs: join: %w", err)
	}

	if projectLinked {
		if inv.InactiveProjects, err = joinLinkedProjects(ctx, tx, inv.ID, userID); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("orgs: join: commit: %w", err)
	}

	inv.AcceptedAt = &now

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       inv.OrgID,
		ActorUserID: &userID,
		Action:      "invite.accepted",
		TargetType:  "invite",
		TargetID:    &inv.ID,
		AfterState:  map[string]string{"email": inv.Email, "role": inv.Role},
	})

	return &inv, nil
}

func generateRawToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("rand read: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func hashInviteToken(payload string) string {
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
