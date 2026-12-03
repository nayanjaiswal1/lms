// Package platformusers is the platform owner's cross-org view of one account:
// its memberships, MFA, passkeys, plan history and sign-in trail, plus the
// support actions that cannot be done inside any single org (global suspend,
// MFA reset, force sign-out, resend verification).
//
// Every mutation is super_admin-only and writes its platform_audit_logs row in
// the same transaction as the change (platformaudit.Record).
package platformusers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/entitlements"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/mindforge/backend/internal/session"
)

const (
	actionSuspended        = "user.suspended"
	actionRestored         = "user.restored"
	actionMFAReset         = "user.mfa_reset"
	actionPasskeyRemoved   = "user.passkey_removed"
	actionSessionsRevoked  = "user.sessions_revoked"
	actionVerificationSent = "user.verification_resent"

	// Lists on the detail page are bounded: it is a support view, not an export.
	memberLimit = 100
	eventLimit  = 20
)

var (
	ErrNotFound        = errors.New("user not found")
	ErrSelf            = errors.New("cannot act on your own account")
	ErrOwner           = errors.New("cannot act on the platform owner")
	ErrNoMFA           = errors.New("user has no authenticator app set up")
	ErrNoPasskey       = errors.New("passkey not found")
	ErrAlreadyVerified = errors.New("user is already verified")
	ErrNotActive       = errors.New("user is not active")
	ErrBadStatus       = errors.New("status must be active or suspended")
)

// Service holds the dependencies of every action.
type Service struct {
	pool            *pgxpool.Pool
	admin           *authz.AdminRepo
	tiers           *entitlements.Repo
	cache           *session.Cache
	verificationTTL time.Duration
}

// New builds the service. cache may be nil (no live-session cache to flush).
func New(pool *pgxpool.Pool, cache *session.Cache, verificationTTL time.Duration) *Service {
	return &Service{
		pool: pool, admin: authz.NewAdminRepo(pool), tiers: entitlements.NewRepo(pool),
		cache: cache, verificationTTL: verificationTTL,
	}
}

// Detail is everything the support page shows about one account.
type Detail struct {
	ID              string                    `json:"id"`
	Email           string                    `json:"email"`
	Name            string                    `json:"name"`
	PlatformRole    string                    `json:"platform_role"`
	Status          string                    `json:"status"`
	StatusReason    *string                   `json:"status_reason"`
	StatusChangedAt *time.Time                `json:"status_changed_at"`
	EmailVerified   bool                      `json:"email_verified"`
	TierID          string                    `json:"tier_id"`
	CreatedAt       *time.Time                `json:"created_at"`
	LastActiveAt    *time.Time                `json:"last_active_at"`
	ActiveSessions  int                       `json:"active_sessions"`
	MFA             MFAState                  `json:"mfa"`
	Passkeys        []Passkey                 `json:"passkeys"`
	Memberships     []Membership              `json:"memberships"`
	TierHistory     []entitlements.TierChange `json:"tier_history"`
	AuthEvents      []AuthEvent               `json:"auth_events"`
}

type MFAState struct {
	Enabled           bool `json:"enabled"`
	RecoveryRemaining int  `json:"recovery_codes_remaining"`
}

type Passkey struct {
	ID         string     `json:"id"`
	Nickname   string     `json:"nickname"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type Membership struct {
	OrgID    string    `json:"org_id"`
	OrgName  string    `json:"org_name"`
	Role     string    `json:"role"`
	Status   string    `json:"status"`
	JoinedAt time.Time `json:"joined_at"`
}

type AuthEvent struct {
	Event string    `json:"event"`
	IP    *string   `json:"ip"`
	TS    time.Time `json:"ts"`
}

// Get loads the detail of one account.
func (s *Service) Get(ctx context.Context, userID string) (*Detail, error) {
	d := Detail{Passkeys: []Passkey{}, Memberships: []Membership{}, AuthEvents: []AuthEvent{}}
	err := s.pool.QueryRow(ctx,
		`SELECT id::text, email, name, platform_role, status, status_reason, status_changed_at,
		        email_verified, tier_id, created_at, last_active_at,
		        (SELECT count(DISTINCT family_id) FROM refresh_tokens
		          WHERE user_id = users.id AND revoked_at IS NULL AND rotated_at IS NULL AND expires_at > now()),
		        EXISTS(SELECT 1 FROM user_mfa WHERE user_id = users.id AND enabled_at IS NOT NULL),
		        (SELECT count(*) FROM user_mfa_recovery_codes WHERE user_id = users.id AND used_at IS NULL)
		   FROM users WHERE id = $1`, userID,
	).Scan(&d.ID, &d.Email, &d.Name, &d.PlatformRole, &d.Status, &d.StatusReason, &d.StatusChangedAt,
		&d.EmailVerified, &d.TierID, &d.CreatedAt, &d.LastActiveAt, &d.ActiveSessions,
		&d.MFA.Enabled, &d.MFA.RecoveryRemaining)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("platformusers: load user: %w", err)
	}

	if d.Passkeys, err = collect[Passkey](ctx, s.pool,
		`SELECT id::text, nickname, created_at, last_used_at FROM webauthn_credentials
		  WHERE user_id = $1 ORDER BY created_at`, userID); err != nil {
		return nil, fmt.Errorf("platformusers: passkeys: %w", err)
	}
	if d.Memberships, err = collect[Membership](ctx, s.pool,
		`SELECT o.id::text, o.name, m.role, m.status, m.joined_at
		   FROM org_members m JOIN organizations o ON o.id = m.org_id
		  WHERE m.user_id = $1 AND m.status <> 'removed' ORDER BY m.joined_at DESC LIMIT $2`, userID, memberLimit); err != nil {
		return nil, fmt.Errorf("platformusers: memberships: %w", err)
	}
	if d.AuthEvents, err = collect[AuthEvent](ctx, s.pool,
		`SELECT event, ip, ts FROM auth_events WHERE user_id = $1 ORDER BY ts DESC LIMIT $2`, userID, eventLimit); err != nil {
		return nil, fmt.Errorf("platformusers: auth events: %w", err)
	}
	if d.TierHistory, err = s.tiers.TierHistory(ctx, "user", userID); err != nil {
		return nil, fmt.Errorf("platformusers: tier history: %w", err)
	}
	return &d, nil
}

func collect[T any](ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[T])
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}

// lockTarget locks the target row and refuses the actor's own account and any
// platform owner: one owner must not be able to strip another's MFA or sessions.
func lockTarget(ctx context.Context, tx pgx.Tx, actorID, targetID string) (role string, err error) {
	if actorID == targetID {
		return "", ErrSelf
	}
	err = tx.QueryRow(ctx, `SELECT platform_role FROM users WHERE id = $1 FOR UPDATE`, targetID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("platformusers: lock user: %w", err)
	}
	if role == apimiddleware.PlatformRoleSuperAdmin {
		return "", ErrOwner
	}
	return role, nil
}

// SetStatus suspends or restores the account in every org: sessions end at
// once and no new one can start. Re-applying the current status does nothing.
func (s *Service) SetStatus(ctx context.Context, actorID, targetID, status, reason string) error {
	if status != "active" && status != "suspended" {
		return ErrBadStatus
	}
	if actorID == targetID {
		return ErrSelf
	}
	var role string
	err := s.pool.QueryRow(ctx, `SELECT platform_role FROM users WHERE id = $1`, targetID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("platformusers: read role: %w", err)
	}
	if role == apimiddleware.PlatformRoleSuperAdmin {
		return ErrOwner
	}
	changed := false
	_, err = s.admin.SetAccountStatus(ctx, targetID, status, reason, func(tx pgx.Tx, previous string) error {
		if previous == status {
			return nil
		}
		changed = true
		action := actionSuspended
		if status == "active" {
			action = actionRestored
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: action, TargetType: platformaudit.TargetUser, TargetID: targetID,
			Before: map[string]string{"status": previous}, After: map[string]string{"status": status, "reason": reason},
		})
	})
	if err != nil {
		return fmt.Errorf("platformusers: set status: %w", err)
	}
	if changed {
		s.forgetVersion(ctx, targetID)
	}
	return nil
}

// ResetMFA removes the authenticator app and its recovery codes. Passkeys are
// left in place: they are removed one by one (RemovePasskey).
func (s *Service) ResetMFA(ctx context.Context, actorID, targetID string) error {
	return s.inTx(ctx, actorID, targetID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM user_mfa WHERE user_id = $1`, targetID) // recovery codes cascade
		if err != nil {
			return fmt.Errorf("delete mfa: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNoMFA
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionMFAReset, TargetType: platformaudit.TargetUser, TargetID: targetID,
			Before: map[string]bool{"totp_enabled": true}, After: map[string]bool{"totp_enabled": false},
		})
	})
}

// RemovePasskey deletes one passkey of the account.
func (s *Service) RemovePasskey(ctx context.Context, actorID, targetID, credentialID string) error {
	return s.inTx(ctx, actorID, targetID, func(tx pgx.Tx) error {
		var nickname string
		err := tx.QueryRow(ctx,
			`DELETE FROM webauthn_credentials WHERE id = $1 AND user_id = $2 RETURNING nickname`,
			credentialID, targetID).Scan(&nickname)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoPasskey
		}
		if err != nil {
			return fmt.Errorf("delete passkey: %w", err)
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionPasskeyRemoved, TargetType: platformaudit.TargetUser, TargetID: targetID,
			Before: map[string]string{"passkey_id": credentialID, "nickname": nickname},
		})
	})
}

// RevokeSessions signs the account out everywhere.
func (s *Service) RevokeSessions(ctx context.Context, actorID, targetID string) error {
	err := s.inTx(ctx, actorID, targetID, func(tx pgx.Tx) error {
		if err := session.RevokeUserSessions(ctx, tx, targetID); err != nil {
			return err
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionSessionsRevoked, TargetType: platformaudit.TargetUser, TargetID: targetID,
		})
	})
	if err == nil {
		s.forgetVersion(ctx, targetID)
	}
	return err
}

// ResendVerification queues a fresh verification email for an unverified,
// active account.
func (s *Service) ResendVerification(ctx context.Context, actorID, targetID string) error {
	return s.inTx(ctx, actorID, targetID, func(tx pgx.Tx) error {
		var email, status string
		var verified bool
		if err := tx.QueryRow(ctx, `SELECT email, status, email_verified FROM users WHERE id = $1`, targetID).
			Scan(&email, &status, &verified); err != nil {
			return fmt.Errorf("read user: %w", err)
		}
		if verified {
			return ErrAlreadyVerified
		}
		if status != "active" {
			return ErrNotActive
		}
		if err := auth.QueueVerificationEmail(ctx, tx, s.verificationTTL, targetID, email); err != nil {
			return err
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: actionVerificationSent, TargetType: platformaudit.TargetUser, TargetID: targetID,
		})
	})
}

// inTx runs fn in a transaction after locking the target; the audit row fn
// writes commits or rolls back with the change.
func (s *Service) inTx(ctx context.Context, actorID, targetID string, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("platformusers: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if _, err := lockTarget(ctx, tx, actorID, targetID); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		if isDomain(err) {
			return err
		}
		return fmt.Errorf("platformusers: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("platformusers: commit: %w", err)
	}
	return nil
}

func (s *Service) forgetVersion(ctx context.Context, userID string) {
	if s.cache != nil {
		s.cache.InvalidateVersionCache(ctx, userID)
	}
}

func isDomain(err error) bool {
	for _, e := range []error{ErrNotFound, ErrSelf, ErrOwner, ErrNoMFA, ErrNoPasskey, ErrAlreadyVerified, ErrNotActive, ErrBadStatus} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}
