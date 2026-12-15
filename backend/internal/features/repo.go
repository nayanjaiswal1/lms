package features

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

type configVersions struct {
	Global, Org, User int64
}

func (r *Repo) ConfigVersions(ctx context.Context, userID, orgID string) (configVersions, error) {
	var v configVersions
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE((SELECT version FROM feature_config_versions WHERE scope = 'global'), 0),
		        COALESCE((SELECT version FROM feature_config_versions WHERE scope = 'org' AND scope_id = NULLIF($2, '')::uuid), 0),
		        COALESCE((SELECT version FROM feature_config_versions WHERE scope = 'user' AND scope_id = $1::uuid), 0)`,
		userID, orgID,
	).Scan(&v.Global, &v.Org, &v.User)
	if err != nil {
		return configVersions{}, fmt.Errorf("features: config versions: %w", err)
	}
	return v, nil
}

func (r *Repo) GrantedFeatureKeys(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.code FROM user_permission_overrides upo
		 JOIN permissions p ON p.id = upo.permission_id AND p.is_active = true
		 WHERE upo.user_id = $1 AND p.code LIKE 'features.%'`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("features: granted keys: %w", err)
	}
	defer rows.Close()

	keys := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("features: scan granted key: %w", err)
		}

		key := code[9:]
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("features: granted keys: %w", err)
	}
	return keys, nil
}

func (r *Repo) EntitledUserIDs(ctx context.Context, featureKey string) ([]EntitledUser, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (u.id) u.id, upo.org_id, u.email, u.name,
		        COALESCE(up.timezone, 'UTC'), up.notifications
		   FROM user_permission_overrides upo
		   JOIN permissions p ON p.id = upo.permission_id AND p.is_active = true
		   JOIN users u ON u.id = upo.user_id AND u.email <> '' AND u.status = 'active'
		   LEFT JOIN user_profiles up ON up.user_id = u.id
		  WHERE p.code = 'features.' || $1
		    AND `+previewAllowsSQL("$1", "u.id")+`
		  ORDER BY u.id, upo.granted_at DESC`,
		featureKey,
	)
	if err != nil {
		return nil, fmt.Errorf("features: entitled user ids: %w", err)
	}
	defer rows.Close()

	out := []EntitledUser{}
	for rows.Next() {
		var eu EntitledUser
		var notifRaw []byte
		if err := rows.Scan(&eu.UserID, &eu.OrgID, &eu.Email, &eu.Name, &eu.Timezone, &notifRaw); err != nil {
			return nil, fmt.Errorf("features: scan entitled user: %w", err)
		}
		if len(notifRaw) > 0 {
			if err := json.Unmarshal(notifRaw, &eu.Notifications); err != nil {
				return nil, fmt.Errorf("features: unmarshal notifications: %w", err)
			}
		}
		out = append(out, eu)
	}
	return out, rows.Err()
}

func (r *Repo) PreviewKeys(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT f.feature_key, bool_or(m.user_id IS NOT NULL OR f.rollout_pct > feature_rollout_bucket($1, f.feature_key))
		   FROM feature_group_features f
		   LEFT JOIN feature_group_members m ON m.group_slug = f.group_slug AND m.user_id = $1
		  GROUP BY f.feature_key`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("features: preview keys: %w", err)
	}
	defer rows.Close()

	keys := map[string]bool{}
	for rows.Next() {
		var key string
		var member bool
		if err := rows.Scan(&key, &member); err != nil {
			return nil, fmt.Errorf("features: scan preview key: %w", err)
		}
		keys[key] = member
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("features: preview keys: %w", err)
	}
	return keys, nil
}

func previewMemberSQL(keyExpr, userExpr string) string {
	return fmt.Sprintf(`EXISTS (SELECT 1 FROM feature_group_features gf
	         WHERE gf.feature_key = %[1]s
	           AND (gf.rollout_pct > feature_rollout_bucket(%[2]s, gf.feature_key)
	                OR EXISTS (SELECT 1 FROM feature_group_members gm
	                            WHERE gm.group_slug = gf.group_slug AND gm.user_id = %[2]s)))`, keyExpr, userExpr)
}

func previewAllowsSQL(keyExpr, userExpr string) string {
	return fmt.Sprintf(`(NOT EXISTS (SELECT 1 FROM feature_group_features WHERE feature_key = %s) OR %s)`,
		keyExpr, previewMemberSQL(keyExpr, userExpr))
}

func (r *Repo) OrgFeatureOverrides(ctx context.Context, orgID string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT feature_key, enabled FROM org_feature_flags WHERE org_id = $1`,
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("features: org feature overrides: %w", err)
	}
	defer rows.Close()

	overrides := map[string]bool{}
	for rows.Next() {
		var key string
		var enabled bool
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, fmt.Errorf("features: scan org feature override: %w", err)
		}
		overrides[key] = enabled
	}
	return overrides, rows.Err()
}

func (r *Repo) SetOrgFeatureFlag(ctx context.Context, orgID, featureKey string, enabled bool, updatedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("features: set org feature flag: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var before *bool
	if err := tx.QueryRow(ctx,
		`SELECT enabled FROM org_feature_flags WHERE org_id = $1 AND feature_key = $2 FOR UPDATE`,
		orgID, featureKey,
	).Scan(&before); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("features: read org feature flag: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, now())
		 ON CONFLICT (org_id, feature_key) DO UPDATE
		   SET enabled = EXCLUDED.enabled, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		orgID, featureKey, enabled, updatedBy,
	); err != nil {
		return fmt.Errorf("features: set org feature flag: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: updatedBy, Action: actionOrgFeatureSet,
		TargetType: platformaudit.TargetOrgFeature, TargetID: orgID + "/" + featureKey,
		Before: map[string]*bool{"enabled": before}, After: map[string]bool{"enabled": enabled},
	}); err != nil {
		return fmt.Errorf("features: audit org feature flag: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("features: set org feature flag: commit: %w", err)
	}
	return nil
}

func (r *Repo) ClearOrgFeatureFlag(ctx context.Context, orgID, featureKey, actorID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("features: clear org feature flag: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var before bool
	err = tx.QueryRow(ctx,
		`DELETE FROM org_feature_flags WHERE org_id = $1 AND feature_key = $2 RETURNING enabled`,
		orgID, featureKey,
	).Scan(&before)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("features: clear org feature flag: %w", err)
	}
	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: actorID, Action: actionOrgFeatureCleared,
		TargetType: platformaudit.TargetOrgFeature, TargetID: orgID + "/" + featureKey,
		Before: map[string]bool{"enabled": before},
	}); err != nil {
		return fmt.Errorf("features: audit org feature flag: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("features: clear org feature flag: commit: %w", err)
	}
	return nil
}

func (r *Repo) requireOrg(ctx context.Context, orgID string) error {
	if _, err := uuid.Parse(orgID); err != nil {
		return ErrOrgNotFound
	}
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM organizations WHERE id = $1)`, orgID).Scan(&exists); err != nil {
		return fmt.Errorf("features: find org: %w", err)
	}
	if !exists {
		return ErrOrgNotFound
	}
	return nil
}

func (r *Repo) UserFeatureOverrides(ctx context.Context, orgID, userID string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT feature_key, enabled FROM user_feature_flags WHERE org_id = $1 AND user_id = $2`,
		orgID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("features: user feature overrides: %w", err)
	}
	defer rows.Close()

	overrides := map[string]bool{}
	for rows.Next() {
		var key string
		var enabled bool
		if err := rows.Scan(&key, &enabled); err != nil {
			return nil, fmt.Errorf("features: scan user feature override: %w", err)
		}
		overrides[key] = enabled
	}
	return overrides, rows.Err()
}

func (r *Repo) SetUserFeatureFlag(ctx context.Context, orgID, userID, featureKey string, enabled bool, updatedBy string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_feature_flags (org_id, user_id, feature_key, enabled, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, $5, now())
		 ON CONFLICT (org_id, user_id, feature_key) DO UPDATE
		   SET enabled = EXCLUDED.enabled, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		orgID, userID, featureKey, enabled, updatedBy,
	)
	if err != nil {
		return fmt.Errorf("features: set user feature flag: %w", err)
	}
	return nil
}

func (r *Repo) ClearUserFeatureFlag(ctx context.Context, orgID, userID, featureKey string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM user_feature_flags WHERE org_id = $1 AND user_id = $2 AND feature_key = $3`,
		orgID, userID, featureKey,
	)
	if err != nil {
		return fmt.Errorf("features: clear user feature flag: %w", err)
	}
	return nil
}

func (r *Repo) IsActiveOrgMember(ctx context.Context, orgID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM org_members WHERE org_id = $1 AND user_id = $2 AND status <> 'removed')`,
		orgID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("features: is active org member: %w", err)
	}
	return exists, nil
}

func (r *Repo) OrgAIConnectorEnabled(ctx context.Context, orgID string) (bool, error) {
	var enabledPtr *bool
	err := r.pool.QueryRow(ctx,
		`SELECT (ai_connector->>'enabled')::boolean FROM org_settings WHERE org_id = $1`,
		orgID,
	).Scan(&enabledPtr)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("features: org ai connector enabled: %w", err)
	}
	if enabledPtr == nil {
		return true, nil
	}
	return *enabledPtr, nil
}

func (r *Repo) OrgSessionBookingEnabled(ctx context.Context, orgID string) (bool, error) {
	var enabledPtr *bool
	err := r.pool.QueryRow(ctx,
		`SELECT (session_booking->>'enabled')::boolean FROM org_settings WHERE org_id = $1`,
		orgID,
	).Scan(&enabledPtr)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("features: org session booking enabled: %w", err)
	}
	if enabledPtr == nil {
		return true, nil
	}
	return *enabledPtr, nil
}

func (r *Repo) UserHasFeature(ctx context.Context, userID, key string) (bool, error) {
	var on bool
	if err := r.pool.QueryRow(ctx, `SELECT `+UserFeatureSQL("$1", key), userID).Scan(&on); err != nil {
		return false, fmt.Errorf("features: user has feature: %w", err)
	}
	return on, nil
}

func UserFeatureSQL(userExpr, key string) string {
	k := "'" + strings.ReplaceAll(key, "'", "''") + "'"
	return fmt.Sprintf(`EXISTS (
		   SELECT 1 FROM org_members m
		    LEFT JOIN org_feature_flags o ON o.org_id = m.org_id AND o.feature_key = %[2]s
		    LEFT JOIN user_feature_flags u ON u.org_id = m.org_id AND u.user_id = m.user_id AND u.feature_key = %[2]s
		   WHERE m.user_id = %[1]s::uuid AND m.status <> 'removed'
		     AND %[4]s
		     AND COALESCE(o.enabled, %[3]t OR %[5]s) AND COALESCE(u.enabled, true))`,
		userExpr, k, defaultEnabled(key), previewAllowsSQL(k, "m.user_id"), previewMemberSQL(k, "m.user_id"))
}
