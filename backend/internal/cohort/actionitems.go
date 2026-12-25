package cohort

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
)

const (
	HandlerMaintenance = "cohort.maintenance"
	maintenanceBatch   = 200
)

type ActionItem struct {
	ID           string     `json:"id" db:"id"`
	SessionID    string     `json:"session_id" db:"session_id"`
	SessionTitle string     `json:"session_title" db:"session_title"`
	OwnerID      string     `json:"owner_id" db:"owner_id"`
	OwnerName    string     `json:"owner_name" db:"owner_name"`
	Description  string     `json:"description" db:"description"`
	DueOn        *string    `json:"due_on" db:"due_on"`
	Status       string     `json:"status" db:"status"`
	CompletedAt  *time.Time `json:"completed_at" db:"completed_at"`
	Carried      bool       `json:"carried" db:"carried"`
	Overdue      bool       `json:"overdue" db:"overdue"`
}

const (
	participantSQL = `(ms.mentor_id = $2 OR ms.student_id = $2 OR EXISTS (SELECT 1 FROM group_members gm WHERE gm.group_id = ms.group_id AND gm.user_id = $2))`

	actionItemCols = `i.id::text, i.session_id::text, src.title AS session_title, i.owner_id::text, u.name AS owner_name, i.description,
		i.due_on::text, i.status, i.completed_at, i.status = 'open' AND i.due_on < CURRENT_DATE AS overdue`
)

func (s *Service) SessionItems(ctx context.Context, orgID, sessionID, userID string) ([]ActionItem, error) {
	if _, err := one[string](ctx, s.pool, "session access",
		`SELECT ms.id::text FROM mentor_sessions ms WHERE ms.id = $1 AND ms.org_id = $3 AND `+participantSQL, sessionID, userID, orgID); err != nil {
		return nil, err
	}
	return list[ActionItem](ctx, s.pool, "action items",
		`SELECT `+actionItemCols+`, i.session_id <> cur.id AS carried
		 FROM mentor_sessions cur
		 JOIN mentor_sessions src ON src.id = cur.id OR (src.org_id = cur.org_id AND src.mentor_id = cur.mentor_id AND src.starts_at < cur.starts_at
		      AND src.student_id IS NOT DISTINCT FROM cur.student_id AND src.group_id IS NOT DISTINCT FROM cur.group_id)
		 JOIN session_action_items i ON i.session_id = src.id AND (src.id = cur.id OR i.status = 'open' OR i.completed_at > cur.starts_at)
		 JOIN users u ON u.id = i.owner_id
		 WHERE cur.id = $1 ORDER BY i.status <> 'open', i.due_on NULLS LAST, i.created_at, i.id LIMIT $2`, sessionID, listMax)
}

func (s *Service) MyItems(ctx context.Context, orgID, userID string) ([]ActionItem, error) {
	return list[ActionItem](ctx, s.pool, "my action items",
		`SELECT `+actionItemCols+`, false AS carried FROM session_action_items i JOIN mentor_sessions src ON src.id = i.session_id AND src.org_id = $1
		 JOIN users u ON u.id = i.owner_id WHERE i.owner_id = $2 AND i.status = 'open'
		 ORDER BY i.due_on NULLS LAST, i.created_at, i.id LIMIT $3`, orgID, userID, listMax)
}

func (s *Service) AddItem(ctx context.Context, orgID, sessionID, userID, ownerID, description, dueOn string) error {
	f := FieldError{}
	if description = strings.TrimSpace(description); description == "" || len([]rune(description)) > 500 {
		f["description"] = "Use 1 to 500 characters."
	}
	if dueOn != "" {
		if _, err := time.Parse(time.DateOnly, dueOn); err != nil {
			f["due_on"] = "Choose a date."
		}
	}
	if len(f) > 0 {
		return f
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		title, err := one[string](ctx, tx, "session for item",
			`SELECT ms.title FROM mentor_sessions ms WHERE ms.id = $1 AND ms.org_id = $3 AND ms.status <> 'cancelled' AND `+participantSQL, sessionID, userID, orgID)
		if err != nil {
			return err
		}
		id, err := one[string](ctx, tx, "add item",
			`INSERT INTO session_action_items (session_id, owner_id, description, due_on, created_by)
			 SELECT ms.id, $2, $3, NULLIF($4, '')::date, $5 FROM mentor_sessions ms WHERE ms.id = $1 AND `+participantSQL+` RETURNING id::text`,
			sessionID, ownerID, description, dueOn, userID)
		if errors.Is(err, ErrNotFound) {
			return FieldError{"owner_id": "Choose someone from this session."}
		}
		if err != nil || ownerID == userID {
			return err
		}
		return s.notify(ctx, tx, orgID, "assignment_action_item", "New action item from "+title, description, "/sessions/"+sessionID, "action-item:"+id, false, ownerID)
	})
}

func (s *Service) SetItemStatus(ctx context.Context, orgID, id, userID, status string) error {
	if status != "open" && status != "done" && status != "dropped" {
		return FieldError{"status": "Choose open, done or dropped."}
	}
	_, err := one[string](ctx, s.pool, "update item",
		`UPDATE session_action_items i SET status = $4, completed_at = CASE WHEN $4 = 'done' THEN now() END
		 FROM mentor_sessions ms WHERE ms.id = i.session_id AND i.id = $1 AND ms.org_id = $3 AND (i.owner_id = $2 OR ms.mentor_id = $2) RETURNING i.id::text`,
		id, userID, orgID, status)
	return err
}

func (s *Service) Maintain(ctx context.Context) error {
	type due struct {
		ID      string `db:"id"`
		GroupID string `db:"group_id"`
	}
	ready, err := list[due](ctx, s.pool, "homework ready for reviews",
		`SELECT id::text, group_id::text FROM homework WHERE peer_review_required AND peer_allocated_at IS NULL AND due_at < $1 ORDER BY due_at LIMIT $2`, s.now(), maintenanceBatch)
	if err != nil {
		return err
	}
	var failed error
	for _, h := range ready {
		if _, err := s.AllocateReviews(ctx, h.GroupID, h.ID); err != nil {
			slog.ErrorContext(ctx, "cohort: peer review allocation failed", "homework_id", h.ID, "error", err)
			failed = errors.Join(failed, err)
		}
	}
	return errors.Join(failed, s.remindOverdue(ctx))
}

func (s *Service) remindOverdue(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		type item struct {
			ID          string `db:"id"`
			OrgID       string `db:"org_id"`
			SessionID   string `db:"session_id"`
			OwnerID     string `db:"owner_id"`
			Description string `db:"description"`
		}
		items, err := list[item](ctx, tx, "overdue items",
			`UPDATE session_action_items i SET overdue_notified_at = now() FROM mentor_sessions ms
			 WHERE ms.id = i.session_id AND i.id IN (SELECT id FROM session_action_items WHERE status = 'open' AND overdue_notified_at IS NULL
			   AND due_on < CURRENT_DATE ORDER BY due_on LIMIT $1 FOR UPDATE SKIP LOCKED)
			 RETURNING i.id::text, ms.org_id::text, i.session_id::text, i.owner_id::text, i.description`, maintenanceBatch)
		if err != nil {
			return err
		}
		for _, it := range items {
			if err := s.notify(ctx, tx, it.OrgID, "assignment_action_item", "Overdue action item", it.Description, "/sessions/"+it.SessionID,
				"action-item-overdue:"+it.ID, false, it.OwnerID); err != nil {
				return err
			}
		}
		return nil
	})
}

type MaintenanceHandler struct{ svc *Service }

func NewMaintenanceHandler(svc *Service) *MaintenanceHandler { return &MaintenanceHandler{svc: svc} }

func (h *MaintenanceHandler) Handle(ctx context.Context, _ jobs.Job) error {
	if err := h.svc.Maintain(ctx); err != nil {
		return fmt.Errorf("cohort: maintenance: %w", err)
	}
	return nil
}
