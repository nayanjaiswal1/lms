// Package platformsettings holds platform-wide switches a super_admin changes
// from the UI. Today that is the sign-up mode; SIGNUP_MODE only supplies the
// value until someone saves one.
package platformsettings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
)

const keySignupMode = "signup_mode"

// SignupMode returns the saved sign-up mode, or fallback (SIGNUP_MODE) when
// none was saved yet. Read per request: it is one primary-key lookup, and every
// replica sees a switch at once.
func SignupMode(ctx context.Context, pool *pgxpool.Pool, fallback string) (string, error) {
	var mode string
	err := pool.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key = $1`, keySignupMode).Scan(&mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return fallback, nil
	}
	if err != nil {
		return "", fmt.Errorf("platformsettings: signup mode: %w", err)
	}
	return mode, nil
}

// SignupClosed reports whether new accounts need an allowlisted email or an invite.
func SignupClosed(ctx context.Context, pool *pgxpool.Pool, fallback string) (bool, error) {
	mode, err := SignupMode(ctx, pool, fallback)
	return mode == config.SignupModeClosed, err
}

// SetSignupMode saves mode (open or closed; the table CHECK enforces it).
func SetSignupMode(ctx context.Context, pool *pgxpool.Pool, mode, userID string) error {
	if _, err := pool.Exec(ctx,
		`INSERT INTO platform_settings (key, value, updated_by) VALUES ($1, $2, $3)
		 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		keySignupMode, mode, userID,
	); err != nil {
		return fmt.Errorf("platformsettings: set signup mode: %w", err)
	}
	return nil
}
