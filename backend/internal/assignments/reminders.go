package assignments

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/notifications"
)

// Notification types and dedupe-key prefixes. One reminder and one overdue
// notice exist per (assignment, learner); the dedupe key makes a re-run, a
// retried job or two overlapping runs send nothing twice.
const (
	NotifTypeDue     = "assignment_due"
	NotifTypeOverdue = "assignment_overdue"

	dueKeyFmt     = "assignment-due:%s"
	overdueKeyFmt = "assignment-overdue:%s"

	// reminderBatch is how many notices one query hands out; every notified row
	// drops out of the next query, so the loop ends when none are left.
	reminderBatch = 500
	// overdueWindow stops a first run from flooding learners with notices for
	// deadlines that passed long ago.
	overdueWindow = 14 * 24 * time.Hour
)

// Reminders sends the "due soon" and "overdue" notifications from the jobs system.
type Reminders struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

// NewReminders builds the reminder sender.
func NewReminders(pool *pgxpool.Pool, notif *notifications.Service) *Reminders {
	return &Reminders{pool: pool, notif: notif}
}

type notice struct {
	assignmentID, orgID, userID, title, slug, contentType string
	dueAt                                                 time.Time
}

// Run sends every notice that is owed at now and returns how many it sent.
// It is idempotent: a learner who has finished, was already told, or whose
// assignment is not yet in its reminder window gets nothing.
func (s *Reminders) Run(ctx context.Context, now time.Time) (int, error) {
	total := 0
	for _, kind := range []string{NotifTypeDue, NotifTypeOverdue} {
		n, err := s.sendKind(ctx, kind, now)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func (s *Reminders) sendKind(ctx context.Context, kind string, now time.Time) (int, error) {
	pred, keyFmt := `ca.content_type IN ('course', 'path') AND ca.due_at IS NOT NULL AND ca.due_at > $1
		AND ca.due_at - make_interval(days => ca.remind_days_before::int) <= $1`, dueKeyFmt
	if kind == NotifTypeOverdue {
		pred, keyFmt = `ca.content_type IN ('course', 'path') AND ca.due_at IS NOT NULL AND ca.due_at <= $1
			AND ca.due_at > $1 - make_interval(secs => `+strconv.Itoa(int(overdueWindow.Seconds()))+`)`, overdueKeyFmt
	}
	sent := 0
	for {
		batch, err := s.pending(ctx, pred, keyFmt, now)
		if err != nil {
			return sent, err
		}
		for _, n := range batch {
			if err := s.notify(ctx, kind, keyFmt, n); err != nil {
				return sent, err
			}
			sent++
		}
		if len(batch) < reminderBatch {
			return sent, nil
		}
	}
}

// pending returns up to reminderBatch learners who still owe a notice for pred.
func (s *Reminders) pending(ctx context.Context, pred, keyFmt string, now time.Time) ([]notice, error) {
	rows, err := s.pool.Query(ctx,
		`WITH RECURSIVE `+recipientsCTE(pred)+`
		 SELECT pr.assignment_id::text, pr.org_id::text, pr.user_id::text, COALESCE(c.title, pa.name, ''),
		        COALESCE(c.slug, pa.slug, ''), pr.content_type, pr.due_at
		 FROM prog pr
		 LEFT JOIN courses c ON pr.content_type = 'course' AND c.id = pr.content_id
		 LEFT JOIN paths pa ON pr.content_type = 'path' AND pa.id = pr.content_id
		 WHERE pr.state <> 'completed'
		   AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.user_id = pr.user_id
		                   AND n.dedupe_key = format($2::text, pr.assignment_id))
		 ORDER BY pr.due_at, pr.assignment_id, pr.user_id
		 LIMIT $3`,
		now, keyFmt, reminderBatch)
	if err != nil {
		return nil, fmt.Errorf("assignments: pending notices: %w", err)
	}
	defer rows.Close()
	var out []notice
	for rows.Next() {
		var n notice
		if err := rows.Scan(&n.assignmentID, &n.orgID, &n.userID, &n.title, &n.slug, &n.contentType, &n.dueAt); err != nil {
			return nil, fmt.Errorf("assignments: scan notice: %w", err)
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Reminders) notify(ctx context.Context, kind, keyFmt string, n notice) error {
	title := fmt.Sprintf("Due %s: %s", n.dueAt.UTC().Format("2 Jan 2006"), n.title)
	if kind == NotifTypeOverdue {
		title = fmt.Sprintf("Overdue since %s: %s", n.dueAt.UTC().Format("2 Jan 2006"), n.title)
	}
	link := "/courses/" + n.slug
	if n.contentType == ContentPath {
		link = "/paths/" + n.slug
	}
	entity, key := "assignment", fmt.Sprintf(keyFmt, n.assignmentID)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("assignments: notice begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := s.notif.Notify(ctx, tx, notifications.New{
		OrgID: n.orgID, UserID: n.userID, Type: kind, Title: title, LinkURL: &link,
		EntityType: &entity, EntityID: &n.assignmentID, Priority: notifications.PriorityHigh,
		DedupeKey: key, AlsoEmail: true,
	}); err != nil {
		return fmt.Errorf("assignments: notify: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("assignments: notice commit: %w", err)
	}
	return nil
}
