package entitlements

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/mindforge/backend/internal/platformsettings"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) UserTier(ctx context.Context, userID string) (string, error) {
	var tierID string
	if err := r.pool.QueryRow(ctx, `SELECT tier_id FROM users WHERE id = $1`, userID).Scan(&tierID); err != nil {
		return "", fmt.Errorf("entitlements: user tier: %w", err)
	}
	return tierID, nil
}

func (r *Repo) OrgTier(ctx context.Context, orgID string) (string, error) {
	var tierID string
	if err := r.pool.QueryRow(ctx, `SELECT tier_id FROM organizations WHERE id = $1`, orgID).Scan(&tierID); err != nil {
		return "", fmt.Errorf("entitlements: org tier: %w", err)
	}
	return tierID, nil
}

func (r *Repo) TierName(ctx context.Context, tierID string) (string, error) {
	var name string
	if err := r.pool.QueryRow(ctx, `SELECT name FROM pricing_tiers WHERE id = $1`, tierID).Scan(&name); err != nil {
		return "", fmt.Errorf("entitlements: tier name: %w", err)
	}
	return name, nil
}

func (r *Repo) TierAudience(ctx context.Context, tierID string) (string, error) {
	var audience string
	if err := r.pool.QueryRow(ctx, `SELECT audience FROM pricing_tiers WHERE id = $1`, tierID).Scan(&audience); err != nil {
		return "", fmt.Errorf("entitlements.TierAudience: %w", err)
	}
	return audience, nil
}

var tierTables = map[string]string{accountKindUser: "users", accountKindOrg: "organizations"}

func (r *Repo) ApplyTierChanges(ctx context.Context, kind string, ids []string, tierID, reason, changedBy string) (int, error) {
	table, ok := tierTables[kind]
	if !ok {
		return 0, fmt.Errorf("entitlements: unknown account kind %q", kind)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("entitlements: begin tier change: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT id::text, tier_id FROM `+table+` WHERE id = ANY($1::uuid[]) FOR UPDATE`, ids)
	if err != nil {
		return 0, fmt.Errorf("entitlements: lock accounts: %w", err)
	}
	found := 0
	changedIDs, oldTiers := []string{}, []string{}
	for rows.Next() {
		var id, old string
		if err := rows.Scan(&id, &old); err != nil {
			rows.Close()
			return 0, fmt.Errorf("entitlements: scan account: %w", err)
		}
		found++
		if old != tierID {
			changedIDs, oldTiers = append(changedIDs, id), append(oldTiers, old)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("entitlements: lock accounts: %w", err)
	}
	if found != len(ids) {
		return 0, ErrUnknownAccount
	}
	if len(changedIDs) == 0 {
		return 0, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE `+table+` SET tier_id = $2, updated_at = now() WHERE id = ANY($1::uuid[])`, changedIDs, tierID); err != nil {
		return 0, fmt.Errorf("entitlements: set %s tier: %w", kind, err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO account_tier_changes (account_kind, account_id, old_tier_id, new_tier_id, reason, changed_by)
		 SELECT $1, c.id, c.old_tier, $2, $3, $4 FROM unnest($5::uuid[], $6::text[]) AS c(id, old_tier)`,
		kind, tierID, reason, changedBy, changedIDs, oldTiers,
	); err != nil {
		return 0, fmt.Errorf("entitlements: audit tier change: %w", err)
	}
	action, targetType := actionUserTierChanged, platformaudit.TargetUser
	if kind == accountKindOrg {
		action, targetType = actionOrgTierChanged, platformaudit.TargetOrg
	}
	for i, id := range changedIDs {
		if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: changedBy, Action: action, TargetType: targetType, TargetID: id,
			Before: map[string]string{"tier_id": oldTiers[i]}, After: map[string]string{"tier_id": tierID},
		}); err != nil {
			return 0, fmt.Errorf("entitlements: audit tier change: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("entitlements: commit tier change: %w", err)
	}
	return len(changedIDs), nil
}

func ReplaceTierTx(ctx context.Context, tx pgx.Tx, kind, accountID, from, to, reason string) (bool, error) {
	table, ok := tierTables[kind]
	if !ok {
		return false, fmt.Errorf("entitlements: unknown account kind %q", kind)
	}
	if from == to {
		return false, nil
	}
	tag, err := tx.Exec(ctx, `UPDATE `+table+` SET tier_id = $3, updated_at = now() WHERE id = $1 AND tier_id = $2`, accountID, from, to)
	if err != nil {
		return false, fmt.Errorf("entitlements: replace %s tier: %w", kind, err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO account_tier_changes (account_kind, account_id, old_tier_id, new_tier_id, reason) VALUES ($1, $2, $3, $4, $5)`,
		kind, accountID, from, to, reason); err != nil {
		return false, fmt.Errorf("entitlements: audit tier change: %w", err)
	}
	return true, nil
}

func (r *Repo) TierHistory(ctx context.Context, kind, accountID string) ([]TierChange, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.old_tier_id, c.new_tier_id, COALESCE(ot.name, c.old_tier_id), COALESCE(nt.name, c.new_tier_id),
		        c.reason, COALESCE(u.name, ''), c.changed_at
		 FROM account_tier_changes c
		 LEFT JOIN pricing_tiers ot ON ot.id = c.old_tier_id
		 LEFT JOIN pricing_tiers nt ON nt.id = c.new_tier_id
		 LEFT JOIN users u ON u.id = c.changed_by
		 WHERE c.account_kind = $1 AND c.account_id = $2::uuid
		 ORDER BY c.changed_at DESC LIMIT $3`,
		kind, accountID, tierHistoryLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("entitlements: tier history: %w", err)
	}
	defer rows.Close()
	out := []TierChange{}
	for rows.Next() {
		var c TierChange
		if err := rows.Scan(&c.OldTierID, &c.NewTierID, &c.OldTierName, &c.NewTierName, &c.Reason, &c.ChangedByName, &c.ChangedAt); err != nil {
			return nil, fmt.Errorf("entitlements: scan tier change: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) SearchUsers(ctx context.Context, query string, limit int) ([]AccountUser, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id::text, u.email, u.name, u.tier_id, COALESCE(t.name, u.tier_id), u.max_sessions
		 FROM users u LEFT JOIN pricing_tiers t ON t.id = u.tier_id
		 WHERE u.email ILIKE '%' || $1 || '%' OR u.name ILIKE '%' || $1 || '%'
		 ORDER BY u.email LIMIT $2`,
		escapeLike(query), limit,
	)
	if err != nil {
		return nil, fmt.Errorf("entitlements: search users: %w", err)
	}
	defer rows.Close()
	out := []AccountUser{}
	for rows.Next() {
		var u AccountUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.TierID, &u.TierName, &u.SessionLimitOverride); err != nil {
			return nil, fmt.Errorf("entitlements: scan user: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *Repo) SetSessionLimitOverride(ctx context.Context, userID string, limit *int, actorID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("entitlements: begin session limit: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var old *int
	err = tx.QueryRow(ctx, `SELECT max_sessions FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnknownAccount
	}
	if err != nil {
		return fmt.Errorf("entitlements: lock user: %w", err)
	}
	if (old == nil && limit == nil) || (old != nil && limit != nil && *old == *limit) {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET max_sessions = $2, updated_at = now() WHERE id = $1`, userID, limit); err != nil {
		return fmt.Errorf("entitlements: set session limit: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: actorID, Action: actionSessionLimitChanged,
		TargetType: platformaudit.TargetUser, TargetID: userID,
		Before: map[string]*int{"max_sessions": old}, After: map[string]*int{"max_sessions": limit},
	}); err != nil {
		return fmt.Errorf("entitlements: audit session limit: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("entitlements: commit session limit: %w", err)
	}
	return nil
}

var likeEscaper = strings.NewReplacer(`\`, `\`, `%`, `\%`, `_`, `\_`)

func escapeLike(s string) string { return likeEscaper.Replace(s) }

func (r *Repo) GateMap(ctx context.Context, tierID string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT feature_key, bool_value FROM plan_limits WHERE tier_id = $1 AND kind = 'gate'`,
		tierID,
	)
	if err != nil {
		return nil, fmt.Errorf("entitlements: gate map: %w", err)
	}
	defer rows.Close()
	gates := map[string]bool{}
	for rows.Next() {
		var key string
		var enabled bool
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, fmt.Errorf("entitlements: scan gate: %w", err)
		}
		gates[key] = enabled
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("entitlements: gate rows: %w", err)
	}
	return gates, nil
}

func (r *Repo) QuotaLimit(ctx context.Context, tierID, featureKey string) (limit int, period string, found bool, err error) {
	err = r.pool.QueryRow(ctx,
		`SELECT numeric_value, period FROM plan_limits WHERE tier_id = $1 AND feature_key = $2 AND kind = 'quota'`,
		tierID, featureKey,
	).Scan(&limit, &period)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", false, nil
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("entitlements: quota limit: %w", err)
	}
	return limit, period, true, nil
}

func (r *Repo) FirstUnlockingTiers(ctx context.Context, audience string) (map[string]UnlockingTier, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (pl.feature_key) pl.feature_key, t.name, NOT t.cta_disabled OR (sold.enabled AND EXISTS (
		        SELECT 1 FROM subscription_prices sp WHERE sp.tier_id = t.id AND sp.active)) AS on_sale
		 FROM plan_limits pl
		 JOIN pricing_tiers t ON t.id = pl.tier_id
		 CROSS JOIN LATERAL (SELECT COALESCE((SELECT (value::jsonb ->> 'enabled')::boolean FROM platform_settings WHERE key = '`+platformsettings.KeySubscriptions+`'), false) AS enabled) sold
		 WHERE t.audience = $1 AND pl.kind = 'gate' AND pl.bool_value = true
		 ORDER BY pl.feature_key, on_sale DESC, t.position ASC`,
		audience,
	)
	if err != nil {
		return nil, fmt.Errorf("entitlements: first unlocking tiers: %w", err)
	}
	defer rows.Close()
	tiers := map[string]UnlockingTier{}
	for rows.Next() {
		var key string
		var tier UnlockingTier
		if err := rows.Scan(&key, &tier.Name, &tier.OnSale); err != nil {
			return nil, fmt.Errorf("entitlements: scan unlocking tier: %w", err)
		}
		tiers[key] = tier
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("entitlements: unlocking tier rows: %w", err)
	}
	return tiers, nil
}

func (r *Repo) ListPlanLimits(ctx context.Context, tierID string) ([]PlanLimit, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT tier_id, feature_key, kind, bool_value, numeric_value, period, updated_at
		 FROM plan_limits WHERE tier_id = $1 ORDER BY feature_key`,
		tierID,
	)
	if err != nil {
		return nil, fmt.Errorf("entitlements: list plan limits: %w", err)
	}
	defer rows.Close()

	out := []PlanLimit{}
	for rows.Next() {
		var pl PlanLimit
		if err := rows.Scan(&pl.TierID, &pl.FeatureKey, &pl.Kind, &pl.BoolValue, &pl.NumericValue, &pl.Period, &pl.UpdatedAt); err != nil {
			return nil, fmt.Errorf("entitlements: scan plan limit: %w", err)
		}
		out = append(out, pl)
	}
	return out, rows.Err()
}

func (r *Repo) UpsertPlanLimit(ctx context.Context, pl PlanLimit, updatedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("entitlements: begin plan limit: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var before *PlanLimit
	var old PlanLimit
	err = tx.QueryRow(ctx,
		`SELECT kind, bool_value, numeric_value, period FROM plan_limits WHERE tier_id = $1 AND feature_key = $2 FOR UPDATE`,
		pl.TierID, pl.FeatureKey,
	).Scan(&old.Kind, &old.BoolValue, &old.NumericValue, &old.Period)
	switch {
	case err == nil:
		before = &old
	case !errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("entitlements: read plan limit: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO plan_limits (tier_id, feature_key, kind, bool_value, numeric_value, period, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		 ON CONFLICT (tier_id, feature_key) DO UPDATE
		   SET kind = EXCLUDED.kind, bool_value = EXCLUDED.bool_value, numeric_value = EXCLUDED.numeric_value,
		       period = EXCLUDED.period, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		pl.TierID, pl.FeatureKey, pl.Kind, pl.BoolValue, pl.NumericValue, pl.Period, updatedBy,
	); err != nil {
		return fmt.Errorf("entitlements: upsert plan limit: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: updatedBy, Action: actionPlanLimitSet,
		TargetType: platformaudit.TargetPlanLimit, TargetID: pl.TierID + "/" + pl.FeatureKey,
		Before: before, After: pl,
	}); err != nil {
		return fmt.Errorf("entitlements: audit plan limit: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("entitlements: commit plan limit: %w", err)
	}
	return nil
}

func currentMonthBounds() (start, end time.Time) {
	now := time.Now().UTC()
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end = start.AddDate(0, 1, 0)
	return start, end
}

func (r *Repo) GetMonthlySecondsUsed(ctx context.Context, accountID, featureKey string) (int64, error) {
	start, _ := currentMonthBounds()
	var used int64
	err := r.pool.QueryRow(ctx,
		`SELECT used_count FROM usage_counters WHERE account_id = $1 AND feature_key = $2 AND period_start = $3`,
		accountID, featureKey, start,
	).Scan(&used)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("entitlements: get monthly usage: %w", err)
	}
	return used, nil
}

func (r *Repo) AddMonthlySeconds(ctx context.Context, accountID, featureKey string, seconds int64) error {
	if seconds <= 0 {
		return nil
	}
	start, end := currentMonthBounds()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO usage_counters (account_id, feature_key, period_start, period_end, used_count, updated_at)
		 VALUES ($1, $2, $3, $4, $5, now())
		 ON CONFLICT (account_id, feature_key, period_start) DO UPDATE
		   SET used_count = usage_counters.used_count + EXCLUDED.used_count, updated_at = now()`,
		accountID, featureKey, start, end, seconds,
	)
	if err != nil {
		return fmt.Errorf("entitlements: add monthly seconds: %w", err)
	}
	return nil
}
