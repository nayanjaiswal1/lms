package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/platformsettings"
)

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
