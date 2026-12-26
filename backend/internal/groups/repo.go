package groups

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const groupSelect = `g.id, g.org_id, g.parent_id, p.name, g.name, g.slug, g.description, g.level_label,
	g.image_url, g.starts_at, g.ends_at, g.status, g.created_by, g.created_at, g.updated_at,
	(SELECT m.user_id FROM group_members m WHERE m.group_id = g.id AND m.is_lead),
	(SELECT count(*) FROM group_members m WHERE m.group_id = g.id AND m.role = 'student'),
	(SELECT count(*) FROM group_members m WHERE m.group_id = g.id AND m.role = 'mentor'),
	(SELECT count(*) FROM groups c WHERE c.parent_id = g.id AND c.status = 'active'),
	(SELECT count(*) FROM group_messages gm
	  WHERE gm.group_id = g.id AND gm.type = 'question' AND gm.is_resolved = false
	    AND gm.deleted_at IS NULL AND gm.parent_id IS NULL),
	g.max_members,
	(SELECT count(*) FROM group_waitlist w WHERE w.group_id = g.id)`

func scanGroup(row pgx.Row, extra ...any) (Group, error) {
	var g Group
	dest := []any{&g.ID, &g.OrgID, &g.ParentID, &g.ParentName, &g.Name, &g.Slug, &g.Description, &g.LevelLabel,
		&g.ImageURL, &g.StartsAt, &g.EndsAt, &g.Status, &g.CreatedBy, &g.CreatedAt, &g.UpdatedAt,
		&g.LeadMentorID, &g.MemberCount, &g.MentorCount, &g.ChildCount, &g.UnresolvedCount,
		&g.MaxMembers, &g.WaitlistCount}
	if err := row.Scan(append(dest, extra...)...); err != nil {
		return Group{}, err
	}
	return g, nil
}

type GroupInput struct {
	Name        string
	Description *string
	LevelLabel  *string
	StartsAt    *time.Time
	EndsAt      *time.Time
	MaxMembers  *int
}

var slugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(name string) (string, error) {
	base := strings.Trim(slugInvalid.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-"), "-")
	if base == "" {
		base = "group"
	}
	if len(base) > 60 {
		base = strings.Trim(base[:60], "-")
	}
	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return "", fmt.Errorf("groups: slug suffix: %w", err)
	}
	return base + "-" + hex.EncodeToString(suffix), nil
}

func (s *Service) Create(ctx context.Context, orgID, createdBy string, parentID *string, in GroupInput, leadMentorID *string) (Group, error) {
	slug, err := slugify(in.Name)
	if err != nil {
		return Group{}, err
	}
	var id string
	err = s.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO groups (org_id, parent_id, name, slug, description, level_label, starts_at, ends_at, created_by, max_members)
			 SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
			 WHERE $2::uuid IS NULL OR EXISTS (SELECT 1 FROM groups WHERE id = $2 AND org_id = $1)
			 RETURNING id`,
			orgID, parentID, in.Name, slug, in.Description, in.LevelLabel, in.StartsAt, in.EndsAt, createdBy, in.MaxMembers).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidParent
		}
		if err != nil {
			return fmt.Errorf("groups: create: %w", err)
		}
		if leadMentorID != nil {
			return setLead(ctx, tx, orgID, id, *leadMentorID, createdBy)
		}
		return nil
	})
	if err != nil {
		return Group{}, err
	}
	return s.Get(ctx, orgID, id)
}

func (s *Service) Get(ctx context.Context, orgID, id string) (Group, error) {
	g, err := scanGroup(s.pool.QueryRow(ctx,
		`SELECT `+groupSelect+` FROM groups g LEFT JOIN groups p ON p.id = g.parent_id
		 WHERE g.id = $1 AND g.org_id = $2`, id, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, fmt.Errorf("groups: get: %w", err)
	}
	return g, nil
}

func (s *Service) List(ctx context.Context, orgID, userID string, manager bool, status string) ([]Group, error) {
	rows, err := s.pool.Query(ctx,
		`WITH RECURSIVE
		   own AS (SELECT gm.group_id AS id, gm.role, gm.is_lead FROM group_members gm
		           JOIN groups g ON g.id = gm.group_id AND g.org_id = $1 WHERE gm.user_id = $2),
		   down(id, lead) AS (
		     SELECT id, is_lead FROM own WHERE role = 'mentor'
		     UNION
		     SELECT c.id, d.lead FROM groups c JOIN down d ON c.parent_id = d.id),
		   seen(id) AS (SELECT id FROM own UNION SELECT id FROM down),
		   up(id, parent_id) AS (
		     SELECT g.id, g.parent_id FROM groups g JOIN seen s ON s.id = g.id
		     UNION
		     SELECT p.id, p.parent_id FROM groups p JOIN up u ON p.id = u.parent_id)
		 SELECT `+groupSelect+`,
		        EXISTS (SELECT 1 FROM down d WHERE d.id = g.id),
		        EXISTS (SELECT 1 FROM down d WHERE d.id = g.id AND d.lead),
		        EXISTS (SELECT 1 FROM own o WHERE o.id = g.id)
		 FROM groups g LEFT JOIN groups p ON p.id = g.parent_id
		 WHERE g.org_id = $1 AND g.status = $4 AND ($3 OR g.id IN (SELECT id FROM up))
		 ORDER BY g.created_at, g.id`, orgID, userID, manager, status)
	if err != nil {
		return nil, fmt.Errorf("groups: list: %w", err)
	}
	defer rows.Close()

	out := []Group{}
	for rows.Next() {
		var mentored, headed, member bool
		g, err := scanGroup(rows, &mentored, &headed, &member)
		if err != nil {
			return nil, fmt.Errorf("groups: scan: %w", err)
		}
		switch {
		case manager:
			g.Access = LevelManager.String()
		case headed:
			g.Access = LevelHead.String()
		case mentored:
			g.Access = LevelMentor.String()
		case member:
			g.Access = LevelMember.String()
		default:
			g.Access = LevelNone.String()
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Service) ListMine(ctx context.Context, orgID, userID string) ([]Group, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+groupSelect+`
		 FROM groups g LEFT JOIN groups p ON p.id = g.parent_id
		 JOIN group_members me ON me.group_id = g.id AND me.user_id = $2
		 WHERE g.org_id = $1 AND g.status = 'active'
		 ORDER BY g.created_at DESC`, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("groups: list mine: %w", err)
	}
	defer rows.Close()
	out := []Group{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, fmt.Errorf("groups: scan mine: %w", err)
		}
		g.Access = LevelMember.String()
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Service) Update(ctx context.Context, orgID, id string, in GroupInput) (Group, error) {
	err := s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := lockCapacity(ctx, tx, orgID, id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE groups SET name = $3, description = $4, level_label = $5, starts_at = $6, ends_at = $7, max_members = $8, updated_at = now()
			 WHERE id = $1 AND org_id = $2`,
			id, orgID, in.Name, in.Description, in.LevelLabel, in.StartsAt, in.EndsAt, in.MaxMembers); err != nil {
			return fmt.Errorf("groups: update: %w", err)
		}
		return fillFromWaitlist(ctx, tx, id, in.MaxMembers)
	})
	if err != nil {
		return Group{}, err
	}
	return s.Get(ctx, orgID, id)
}

func (s *Service) Move(ctx context.Context, orgID, id string, parentID *string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('groups.move:' || $1::text, 0))`, orgID); err != nil {
			return fmt.Errorf("groups: move lock: %w", err)
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2)`, id, orgID).Scan(&exists); err != nil {
			return fmt.Errorf("groups: move: find group: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		if parentID != nil {
			if *parentID == id {
				return ErrCyclicParent
			}
			var parentOK, cyclic bool
			if err := tx.QueryRow(ctx,
				`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`
				 SELECT EXISTS (SELECT 1 FROM groups WHERE id = $2 AND org_id = $3),
				        EXISTS (SELECT 1 FROM sub WHERE id = $2)`,
				id, *parentID, orgID).Scan(&parentOK, &cyclic); err != nil {
				return fmt.Errorf("groups: move: check parent: %w", err)
			}
			if !parentOK {
				return ErrInvalidParent
			}
			if cyclic {
				return ErrCyclicParent
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE groups SET parent_id = $2, updated_at = now() WHERE id = $1`, id, parentID); err != nil {
			return fmt.Errorf("groups: move: update: %w", err)
		}
		if parentID == nil {
			return nil
		}
		return enrollSubtreeInAncestorCourses(ctx, tx, id, *parentID)
	})
}

func (s *Service) Archive(ctx context.Context, orgID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`
		 UPDATE groups SET status = 'archived', updated_at = now()
		 WHERE org_id = $2 AND id IN (SELECT id FROM sub)`, id, orgID)
	if err != nil {
		return fmt.Errorf("groups: archive: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) Restore(ctx context.Context, orgID, id string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		var parentArchived bool
		err := tx.QueryRow(ctx,
			`SELECT COALESCE(p.status = 'archived', false) FROM groups g LEFT JOIN groups p ON p.id = g.parent_id
			 WHERE g.id = $1 AND g.org_id = $2 AND g.status = 'archived' FOR UPDATE OF g`, id, orgID).Scan(&parentArchived)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("groups: restore: load: %w", err)
		}
		if parentArchived {
			return ErrParentArchived
		}
		if _, err := tx.Exec(ctx, `UPDATE groups SET status = 'active', updated_at = now() WHERE id = $1`, id); err != nil {
			return fmt.Errorf("groups: restore: %w", err)
		}
		return nil
	})
}

func (s *Service) ImageURL(ctx context.Context, orgID, id string) (*string, error) {
	var url *string
	err := s.pool.QueryRow(ctx, `SELECT image_url FROM groups WHERE id = $1 AND org_id = $2`, id, orgID).Scan(&url)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("groups: image url: %w", err)
	}
	return url, nil
}

func (s *Service) SetImageURL(ctx context.Context, orgID, id string, url *string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE groups SET image_url = $3, updated_at = now() WHERE id = $1 AND org_id = $2`, id, orgID, url)
	if err != nil {
		return fmt.Errorf("groups: set image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func Slug(name string) (string, error) { return slugify(name) }
