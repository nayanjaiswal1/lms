package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) GetAICache(ctx context.Context, db DBTX, projectID, kind, cacheKey string, out any) (bool, error) {
	var raw []byte
	err := db.QueryRow(ctx,
		`SELECT output FROM workspace_ai_cache WHERE project_id = $1 AND kind = $2 AND cache_key = $3`,
		projectID, kind, cacheKey,
	).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("workspace: get ai cache: %w", err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return false, fmt.Errorf("workspace: unmarshal ai cache: %w", err)
	}
	return true, nil
}

func (r *Repo) SetAICache(ctx context.Context, db DBTX, projectID, kind, cacheKey string, output any) error {
	raw, err := json.Marshal(output)
	if err != nil {
		return fmt.Errorf("workspace: marshal ai cache: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO workspace_ai_cache (project_id, kind, cache_key, output) VALUES ($1,$2,$3,$4)
		 ON CONFLICT (project_id, kind, cache_key) DO NOTHING`,
		projectID, kind, cacheKey, raw,
	); err != nil {
		return fmt.Errorf("workspace: set ai cache: %w", err)
	}
	return nil
}

func (r *Repo) SetAICacheForce(ctx context.Context, db DBTX, projectID, kind, cacheKey string, output any) error {
	raw, err := json.Marshal(output)
	if err != nil {
		return fmt.Errorf("workspace: marshal ai cache: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO workspace_ai_cache (project_id, kind, cache_key, output) VALUES ($1,$2,$3,$4)
		 ON CONFLICT (project_id, kind, cache_key) DO UPDATE SET output = EXCLUDED.output, created_at = now()`,
		projectID, kind, cacheKey, raw,
	); err != nil {
		return fmt.Errorf("workspace: force-set ai cache: %w", err)
	}
	return nil
}
