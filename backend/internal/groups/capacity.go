package groups

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type AddResult struct {
	Added      []string `json:"added"`
	Waitlisted []string `json:"waitlisted"`
	Skipped    []string `json:"skipped"`
}

type WaitlistEntry struct {
	UserID   string    `json:"user_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Position int       `json:"position"`
	AddedAt  time.Time `json:"added_at"`
}

func lockCapacity(ctx context.Context, tx pgx.Tx, orgID, groupID string) (*int, error) {
	var maxMembers *int
	err := tx.QueryRow(ctx, `SELECT max_members FROM groups WHERE id = $1 AND org_id = $2 FOR UPDATE`, groupID, orgID).Scan(&maxMembers)
	if errors.Is(err, pgx.ErrNoRows) || isBadUUID(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("groups: lock capacity: %w", err)
	}
	return maxMembers, nil
}

func freeSeats(ctx context.Context, tx pgx.Tx, groupID string, maxMembers *int) (*int, error) {
	if maxMembers == nil {
		return nil, nil
	}
	var students int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM group_members WHERE group_id = $1 AND role = 'student'`, groupID).Scan(&students); err != nil {
		return nil, fmt.Errorf("groups: count students: %w", err)
	}
	free := max(*maxMembers-students, 0)
	return &free, nil
}

func fillFromWaitlist(ctx context.Context, tx pgx.Tx, groupID string, maxMembers *int) error {
	free, err := freeSeats(ctx, tx, groupID, maxMembers)
	if err != nil {
		return err
	}
	if free != nil && *free == 0 {
		return nil
	}
	rows, err := tx.Query(ctx,
		`WITH next AS (
		     DELETE FROM group_waitlist w
		     WHERE w.group_id = $1 AND w.user_id IN (
		         SELECT user_id FROM group_waitlist WHERE group_id = $1 ORDER BY added_at, user_id LIMIT $2)
		     RETURNING w.user_id, w.added_by)
		 INSERT INTO group_members (group_id, user_id, role, added_by)
		 SELECT $1, user_id, 'student', added_by FROM next
		 ON CONFLICT (group_id, user_id) DO NOTHING
		 RETURNING user_id`, groupID, free)
	if err != nil {
		return fmt.Errorf("groups: promote waitlist: %w", err)
	}
	promoted, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("groups: promote waitlist: %w", err)
	}
	return EnrollInGroupCourses(ctx, tx, groupID, promoted)
}

func (s *Service) AddStudents(ctx context.Context, orgID, groupID, addedBy string, userIDs []string) (AddResult, error) {
	res := AddResult{Added: []string{}, Waitlisted: []string{}, Skipped: []string{}}
	if len(userIDs) == 0 {
		return res, nil
	}
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var err error
		res, err = AddStudentsTx(ctx, tx, orgID, groupID, addedBy, userIDs)
		return err
	})
	if err != nil {
		return AddResult{}, err
	}
	return res, nil
}

func AddStudentsTx(ctx context.Context, tx pgx.Tx, orgID, groupID, addedBy string, userIDs []string) (AddResult, error) {
	res := AddResult{Added: []string{}, Waitlisted: []string{}, Skipped: []string{}}
	err := func() error {
		maxMembers, err := lockCapacity(ctx, tx, orgID, groupID)
		if err != nil {
			return err
		}
		if err := fillFromWaitlist(ctx, tx, groupID, maxMembers); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`SELECT u.id::text FROM unnest($3::uuid[]) WITH ORDINALITY AS u(id, ord)
			 JOIN org_members om ON om.org_id = $2 AND om.user_id = u.id
			 WHERE NOT EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = $1 AND m.user_id = u.id)
			 GROUP BY u.id ORDER BY min(u.ord)`, groupID, orgID, userIDs)
		if err != nil {
			return fmt.Errorf("groups: add students: candidates: %w", err)
		}
		candidates, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("groups: add students: candidates: %w", err)
		}
		free, err := freeSeats(ctx, tx, groupID, maxMembers)
		if err != nil {
			return err
		}
		seated := candidates
		if free != nil && len(candidates) > *free {
			seated, res.Waitlisted = candidates[:*free], candidates[*free:]
		}
		res.Added = seated
		picked := make(map[string]bool, len(candidates))
		for _, id := range candidates {
			picked[id] = true
		}
		for _, id := range userIDs {
			if key := strings.ToLower(id); !picked[key] {
				res.Skipped = append(res.Skipped, id)
				picked[key] = true
			}
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_members (group_id, user_id, role, added_by)
			 SELECT $1, u.id, 'student', $3 FROM unnest($2::uuid[]) AS u(id)
			 ON CONFLICT (group_id, user_id) DO NOTHING`, groupID, seated, addedBy); err != nil {
			return fmt.Errorf("groups: add students: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM group_waitlist WHERE group_id = $1 AND user_id = ANY($2::uuid[])`, groupID, seated); err != nil {
			return fmt.Errorf("groups: add students: leave waitlist: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_waitlist (group_id, user_id, added_by)
			 SELECT $1, u.id, $3 FROM unnest($2::uuid[]) WITH ORDINALITY AS u(id, ord) ORDER BY u.ord
			 ON CONFLICT (group_id, user_id) DO NOTHING`, groupID, res.Waitlisted, addedBy); err != nil {
			return fmt.Errorf("groups: add students: waitlist: %w", err)
		}
		return EnrollInGroupCourses(ctx, tx, groupID, seated)
	}()
	if err != nil {
		return AddResult{}, err
	}
	return res, nil
}

func (s *Service) RemoveMember(ctx context.Context, orgID, groupID, userID string, protectLead bool) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		maxMembers, err := lockCapacity(ctx, tx, orgID, groupID)
		if err != nil {
			return err
		}
		var role string
		err = tx.QueryRow(ctx,
			`DELETE FROM group_members WHERE group_id = $1 AND user_id = $2 AND NOT (is_lead AND $3) RETURNING role`,
			groupID, userID, protectLead).Scan(&role)
		if isBadUUID(err) {
			return ErrNotFound
		}
		if errors.Is(err, pgx.ErrNoRows) {
			lead, lErr := isLead(ctx, tx, groupID, userID)
			if lErr != nil {
				return lErr
			}
			if lead {
				return ErrLeadProtected
			}
			tag, wErr := tx.Exec(ctx, `DELETE FROM group_waitlist WHERE group_id = $1 AND user_id = $2`, groupID, userID)
			if wErr != nil {
				return fmt.Errorf("groups: remove from waitlist: %w", wErr)
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("groups: remove member: %w", err)
		}
		if role != RoleStudent {
			return nil
		}
		return fillFromWaitlist(ctx, tx, groupID, maxMembers)
	})
}

func (s *Service) ListWaitlist(ctx context.Context, orgID, groupID string) ([]WaitlistEntry, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT u.id, u.name, u.email, row_number() OVER (ORDER BY w.added_at, w.user_id)::int, w.added_at
		 FROM group_waitlist w
		 JOIN users u ON u.id = w.user_id
		 JOIN groups g ON g.id = w.group_id
		 WHERE w.group_id = $1 AND g.org_id = $2
		 ORDER BY w.added_at, w.user_id`, groupID, orgID)
	if err != nil {
		return nil, fmt.Errorf("groups: list waitlist: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (WaitlistEntry, error) {
		var e WaitlistEntry
		return e, row.Scan(&e.UserID, &e.Name, &e.Email, &e.Position, &e.AddedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("groups: list waitlist: %w", err)
	}
	return out, nil
}
