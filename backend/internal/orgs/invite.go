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
	"github.com/mindforge/backend/internal/pagination"
)

// emailSendHandler / emailPriorityHigh / inviteEmailType mirror
// handlers.HandlerEmailSend, jobs.PriorityHigh and the EmailHandler "org_invite"
// case; duplicated as constants because internal/jobs/handlers imports this
// package (same reason as internal/auth's emailSendHandler).
const (
	emailSendHandler  = "email.send"
	emailPriorityHigh = 2
	inviteEmailType   = "org_invite"
)

// InviteService manages org invites.
type InviteService struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

func NewInviteService(pool *pgxpool.Pool, cfg *config.Config) *InviteService {
	return &InviteService{pool: pool, cfg: cfg}
}

// Create validates and issues an invite for email with the given role.
// The returned Invite does not expose token_hash; the raw token must be
// fetched separately or embedded in the creation response (not stored here).
func (s *InviteService) Create(ctx context.Context, orgID, actorUserID, actorRole string, req CreateInviteRequest) (*Invite, string, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" {
		return nil, "", fmt.Errorf("invalid_email")
	}
	if !CanGrantRole(actorRole, req.Role) {
		return nil, "", ErrForbidden
	}

	// Check if target email is already an active member.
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

	// Insert with a placeholder hash first to obtain the invite ID, then update with the
	// real hash (which includes the invite ID in the payload for uniqueness).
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

	// Generate raw token and compute hash including the now-known invite ID.
	rawToken, err := generateRawToken()
	if err != nil {
		// Best-effort cleanup; leave the row with placeholder hash, which is effectively unusable.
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

// Resend regenerates the token and resets expires_at for an existing pending invite.
func (s *InviteService) Resend(ctx context.Context, orgID, actorUserID, actorRole, inviteID string) (*Invite, string, error) {
	// Fetch existing invite to verify ownership and state.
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

	// The token rotation and the job that mails the new link commit together:
	// a rotated token whose email was never queued would leave the old link
	// dead and the new one undelivered.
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

// SendEmail queues the email that delivers a freshly created invite. Create
// leaves delivery to its caller because the invite.bulk job sends through its
// own paced sender; the single-invite endpoint uses this instead.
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

// enqueueInviteEmail queues the "org_invite" email.send job that delivers a
// (re)issued invite link. Resend used to rotate the token and return it to a
// caller that discarded it, so no email ever went out. Keyed on the token hash
// so a retried request cannot queue the same link twice.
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

// List returns a cursor-paginated list of invites for an org, optionally filtered by status.
// status values: "pending" (default), "accepted", "revoked", "expired", "all".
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

// inviteStatusFilter returns the SQL WHERE fragment (starting with AND) for a given invite
// status filter. The returned string is safe to concatenate directly into a query because
// all possible outputs are statically defined — no user input is ever injected.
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
	default: // "pending" or empty
		return "AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now()"
	}
}

// Revoke sets revoked_at=now() on a pending invite.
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

// BatchRevoke revokes multiple pending invites atomically (single UPDATE).
// Returns the count of actually revoked rows; rows already accepted or revoked are silently skipped.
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

// BatchResend regenerates tokens and resets expires_at for multiple pending invites.
// Returns per-invite results for successfully resent invites only.
// ErrNotFound and ErrInvalidStatus are non-fatal and logged with a warning.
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

// Join accepts an invite token, validates it fully, and upserts the user as a member.
func (s *InviteService) Join(ctx context.Context, req JoinOrgRequest, userID string) (*Invite, error) {
	// Token format: "invite_id:raw_hex"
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

	// Claim the invite inside the tx: the pre-checks above ran without a lock,
	// so two concurrent Joins on one token could both pass them. Only the
	// UPDATE that flips accepted_at from NULL wins.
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

	// Every invite is bound to the invited email: a forwarded or leaked link
	// must not let a different account take the seat. Login requires a
	// verified email, but check the flag anyway so an unverified account can
	// never claim an address it has not proven.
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

	// Inviter authority is re-checked at redemption: a demoted, suspended or
	// removed inviter's outstanding links must not still grant their old reach.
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

	// Project-linked invites additionally carry project interests to join.
	projectLinked, err := inviteHasProjectInterests(ctx, tx, inv.ID)
	if err != nil {
		return nil, err
	}

	// The label before this join (if any membership row exists), so a
	// re-activated member who takes the invite's role loses the system role
	// mapped from their old label. Locked so the upsert below reads the same row.
	var prevRole string
	if err := tx.QueryRow(ctx,
		`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 FOR UPDATE`,
		inv.OrgID, userID,
	).Scan(&prevRole); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("orgs: join: lookup existing member: %w", err)
	}

	// Never demote: an already-active member keeps their current role (an
	// admin clicking a learner invite stays admin). Only a new or inactive
	// membership takes the invite's role.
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

// ─── token helpers ─────────────────────────────────────────────────────────────

// generateRawToken produces 32 random bytes encoded as a hex string.
// The caller constructs the full token payload as "invite_id:rawHex" before hashing.
func generateRawToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("rand read: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// hashInviteToken returns the hex-encoded SHA-256 of the full token payload (invite_id:raw_hex).
func hashInviteToken(payload string) string {
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
