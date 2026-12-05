package paths

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/dedupe"
)

const (
	OutcomeAdded  = "added"
	OutcomeMerged = "merged"
	OutcomeLinked = "linked"
)

type AddOutcome struct {
	Item    PathItem    `json:"item"`
	Outcome string      `json:"outcome"`
	Match   *dedupe.Hit `json:"match,omitempty"`
}

type hitItem struct {
	pathID, tag string
	owned       bool
}

func (r *Repo) AddItemsResolved(ctx context.Context, m *dedupe.Matcher, userID, pathID string, reqs []AddItemRequest, hits [][]dedupe.Hit) ([]AddOutcome, error) {
	if hits == nil && m != nil {
		titles, bodies := make([]string, len(reqs)), make([]string, len(reqs))
		for i, req := range reqs {
			titles[i] = req.Title
			if req.Description != nil {
				bodies[i] = *req.Description
			}
		}
		var err error
		if hits, err = m.Find(ctx, userID, []string{dedupe.KindPathItem}, titles, bodies, nil); err != nil {
			return nil, err
		}
	}
	autoLink := m != nil && m.Config().AutoLink

	tops := make([]*dedupe.Hit, len(reqs))
	var ids []string
	for i := range reqs {
		if i < len(hits) {
			if h := dedupe.TopDuplicate(hits[i], dedupe.KindPathItem); h != nil {
				tops[i] = h
				ids = append(ids, h.ID)
			}
		}
	}

	out := make([]AddOutcome, 0, len(reqs))
	err := r.inItemTx(ctx, "add items", pathID, func(tx pgx.Tx) error {
		info, err := loadHitItems(ctx, tx, userID, ids)
		if err != nil {
			return err
		}
		inBatch := map[string]int{}
		for i, req := range reqs {
			if req.Category != nil {
				c, err := dedupe.CanonicalCategory(ctx, tx, userID, *req.Category)
				if err != nil {
					return err
				}
				req.Category = &c
			}
			key := dedupe.Norm(req.Title)
			if j, ok := inBatch[key]; ok && key != "" {
				it, err := foldInto(ctx, tx, out[j].Item.ID, req)
				if err != nil {
					return err
				}
				out[j].Item = it
				out = append(out, AddOutcome{Item: it, Outcome: OutcomeMerged})
				continue
			}

			top := tops[i]
			var hi hitItem
			if top != nil {
				hi = info[top.ID]
			}
			switch {
			case top != nil && top.Certain && hi.pathID == pathID:
				it, err := foldInto(ctx, tx, top.ID, req)
				if err != nil {
					return err
				}
				out = append(out, AddOutcome{Item: it, Outcome: OutcomeMerged, Match: top})
			case top != nil && top.Certain && hi.pathID != "" && autoLink && !strings.HasPrefix(hi.tag, roadmapTagPrefix):
				it, err := addItemTx(ctx, tx, pathID, hi.tag, req)
				if err != nil {
					return err
				}
				status, err := progressStatus(ctx, tx, userID, hi.tag)
				if err != nil {
					return err
				}
				it.SolvedElsewhere = status != "todo"
				out = append(out, AddOutcome{Item: it, Outcome: OutcomeLinked, Match: top})
			default:
				it, err := addItemTx(ctx, tx, pathID, "", req)
				if err != nil {
					return err
				}
				if top != nil && hi.owned {
					if err := dedupe.Record(ctx, tx, userID, dedupe.CandPathItem, it.ID, top.ID, top.Score, top.Reason(req.Title), ""); err != nil {
						return err
					}
				}
				out = append(out, AddOutcome{Item: it, Outcome: OutcomeAdded, Match: top})
				inBatch[key] = len(out) - 1
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func loadHitItems(ctx context.Context, tx pgx.Tx, userID string, ids []string) (map[string]hitItem, error) {
	out := map[string]hitItem{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := tx.Query(ctx,
		`SELECT si.id::text, si.path_id::text, si.topic_tag,
		        EXISTS (SELECT 1 FROM user_paths up WHERE up.path_id = si.path_id AND up.user_id = $1 AND up.role = 'owner')
		   FROM path_items si JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
		  WHERE si.id::text = ANY($2)`, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("paths: load matches: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var h hitItem
		if err := rows.Scan(&id, &h.pathID, &h.tag, &h.owned); err != nil {
			return nil, fmt.Errorf("paths: load matches: %w", err)
		}
		out[id] = h
	}
	return out, rows.Err()
}

func foldInto(ctx context.Context, tx pgx.Tx, itemID string, req AddItemRequest) (PathItem, error) {
	var cur, title string
	if err := tx.QueryRow(ctx, `SELECT coalesce(description, ''), title FROM path_items WHERE id = $1 FOR UPDATE`, itemID).Scan(&cur, &title); err != nil {
		return PathItem{}, fmt.Errorf("paths: fold item: %w", err)
	}
	desc := cur
	if req.Description != nil {
		desc = dedupe.MergeText(cur, *req.Description, req.Title, "")
	}
	it, err := scanItem(tx.QueryRow(ctx,
		`UPDATE path_items SET description = NULLIF($2, '') WHERE id = $1 RETURNING `+itemColumns, itemID, desc))
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: fold item: %w", err)
	}
	return it, nil
}

func progressStatus(ctx context.Context, tx pgx.Tx, userID, tag string) (string, error) {
	var status string
	err := tx.QueryRow(ctx, `SELECT coalesce(max(status), 'todo') FROM user_problem_progress WHERE user_id = $1 AND topic_tag = $2`, userID, tag).Scan(&status)
	if err != nil {
		return "", fmt.Errorf("paths: linked progress: %w", err)
	}
	return status, nil
}
