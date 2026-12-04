package assignments

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

const exportBatch = 500

type Recipient struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	State    string `json:"state"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
	Overdue  bool   `json:"overdue"`
	joinedAt time.Time
}

func (s *Service) Get(ctx context.Context, orgID, id string) (Assignment, error) {
	page, err := s.listWhere(ctx, orgID, id, pagination.Params{Limit: 1})
	if err != nil {
		return Assignment{}, err
	}
	if len(page.Items) == 0 {
		return Assignment{}, ErrNotFound
	}
	return page.Items[0], nil
}

func (s *Service) Recipients(ctx context.Context, orgID, id string, p pagination.Params) (pagination.Page[Recipient], error) {
	if _, err := s.Get(ctx, orgID, id); err != nil {
		return pagination.Page[Recipient]{}, err
	}
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Recipient]{
		Select: `WITH RECURSIVE ` + recipientsCTE(`ca.org_id = $1 AND ca.id = $2`) + `
			SELECT pr.user_id::text, u.name, u.email::text, pr.state, COALESCE(pr.done, 0), COALESCE(pr.total, 0),
			       pr.state <> 'completed' AND pr.due_at IS NOT NULL AND pr.due_at < now(), om.joined_at
			FROM prog pr
			JOIN users u ON u.id = pr.user_id
			JOIN org_members om ON om.org_id = pr.org_id AND om.user_id = pr.user_id
			WHERE TRUE`,
		Args:    []any{orgID, id},
		TimeCol: "om.joined_at",
		IDCol:   "pr.user_id",
		Scan: func(r pgx.Rows) (Recipient, error) {
			var x Recipient
			err := r.Scan(&x.UserID, &x.Name, &x.Email, &x.State, &x.Done, &x.Total, &x.Overdue, &x.joinedAt)
			return x, err
		},
		Key: func(x Recipient) (time.Time, string) { return x.joinedAt, x.UserID },
	})
	if err != nil {
		return pagination.Page[Recipient]{}, fmt.Errorf("assignments: recipients: %w", err)
	}
	return page, nil
}

var csvHeader = []string{"Name", "Email", "Status", "Items done", "Items total", "Overdue"}

func (s *Service) ExportCSV(ctx context.Context, orgID, id string, w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(csvHeader); err != nil {
		return fmt.Errorf("assignments: write header: %w", err)
	}
	p := pagination.Params{Limit: exportBatch}
	for {
		page, err := s.Recipients(ctx, orgID, id, p)
		if err != nil {
			return err
		}
		for _, x := range page.Items {
			overdue := "no"
			if x.Overdue {
				overdue = "yes"
			}
			if err := cw.Write([]string{httputil.CSVCell(x.Name), httputil.CSVCell(x.Email), x.State,
				strconv.Itoa(x.Done), strconv.Itoa(x.Total), overdue}); err != nil {
				return fmt.Errorf("assignments: write row: %w", err)
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("assignments: flush: %w", err)
		}
		if page.NextCursor == "" {
			return nil
		}
		at, last, err := pagination.DecodeCursor(page.NextCursor, "assignments")
		if err != nil {
			return fmt.Errorf("assignments: next page: %w", err)
		}
		p.After, p.AfterID = &at, last
	}
}

type Mine struct {
	AssignmentID string     `json:"assignment_id"`
	ContentType  string     `json:"content_type"`
	ContentID    string     `json:"content_id"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	DueAt        *time.Time `json:"due_at"`
	State        string     `json:"state"`
	Done         int        `json:"done"`
	Total        int        `json:"total"`
	Overdue      bool       `json:"overdue"`
}

func (s *Service) MyAssignments(ctx context.Context, orgID, userID string) ([]Mine, error) {
	rows, err := s.pool.Query(ctx,
		`WITH RECURSIVE ug(id) AS (
			SELECT group_id FROM group_members WHERE user_id = $2 AND role = 'student'
			UNION
			SELECT g.parent_id FROM groups g JOIN ug ON g.id = ug.id WHERE g.parent_id IS NOT NULL
		 ), `+recipientsCTE(`ca.org_id = $1 AND ca.content_type IN ('course', 'path') AND
			(ca.assignee_type = 'user' AND ca.assignee_id = $2 OR ca.assignee_type = 'group' AND ca.assignee_id IN (SELECT id FROM ug))`)+`
		 SELECT pr.assignment_id::text, pr.content_type, pr.content_id::text, COALESCE(c.title, pa.name, ''),
		        COALESCE(c.slug, pa.slug, ''), pr.due_at, pr.state, COALESCE(pr.done, 0), COALESCE(pr.total, 0),
		        pr.due_at IS NOT NULL AND pr.due_at < now()
		 FROM prog pr
		 LEFT JOIN courses c ON pr.content_type = 'course' AND c.id = pr.content_id
		 LEFT JOIN paths pa ON pr.content_type = 'path' AND pa.id = pr.content_id
		 WHERE pr.user_id = $2 AND pr.state <> 'completed'
		 ORDER BY pr.due_at ASC NULLS LAST, pr.assignment_id
		 LIMIT $3`, orgID, userID, myLimit)
	if err != nil {
		return nil, fmt.Errorf("assignments: mine: %w", err)
	}
	defer rows.Close()
	out := []Mine{}
	for rows.Next() {
		var m Mine
		if err := rows.Scan(&m.AssignmentID, &m.ContentType, &m.ContentID, &m.Title, &m.Slug, &m.DueAt,
			&m.State, &m.Done, &m.Total, &m.Overdue); err != nil {
			return nil, fmt.Errorf("assignments: scan mine: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
