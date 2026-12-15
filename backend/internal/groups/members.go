package groups

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/contentrelease/servable"
)

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (s *Service) ListMembers(ctx context.Context, orgID, groupID, role string) ([]Member, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT u.id, u.name, u.email, m.role, m.is_lead, m.added_at
		 FROM group_members m
		 JOIN users u ON u.id = m.user_id
		 JOIN groups g ON g.id = m.group_id
		 WHERE m.group_id = $1 AND g.org_id = $2 AND ($3 = '' OR m.role = $3)
		 ORDER BY (m.role = 'mentor') DESC, m.is_lead DESC, u.name`, groupID, orgID, role)
	if err != nil {
		return nil, fmt.Errorf("groups: list members: %w", err)
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Name, &m.Email, &m.Role, &m.IsLead, &m.AddedAt); err != nil {
			return nil, fmt.Errorf("groups: scan member: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) RemoveMentor(ctx context.Context, orgID, groupID, userID string, protectLead bool) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`DELETE FROM group_members
			 WHERE group_id = $1 AND user_id = $2 AND role = 'mentor' AND NOT (is_lead AND $4)
			   AND EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $3)`,
			groupID, userID, orgID, protectLead)
		if isBadUUID(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("groups: remove mentor: %w", err)
		}
		if tag.RowsAffected() > 0 {
			return nil
		}
		lead, err := isLead(ctx, tx, groupID, userID)
		if err != nil {
			return err
		}
		if lead {
			return ErrLeadProtected
		}
		return ErrNotFound
	})
}

func isLead(ctx context.Context, tx pgx.Tx, groupID, userID string) (bool, error) {
	var lead bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM group_members WHERE group_id = $1 AND user_id = $2 AND is_lead)`,
		groupID, userID).Scan(&lead)
	if err != nil {
		return false, fmt.Errorf("groups: lead check: %w", err)
	}
	return lead, nil
}

func (s *Service) AddMentor(ctx context.Context, orgID, groupID, userID, addedBy string, lead bool) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if lead {
			return setLead(ctx, tx, orgID, groupID, userID, addedBy)
		}
		return upsertMentor(ctx, tx, orgID, groupID, userID, addedBy, false)
	})
}

func (s *Service) SetRole(ctx context.Context, orgID, groupID, userID, actorID, role string, protectLead bool) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		maxMembers, err := lockCapacity(ctx, tx, orgID, groupID)
		if err != nil {
			return err
		}
		if role == RoleMentor {
			if err := upsertMentor(ctx, tx, orgID, groupID, userID, actorID, false); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM group_waitlist WHERE group_id = $1 AND user_id = $2`, groupID, userID); err != nil {
				return fmt.Errorf("groups: set role: leave waitlist: %w", err)
			}
			return fillFromWaitlist(ctx, tx, groupID, maxMembers)
		}
		var current string
		var lead bool
		err = tx.QueryRow(ctx, `SELECT role, is_lead FROM group_members WHERE group_id = $1 AND user_id = $2 FOR UPDATE`, groupID, userID).Scan(&current, &lead)
		if errors.Is(err, pgx.ErrNoRows) || isBadUUID(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("groups: set role: %w", err)
		}
		if lead && protectLead {
			return ErrLeadProtected
		}
		if current != RoleStudent {
			free, err := freeSeats(ctx, tx, groupID, maxMembers)
			if err != nil {
				return err
			}
			if free != nil && *free == 0 {
				return ErrGroupFull
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE group_members SET role = 'student', is_lead = false WHERE group_id = $1 AND user_id = $2`,
			groupID, userID); err != nil {
			return fmt.Errorf("groups: set role: %w", err)
		}
		return EnrollInGroupCourses(ctx, tx, groupID, []string{userID})
	})
}

func setLead(ctx context.Context, tx pgx.Tx, orgID, groupID, userID, addedBy string) error {
	if _, err := tx.Exec(ctx, `UPDATE group_members SET is_lead = false WHERE group_id = $1 AND is_lead AND user_id <> $2`, groupID, userID); err != nil {
		return fmt.Errorf("groups: clear lead: %w", err)
	}
	return upsertMentor(ctx, tx, orgID, groupID, userID, addedBy, true)
}

func upsertMentor(ctx context.Context, tx pgx.Tx, orgID, groupID, userID, addedBy string, lead bool) error {
	tag, err := tx.Exec(ctx,
		`INSERT INTO group_members (group_id, user_id, role, is_lead, added_by)
		 SELECT $1, om.user_id, 'mentor', $4, $5
		 FROM org_members om
		 WHERE om.org_id = $2 AND om.user_id = $3 AND EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2)
		 ON CONFLICT (group_id, user_id) DO UPDATE SET role = 'mentor', is_lead = group_members.is_lead OR EXCLUDED.is_lead`,
		groupID, orgID, userID, lead, addedBy)
	if err != nil {
		return fmt.Errorf("groups: add mentor: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func EnrollInGroupCourses(ctx context.Context, ex Execer, groupID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+AncestorsCTE("up", "$1")+`
		 INSERT INTO enrollments (user_id, course_id, group_id, enrolled_by, release_id)
		 SELECT u.user_id, ca.content_id, ca.assignee_id, ca.assigned_by, `+servable.ReleaseIDSQL+`
		 FROM unnest($2::uuid[]) AS u(user_id)
		 JOIN content_assignments ca ON ca.assignee_type = 'group' AND ca.content_type = 'course'
		                            AND ca.assignee_id IN (SELECT id FROM up)
		 `+servable.JoinSQL("ca.content_id")+`
		 WHERE `+servable.WhereSQL+`
		 ON CONFLICT (user_id, course_id) DO NOTHING`,
		groupID, userIDs); err != nil {
		return fmt.Errorf("groups: enroll in group courses: %w", err)
	}
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+AncestorsCTE("up", "$1")+`
		 INSERT INTO user_paths (user_id, path_id, role, started_on)
		 SELECT DISTINCT u.user_id, ca.content_id, 'subscriber', CURRENT_DATE
		 FROM unnest($2::uuid[]) AS u(user_id)
		 JOIN content_assignments ca ON ca.assignee_type = 'group' AND ca.content_type = 'path'
		                            AND ca.assignee_id IN (SELECT id FROM up)
		 ON CONFLICT (user_id, path_id) DO NOTHING`,
		groupID, userIDs); err != nil {
		return fmt.Errorf("groups: subscribe to group paths: %w", err)
	}
	return nil
}

func EnrollSubtreeInCourse(ctx context.Context, ex Execer, groupID, courseID, assignedBy string) error {
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`
		 INSERT INTO enrollments (user_id, course_id, group_id, enrolled_by, release_id)
		 SELECT DISTINCT gm.user_id, $2::uuid, $1::uuid, $3::uuid, `+servable.ReleaseIDSQL+`
		 FROM group_members gm JOIN sub ON gm.group_id = sub.id
		 `+servable.JoinSQL("$2::uuid")+`
		 WHERE gm.role = 'student' AND `+servable.WhereSQL+`
		 ON CONFLICT (user_id, course_id) DO NOTHING`,
		groupID, courseID, assignedBy); err != nil {
		return fmt.Errorf("groups: enroll subtree in course: %w", err)
	}
	return nil
}

func SubscribeSubtreeToPath(ctx context.Context, ex Execer, groupID, pathID string) error {
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`
		 INSERT INTO user_paths (user_id, path_id, role, started_on)
		 SELECT DISTINCT gm.user_id, $2::uuid, 'subscriber', CURRENT_DATE
		 FROM group_members gm JOIN sub ON gm.group_id = sub.id
		 WHERE gm.role = 'student'
		 ON CONFLICT (user_id, path_id) DO NOTHING`,
		groupID, pathID); err != nil {
		return fmt.Errorf("groups: subscribe subtree to path: %w", err)
	}
	return nil
}

func enrollSubtreeInAncestorCourses(ctx context.Context, ex Execer, movedID, newParentID string) error {
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`, `+AncestorsCTE("up", "$2")+`
		 INSERT INTO enrollments (user_id, course_id, group_id, enrolled_by, release_id)
		 SELECT DISTINCT ON (gm.user_id, ca.content_id) gm.user_id, ca.content_id, ca.assignee_id, ca.assigned_by, `+servable.ReleaseIDSQL+`
		 FROM group_members gm
		 JOIN sub ON gm.group_id = sub.id AND gm.role = 'student'
		 JOIN content_assignments ca ON ca.assignee_type = 'group' AND ca.content_type = 'course'
		                            AND ca.assignee_id IN (SELECT id FROM up)
		 `+servable.JoinSQL("ca.content_id")+`
		 WHERE `+servable.WhereSQL+`
		 ON CONFLICT (user_id, course_id) DO NOTHING`,
		movedID, newParentID); err != nil {
		return fmt.Errorf("groups: enroll moved subtree: %w", err)
	}
	if _, err := ex.Exec(ctx,
		`WITH RECURSIVE `+SubtreeCTE("sub", "$1")+`, `+AncestorsCTE("up", "$2")+`
		 INSERT INTO user_paths (user_id, path_id, role, started_on)
		 SELECT DISTINCT gm.user_id, ca.content_id, 'subscriber', CURRENT_DATE
		 FROM group_members gm
		 JOIN sub ON gm.group_id = sub.id AND gm.role = 'student'
		 JOIN content_assignments ca ON ca.assignee_type = 'group' AND ca.content_type = 'path'
		                            AND ca.assignee_id IN (SELECT id FROM up)
		 ON CONFLICT (user_id, path_id) DO NOTHING`,
		movedID, newParentID); err != nil {
		return fmt.Errorf("groups: subscribe moved subtree to paths: %w", err)
	}
	return nil
}
