package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/platformsettings"
)

const SignupClosedMessage = "MindForge is a private learning project and new sign-ups are by invitation only. You can request access instead."

var errSignupClosed = errors.New("signup closed")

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
