package groups

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/contentrelease/servable"
)

// Execer is satisfied by *pgxpool.Pool and pgx.Tx so enrollment can run
// standalone or inside a caller's transaction.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// ListMembers returns every participant of a group (students and mentors),
// mentors first, then by name. role filters to one role when non-empty.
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

// AddStudents adds org members to a group as students and enrolls them in the
// courses assigned to the group or any ancestor, in one transaction. Users who
// are not org members are skipped; existing rows (including mentors) are kept.
func (s *Service) AddStudents(ctx context.Context, orgID, groupID, addedBy string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2)`, groupID, orgID).Scan(&exists); err != nil {
			return fmt.Errorf("groups: add students: verify group: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_members (group_id, user_id, role, added_by)
			 SELECT $1, om.user_id, 'student', $4
			 FROM org_members om
			 WHERE om.org_id = $2 AND om.user_id = ANY($3::uuid[])
			 ON CONFLICT (group_id, user_id) DO NOTHING`,
			groupID, orgID, userIDs, addedBy); err != nil {
			return fmt.Errorf("groups: add students: %w", err)
		}
		return EnrollInGroupCourses(ctx, tx, groupID, userIDs)
	})
}

// RemoveMember removes a participant (any role) from a group.
func (s *Service) RemoveMember(ctx context.Context, orgID, groupID, userID string) error {
	return s.removeWhere(ctx, orgID, groupID, userID, "")
}

// RemoveMentor removes a mentor row only; a student with the same id is untouched.
func (s *Service) RemoveMentor(ctx context.Context, orgID, groupID, userID string) error {
	return s.removeWhere(ctx, orgID, groupID, userID, RoleMentor)
}

func (s *Service) removeWhere(ctx context.Context, orgID, groupID, userID, role string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM group_members
		 WHERE group_id = $1 AND user_id = $2 AND ($4 = '' OR role = $4)
		   AND EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $3)`,
		groupID, userID, orgID, role)
	if err != nil {
		return fmt.Errorf("groups: remove member: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AddMentor makes an org member a mentor of the group. lead promotes them to
// the group's single lead mentor (demoting the previous lead to plain mentor).
func (s *Service) AddMentor(ctx context.Context, orgID, groupID, userID, addedBy string, lead bool) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if lead {
			return setLead(ctx, tx, orgID, groupID, userID, addedBy)
		}
		return upsertMentor(ctx, tx, orgID, groupID, userID, addedBy, false)
	})
}

// SetRole switches a participant between student and mentor in one transaction.
// Demoting a mentor clears lead and enrolls them in the group's courses.
func (s *Service) SetRole(ctx context.Context, orgID, groupID, userID, actorID, role string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if role == RoleMentor {
			return upsertMentor(ctx, tx, orgID, groupID, userID, actorID, false)
		}
		tag, err := tx.Exec(ctx,
			`UPDATE group_members SET role = 'student', is_lead = false
			 WHERE group_id = $1 AND user_id = $2
			   AND EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $3)`,
			groupID, userID, orgID)
		if err != nil {
			return fmt.Errorf("groups: set role: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return EnrollInGroupCourses(ctx, tx, groupID, []string{userID})
	})
}

// setLead makes userID the group's lead mentor inside tx.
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

// EnrollInGroupCourses enrolls userIDs in every course assigned to groupID or
// one of its ancestors (a course on a parent covers its subtree), skipping
// courses they already have.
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

// EnrollSubtreeInCourse enrolls every student of groupID's subtree in courseID,
// recording groupID as the enrolling group. Used when a course is assigned.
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

// SubscribeSubtreeToPath subscribes every student of groupID's subtree to
// pathID. Used when a path is assigned to a group.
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

// enrollSubtreeInAncestorCourses enrolls the students of the moved subtree in
// the courses assigned to the new parent and its ancestors.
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
