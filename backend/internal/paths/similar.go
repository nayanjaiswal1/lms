package paths

import (
	"context"
	"fmt"
)

const similarTitleThreshold = 0.6

const maxSimilarPaths = 5

type SimilarPath struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Slug       string  `json:"slug"`
	ItemCount  int     `json:"item_count"`
	Similarity float64 `json:"similarity"`
}

type CreateResult struct {
	Path
	Created      bool          `json:"created"`
	SimilarPaths []SimilarPath `json:"similar_paths"`
}

func (c CreateResult) IsMatchedExisting() bool { return !c.Created }

func (r *Repo) FindSimilarPaths(ctx context.Context, userID, name string) ([]SimilarPath, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT s.id, s.name, s.slug, similarity(s.name, $2) AS score,
		        (SELECT COUNT(*) FROM path_items si WHERE si.path_id = s.id)
		 FROM paths s
		 JOIN user_paths us ON us.path_id = s.id AND us.user_id = $1 AND us.role = 'owner'
		 WHERE s.deleted_at IS NULL AND similarity(s.name, $2) >= $3
		 ORDER BY score DESC, s.created_at LIMIT $4`,
		userID, name, similarTitleThreshold, maxSimilarPaths)
	if err != nil {
		return nil, fmt.Errorf("paths: find similar paths: %w", err)
	}
	defer rows.Close()

	out := []SimilarPath{}
	for rows.Next() {
		var p SimilarPath
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Similarity, &p.ItemCount); err != nil {
			return nil, fmt.Errorf("paths: scan similar path: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) CreatePathUnique(ctx context.Context, userID string, req CreatePathRequest) (CreateResult, error) {
	if !req.ForceNew {
		similar, err := r.FindSimilarPaths(ctx, userID, req.Name)
		if err != nil {
			return CreateResult{}, err
		}
		if len(similar) > 0 {
			existing, err := r.GetPath(ctx, similar[0].ID, userID)
			if err != nil {
				return CreateResult{}, fmt.Errorf("paths: load similar path: %w", err)
			}
			return CreateResult{Path: existing, SimilarPaths: similar}, nil
		}
	}
	created, err := r.CreatePath(ctx, userID, Slugify(req.Name), req)
	if err != nil {
		return CreateResult{}, err
	}
	return CreateResult{Path: created, Created: true, SimilarPaths: []SimilarPath{}}, nil
}
