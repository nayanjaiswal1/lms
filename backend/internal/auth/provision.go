package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/platformsettings"
)

// FindOrCreateUserByEmail returns the ID of the user with the given email,
// creating a minimal passwordless account if none exists, and ensures that
// user holds a membership in orgID: a new one is created as an active
// 'learner' with the mapped RBAC member role; an existing one (any label or
// status) is left exactly as it is.
//
// This is the account-creation path for flows where the caller already has
// out-of-band proof of email ownership (an accepted, unexpired invite token)
// instead of a provider identity — the same trust assumption
// findOrCreateSocialUser (social.go) makes for a provider-verified email, but
// keyed directly by email since there is no social_accounts row to fast-path
// through. Kept as its own function rather than folded into
// findOrCreateSocialUser: that one's primary lookup key is
// (provider, provider_uid), this one's is email; forcing a shared signature
// would cost more in cs than it saves in duplicated lines.
// SignupClosedMessage is shown when closed sign-ups turn a new email away.
const SignupClosedMessage = "MindForge is a private learning project and new sign-ups are by invitation only. You can request access instead."

// errSignupClosed stops a first-time sign-in (password or social) for an email
// that closed sign-ups reject and that holds no pending invite.
var errSignupClosed = errors.New("signup closed")

// CanCreateAccount reports whether email may create a new account: sign-ups
// are open or the email is allowlisted (config.SignupAllowlisted), or someone has
// invited it — a pending, unexpired org or group invitation — so closing
// sign-ups never breaks the invite flow.
func CanCreateAccount(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config, email string) (bool, error) {
	closed, err := platformsettings.SignupClosed(ctx, pool, cfg.SignupMode)
	if err != nil {
		return false, fmt.Errorf("auth: signup mode: %w", err)
	}
	if !closed || cfg.SignupAllowlisted(email) {
		return true, nil
	}
	var invited bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM org_invites
		                WHERE email = $1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > now())
		     OR EXISTS(SELECT 1 FROM group_invitations
		                WHERE email = $1 AND accepted_at IS NULL AND declined_at IS NULL AND expires_at > now())`,
		email,
	).Scan(&invited); err != nil {
		return false, fmt.Errorf("auth: check pending invite: %w", err)
	}
	return invited, nil
}

func FindOrCreateUserByEmail(ctx context.Context, pool *pgxpool.Pool, orgID, email, name string) (userID string, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("auth: find or create user: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&userID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if err = tx.QueryRow(ctx,
			`INSERT INTO users (email, name, email_verified) VALUES ($1, $2, true) RETURNING id`,
			email, name,
		).Scan(&userID); err != nil {
			return "", fmt.Errorf("auth: find or create user: insert user: %w", err)
		}
	case err != nil:
		return "", fmt.Errorf("auth: find or create user: lookup: %w", err)
	}

	var inserted bool
	err = tx.QueryRow(ctx,
		`INSERT INTO org_members (org_id, user_id, role, status)
		 VALUES ($1, $2, 'learner', 'active')
		 ON CONFLICT (org_id, user_id) DO NOTHING
		 RETURNING true`,
		orgID, userID,
	).Scan(&inserted)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("auth: find or create user: upsert org membership: %w", err)
	}
	// Callers must invalidate the (user, org) permission cache after this
	// returns: a permission check made while the user was not yet a member may
	// have cached an empty set.
	if inserted {
		if err = sysrole.Sync(ctx, tx, orgID, userID, "learner", ""); err != nil {
			return "", fmt.Errorf("auth: find or create user: %w", err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("auth: find or create user: commit: %w", err)
	}
	return userID, nil
}
