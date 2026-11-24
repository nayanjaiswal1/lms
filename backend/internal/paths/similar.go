package paths

import (
	"context"
	"fmt"
)

// similarTitleThreshold is the pg_trgm title similarity at which a new path counts as a repeat of one the
// caller already owns. Stricter than the 0.3 pg_trgm default (see matchThreshold): the AI re-creates the same
// topic under slightly different wording, but unrelated lists that merely share a word must stay creatable.
const similarTitleThreshold = 0.6

// maxSimilarPaths bounds how many look-alikes a blocked create reports.
const maxSimilarPaths = 5

// SimilarPath is an existing path whose title is close to a requested new name.
type SimilarPath struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Slug       string  `json:"slug"`
	ItemCount  int     `json:"item_count"`
	Similarity float64 `json:"similarity"`
}

// CreateResult is what CreatePathUnique returns. It flattens the path, so a fresh create serializes exactly
// like a bare Path; Created=false means the path is the existing best match and nothing was written.
type CreateResult struct {
	Path
	Created      bool          `json:"created"`
	SimilarPaths []SimilarPath `json:"similar_paths"`
}

// IsMatchedExisting lets the MCP action log mark a blocked create as non-revertible: the row pre-existed.
func (c CreateResult) IsMatchedExisting() bool { return !c.Created }

// FindSimilarPaths lists the live paths userID owns whose title is at least similarTitleThreshold similar to
// name, closest first. Scoped to the caller's own paths.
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

// CreatePathUnique is the create entry point for the HTTP handler and the MCP tool. Unless req.ForceNew is
// set, it first looks for one of the caller's own paths with a near-identical title; on a hit it creates
// nothing and returns the closest one with Created=false plus the look-alikes, so the caller extends that
// path instead of forking a duplicate topic. CreatePath stays the plain insert.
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
