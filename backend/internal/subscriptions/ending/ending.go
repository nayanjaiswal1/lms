package ending

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/entitlements/accounttier"
)

const (
	HandlerCancel = "subscriptions.cancel"

	cancelPriority = 2
)

func AccountTx(ctx context.Context, tx pgx.Tx, kind, accountID string) error {
	rows, err := tx.Query(ctx,
		`SELECT id::text, provider, COALESCE(provider_ref, ''), granted_tier_id, previous_tier_id
		   FROM subscriptions
		  WHERE ended_at IS NULL AND ((user_id = $1::uuid AND $2 = '`+accounttier.KindUser+`') OR (org_id = $1::uuid AND $2 = '`+accounttier.KindOrg+`'))
		    FOR UPDATE`, accountID, kind)
	if err != nil {
		return fmt.Errorf("ending: read subscriptions: %w", err)
	}
	type row struct {
		ID, Provider, Ref string
		Granted, Previous *string
	}
	open, err := pgx.CollectRows(rows, pgx.RowToStructByPos[row])
	if err != nil {
		return fmt.Errorf("ending: read subscriptions: %w", err)
	}
	for _, sub := range open {
		if err := QueueCancelTx(ctx, tx, sub.Provider, sub.Ref); err != nil {
			return err
		}
		if err := RestoreTierTx(ctx, tx, kind, accountID, sub.Granted, sub.Previous); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE subscriptions SET status = 'canceled', ended_at = now(), past_due_since = NULL, pending_price_id = NULL,
			        granted_tier_id = NULL, updated_at = now() WHERE id = $1`, sub.ID); err != nil {
			return fmt.Errorf("ending: close subscription: %w", err)
		}
	}
	return nil
}

func RestoreTierTx(ctx context.Context, tx pgx.Tx, kind, accountID string, granted, previous *string) error {
	if granted == nil || previous == nil {
		return nil
	}
	_, err := accounttier.ReplaceTx(ctx, tx, kind, accountID, *granted, *previous, "subscription ended")
	return err
}

func QueueCancelTx(ctx context.Context, tx pgx.Tx, provider, ref string) error {
	if ref == "" {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, max_retries)
		 VALUES ($1, 'queued', $2, jsonb_build_object('provider', $3::text, 'ref', $4::text), 'subscription-cancel:' || $3::text || ':' || $4::text, 10)
		 ON CONFLICT (idempotency_key) DO NOTHING`, HandlerCancel, cancelPriority, provider, ref); err != nil {
		return fmt.Errorf("ending: queue gateway cancel: %w", err)
	}
	return nil
}
