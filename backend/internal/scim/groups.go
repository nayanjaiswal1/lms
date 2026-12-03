package scim

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/groups"
)

// A SCIM Group is an org group (flat: the hierarchy is not exposed). Its members
// are the group's students; mentors and leads are managed in the app and are
// never added, removed or listed through SCIM. Groups created by the IdP are
// roots; deleting one archives it, as the app does.

type groupRow struct {
	id, name         string
	externalID       *string
	created, updated time.Time
}

const groupSelect = `g.id, g.name, g.scim_external_id, g.created_at, g.updated_at`

func (s *Service) groupResource(r groupRow, members []MemberRef) Group {
	return Group{
		Schemas: []string{SchemaGroup}, ID: r.id, ExternalID: r.externalID, DisplayName: r.name, Members: members,
		Meta: Meta{ResourceType: "Group", Created: r.created, LastModified: r.updated, Location: s.baseURL + "/Groups/" + r.id},
	}
}

func (s *Service) members(ctx context.Context, db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, orgID string, groupIDs []string) (map[string][]MemberRef, error) {
	out := map[string][]MemberRef{}
	if len(groupIDs) == 0 {
		return out, nil
	}
	rows, err := db.Query(ctx,
		`SELECT gm.group_id, om.id, u.name FROM group_members gm
		 JOIN org_members om ON om.user_id = gm.user_id AND om.org_id = $1 AND om.status <> 'removed'
		 JOIN users u ON u.id = gm.user_id
		 WHERE gm.group_id = ANY($2::uuid[]) AND gm.role = 'student'
		 ORDER BY gm.group_id, gm.added_at, gm.user_id`, orgID, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("scim: group members: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var gid, mid, name string
		if err := rows.Scan(&gid, &mid, &name); err != nil {
			return nil, fmt.Errorf("scim: scan group member: %w", err)
		}
		if len(out[gid]) < maxInlineMembers {
			out[gid] = append(out[gid], MemberRef{Value: mid, Ref: s.baseURL + "/Users/" + mid, Display: name, Type: "User"})
		}
	}
	return out, rows.Err()
}

// ListGroups pages the org's active groups. start is 1-based.
func (s *Service) ListGroups(ctx context.Context, orgID string, f *filter, start, count int, withMembers bool) ([]Group, int, error) {
	where, args := "g.org_id = $1 AND g.status = 'active'", []any{orgID}
	if f != nil {
		args = append(args, f.value)
		switch f.attr {
		case "displayname":
			where += " AND lower(g.name) = lower($2)"
		case "externalid":
			where += " AND g.scim_external_id = $2"
		case "id":
			where += " AND g.id = $2::uuid"
		}
	}
	var total int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM groups g WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("scim: count groups: %w", err)
	}
	out := []Group{}
	if count == 0 {
		return out, total, nil
	}
	args = append(args, count, start-1)
	rows, err := s.pool.Query(ctx,
		fmt.Sprintf(`SELECT %s FROM groups g WHERE %s ORDER BY g.created_at, g.id LIMIT $%d OFFSET $%d`,
			groupSelect, where, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("scim: list groups: %w", err)
	}
	defer rows.Close()
	var list []groupRow
	for rows.Next() {
		var r groupRow
		if err := rows.Scan(&r.id, &r.name, &r.externalID, &r.created, &r.updated); err != nil {
			return nil, 0, fmt.Errorf("scim: scan group: %w", err)
		}
		list = append(list, r)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	rows.Close()
	var byGroup map[string][]MemberRef
	if withMembers {
		ids := make([]string, len(list))
		for i, r := range list {
			ids[i] = r.id
		}
		if byGroup, err = s.members(ctx, s.pool, orgID, ids); err != nil {
			return nil, 0, err
		}
	}
	for _, r := range list {
		out = append(out, s.groupResource(r, byGroup[r.id]))
	}
	return out, total, nil
}

func getGroupRow(ctx context.Context, db queryer, orgID, id string, forUpdate bool) (groupRow, error) {
	if _, err := uuid.Parse(id); err != nil {
		return groupRow{}, errNotFound("Group")
	}
	q := `SELECT ` + groupSelect + ` FROM groups g WHERE g.org_id = $1 AND g.id = $2 AND g.status = 'active'`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	var r groupRow
	err := db.QueryRow(ctx, q, orgID, id).Scan(&r.id, &r.name, &r.externalID, &r.created, &r.updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return groupRow{}, errNotFound("Group")
	}
	if err != nil {
		return groupRow{}, fmt.Errorf("scim: get group: %w", err)
	}
	return r, nil
}

// GetGroup returns one active group of the org with its students.
func (s *Service) GetGroup(ctx context.Context, orgID, id string) (Group, error) {
	r, err := getGroupRow(ctx, s.pool, orgID, id, false)
	if err != nil {
		return Group{}, err
	}
	m, err := s.members(ctx, s.pool, orgID, []string{r.id})
	if err != nil {
		return Group{}, err
	}
	return s.groupResource(r, m[r.id]), nil
}

// resolveUsers maps org_members ids (SCIM user ids) to user ids, rejecting any
// that are not members of this org.
func resolveUsers(ctx context.Context, tx pgx.Tx, orgID string, memberIDs []string) ([]string, *Error) {
	if len(memberIDs) == 0 {
		return []string{}, nil
	}
	for _, id := range memberIDs {
		if _, err := uuid.Parse(id); err != nil {
			return nil, errInvalid("invalidValue", "Member "+id+" is not a valid user id.")
		}
	}
	rows, err := tx.Query(ctx,
		`SELECT user_id FROM org_members WHERE org_id = $1 AND id = ANY($2::uuid[]) AND status <> 'removed'`, orgID, memberIDs)
	if err != nil {
		return nil, &Error{Status: 500, Detail: "Could not resolve members."}
	}
	defer rows.Close()
	users := []string{}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, &Error{Status: 500, Detail: "Could not resolve members."}
		}
		users = append(users, u)
	}
	if rows.Err() != nil {
		return nil, &Error{Status: 500, Detail: "Could not resolve members."}
	}
	if distinct := len(dedupe(memberIDs)); len(users) != distinct {
		return nil, errInvalid("invalidValue", "One or more members are not users of this organisation.")
	}
	return users, nil
}

func dedupe(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0:0]
	for _, v := range in {
		if k := strings.ToLower(v); !seen[k] {
			seen[k] = true
			out = append(out, v)
		}
	}
	return out
}

func addStudents(ctx context.Context, tx pgx.Tx, groupID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO group_members (group_id, user_id, role) SELECT $1, u, 'student' FROM unnest($2::uuid[]) u
		 ON CONFLICT (group_id, user_id) DO NOTHING`, groupID, userIDs); err != nil {
		return fmt.Errorf("scim: add students: %w", err)
	}
	return groups.EnrollInGroupCourses(ctx, tx, groupID, userIDs)
}

func removeStudents(ctx context.Context, tx pgx.Tx, groupID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM group_members WHERE group_id = $1 AND role = 'student' AND user_id = ANY($2::uuid[])`, groupID, userIDs); err != nil {
		return fmt.Errorf("scim: remove students: %w", err)
	}
	return nil
}

// NewGroup is a create request.
type NewGroup struct {
	DisplayName string
	ExternalID  *string
	Members     []string
}

func groupUniqueErr(err error) (error, bool) {
	if c, ok := uniqueViolation(err); ok {
		_ = c
		return errConflict("uniqueness", "A group with this externalId already exists."), true
	}
	return nil, false
}

// CreateGroup creates a root group and adds its members as students.
func (s *Service) CreateGroup(ctx context.Context, orgID, tokenID string, in NewGroup) (Group, error) {
	name := strings.TrimSpace(in.DisplayName)
	if name == "" {
		return Group{}, errInvalid("invalidValue", "displayName is required.")
	}
	slug, err := groups.Slug(name)
	if err != nil {
		return Group{}, fmt.Errorf("scim: group slug: %w", err)
	}
	var id string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		userIDs, e := resolveUsers(ctx, tx, orgID, in.Members)
		if e != nil {
			return e
		}
		// groups.created_by is NOT NULL: the token's creator, else an active owner.
		err := tx.QueryRow(ctx,
			`INSERT INTO groups (org_id, name, slug, scim_external_id, created_by)
			 SELECT $1, $2, $3, $4, COALESCE(
			   (SELECT created_by FROM scim_tokens WHERE id = $5 AND org_id = $1),
			   (SELECT user_id FROM org_members WHERE org_id = $1 AND role = 'owner' AND status = 'active' ORDER BY created_at LIMIT 1))
			 WHERE COALESCE(
			   (SELECT created_by FROM scim_tokens WHERE id = $5 AND org_id = $1),
			   (SELECT user_id FROM org_members WHERE org_id = $1 AND role = 'owner' AND status = 'active' LIMIT 1)) IS NOT NULL
			 RETURNING id`, orgID, name, slug, in.ExternalID, tokenID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return &Error{Status: 500, Detail: "The organisation has no owner to attribute the group to."}
		}
		if err != nil {
			return err
		}
		if err := addStudents(ctx, tx, id, userIDs); err != nil {
			return err
		}
		return writeAudit(ctx, tx, orgID, nil, "scim.group.created", "group", &id, nil,
			map[string]any{"name": name, "members": len(userIDs)})
	})
	if e, ok := groupUniqueErr(err); ok {
		return Group{}, e
	}
	if err != nil {
		return Group{}, wrap("create group", err)
	}
	return s.GetGroup(ctx, orgID, id)
}

// UpdateGroup applies changes: rename, externalId and student membership. The
// order is replace, then add, then remove.
func (s *Service) UpdateGroup(ctx context.Context, orgID, id string, c GroupChanges) (Group, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := getGroupRow(ctx, tx, orgID, id, true)
		if err != nil {
			return err
		}
		after := map[string]any{}
		if c.DisplayName != nil && strings.TrimSpace(*c.DisplayName) != "" && strings.TrimSpace(*c.DisplayName) != cur.name {
			name := strings.TrimSpace(*c.DisplayName)
			if _, err := tx.Exec(ctx, `UPDATE groups SET name = $2, updated_at = now() WHERE id = $1`, cur.id, name); err != nil {
				return err
			}
			after["name"] = name
		}
		if c.ExternalID.Set {
			if _, err := tx.Exec(ctx, `UPDATE groups SET scim_external_id = $2, updated_at = now() WHERE id = $1`, cur.id, c.ExternalID.Value); err != nil {
				return err
			}
			after["external_id"] = c.ExternalID.Value
		}
		if c.Replace != nil {
			users, e := resolveUsers(ctx, tx, orgID, *c.Replace)
			if e != nil {
				return e
			}
			if _, err := tx.Exec(ctx,
				`DELETE FROM group_members WHERE group_id = $1 AND role = 'student' AND NOT (user_id = ANY($2::uuid[]))`, cur.id, users); err != nil {
				return fmt.Errorf("scim: replace members: %w", err)
			}
			if err := addStudents(ctx, tx, cur.id, users); err != nil {
				return err
			}
			after["members_replaced"] = len(users)
		}
		if len(c.Add) > 0 {
			users, e := resolveUsers(ctx, tx, orgID, c.Add)
			if e != nil {
				return e
			}
			if err := addStudents(ctx, tx, cur.id, users); err != nil {
				return err
			}
			after["members_added"] = len(users)
		}
		if c.RemoveAll {
			if _, err := tx.Exec(ctx, `DELETE FROM group_members WHERE group_id = $1 AND role = 'student'`, cur.id); err != nil {
				return fmt.Errorf("scim: clear members: %w", err)
			}
			after["members_cleared"] = true
		}
		if len(c.Remove) > 0 {
			// Removing someone who is not a member (or no longer exists) is a no-op, not an error.
			valid := make([]string, 0, len(c.Remove))
			for _, m := range c.Remove {
				if _, err := uuid.Parse(m); err == nil {
					valid = append(valid, m)
				}
			}
			if _, err := tx.Exec(ctx,
				`DELETE FROM group_members gm USING org_members om
				 WHERE gm.group_id = $1 AND gm.role = 'student' AND om.user_id = gm.user_id
				   AND om.org_id = $2 AND om.id = ANY($3::uuid[])`, cur.id, orgID, valid); err != nil {
				return fmt.Errorf("scim: remove members: %w", err)
			}
			after["members_removed"] = len(valid)
		}
		if len(after) == 0 {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE groups SET updated_at = now() WHERE id = $1`, cur.id); err != nil {
			return err
		}
		return writeAudit(ctx, tx, orgID, nil, "scim.group.updated", "group", &cur.id, map[string]any{"name": cur.name}, after)
	})
	if e, ok := groupUniqueErr(err); ok {
		return Group{}, e
	}
	if err != nil {
		return Group{}, wrap("update group", err)
	}
	return s.GetGroup(ctx, orgID, id)
}

// DeleteGroup archives the group (and its subtree, as the app does). Members keep their accounts.
func (s *Service) DeleteGroup(ctx context.Context, orgID, id string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		cur, err := getGroupRow(ctx, tx, orgID, id, true)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`WITH RECURSIVE `+groups.SubtreeCTE("sub", "$1")+`
			 UPDATE groups SET status = 'archived', updated_at = now() WHERE org_id = $2 AND id IN (SELECT id FROM sub)`,
			cur.id, orgID); err != nil {
			return fmt.Errorf("scim: archive group: %w", err)
		}
		return writeAudit(ctx, tx, orgID, nil, "scim.group.archived", "group", &cur.id, map[string]any{"name": cur.name}, nil)
	})
	if err != nil {
		return wrap("delete group", err)
	}
	return nil
}
