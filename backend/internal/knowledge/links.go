package knowledge

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// MaxLinks bounds one LinksFor page.
const MaxLinks = 100

// LinkRefTypes are the content kinds a concept can be linked to; it mirrors the
// concept_links_ref_type_check constraint.
var LinkRefTypes = []string{"module", "question", "annotation", "path_item"}

// Link ties a learner's concept to a piece of course content, so progress and
// revision recorded on the concept follow it into every course that teaches it.
type Link struct {
	Concept string `json:"concept"`
	RefType string `json:"ref_type"`
	RefID   string `json:"ref_id"`
	Source  string `json:"source"`
}

// LinkRequest creates one link; Source defaults to "mcp".
type LinkRequest struct {
	UserID  string
	Concept string
	RefType string
	RefID   string
	Source  string
}

func (r LinkRequest) validate() error {
	c := strings.TrimSpace(r.Concept)
	switch {
	case r.UserID == "":
		return fmt.Errorf("%w: user_id required", ErrInvalid)
	case c == "" || utf8.RuneCountInString(c) > MaxConceptRunes:
		return fmt.Errorf("%w: concept must be 1-%d characters", ErrInvalid, MaxConceptRunes)
	case !slices.Contains(LinkRefTypes, r.RefType):
		return fmt.Errorf("%w: ref_type must be one of %s", ErrInvalid, strings.Join(LinkRefTypes, ", "))
	}
	if _, err := uuid.Parse(r.RefID); err != nil {
		return fmt.Errorf("%w: ref_id must be a uuid", ErrInvalid)
	}
	return nil
}

// LinkConcept links content to the learner's concept, snapping the name onto an
// existing concept first so a re-worded name does not fork a second one. Linking
// twice is a no-op; the returned Link carries the canonical concept key.
func (s *Service) LinkConcept(ctx context.Context, req LinkRequest) (Link, error) {
	if err := req.validate(); err != nil {
		return Link{}, err
	}
	if req.Source == "" {
		req.Source = "mcp"
	}
	concept := strings.TrimSpace(req.Concept)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if snapped, err := s.repo.snapConcept(ctx, tx, req.UserID, concept); err != nil {
			return err
		} else if snapped != "" {
			concept = snapped
		}
		if err := lockConcept(ctx, tx, req.UserID, concept); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO concept_links (user_id, concept_key, ref_type, ref_id, source)
			 VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
			req.UserID, concept, req.RefType, req.RefID, req.Source); err != nil {
			return fmt.Errorf("insert link: %w", err)
		}
		return nil
	})
	if err != nil {
		return Link{}, fmt.Errorf("knowledge link: %w", err)
	}
	return Link{Concept: concept, RefType: req.RefType, RefID: req.RefID, Source: req.Source}, nil
}

// LinksFor lists the learner's links for one concept, oldest first; never nil.
func (s *Service) LinksFor(ctx context.Context, userID, concept string, limit, offset int) ([]Link, error) {
	if limit <= 0 || limit > MaxLinks {
		limit = MaxLinks
	}
	rows, err := s.pool.Query(ctx,
		`SELECT concept_key, ref_type, ref_id::text, source FROM concept_links
		  WHERE user_id = $1 AND concept_key = $2
		  ORDER BY created_at, ref_id LIMIT $3 OFFSET $4`, userID, concept, limit, max(offset, 0))
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	defer rows.Close()
	out := []Link{}
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.Concept, &l.RefType, &l.RefID, &l.Source); err != nil {
			return nil, fmt.Errorf("scan link: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
