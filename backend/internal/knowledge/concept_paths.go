package knowledge

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type ConceptPath struct {
	PathID string `json:"path_id"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
}

func (r *Repo) conceptPaths(ctx context.Context, q querier, userID, concept string) ([]ConceptPath, error) {
	rows, err := q.Query(ctx,
		`SELECT p.id::text, p.slug, p.name, si.title,
		        pia.user_id IS NOT NULL AND COALESCE(upp.status, 'todo') IN ('done', 'revisit') AS done
		   FROM path_items si
		   JOIN paths p ON p.id = si.path_id
		   JOIN user_paths up ON up.path_id = p.id AND up.user_id = $1
		   LEFT JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = $1
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $1
		  WHERE si.topic_tag = $2
		  ORDER BY p.name, si.order_index`, userID, concept)
	if err != nil {
		return nil, fmt.Errorf("concept paths: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ConceptPath])
	if err != nil {
		return nil, fmt.Errorf("concept paths: %w", err)
	}
	if out == nil {
		out = []ConceptPath{}
	}
	return out, nil
}

func (r *Repo) pathHasTopic(ctx context.Context, userID, pathID, concept string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM user_paths up JOIN path_items si ON si.path_id = up.path_id
		                 WHERE up.user_id = $1 AND up.path_id::text = $2 AND si.topic_tag = $3)`,
		userID, pathID, concept).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("path topic: %w", err)
	}
	return ok, nil
}
