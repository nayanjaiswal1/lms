package paths

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	remindTimeLayout = "15:04"

	NotifTypePathReminder = "path_reminder"
	pathReminderTitleFmt  = "Day %d is waiting: %s"
	pathReminderLinkFmt   = "/paths/%s"

	pathReminderPausedTitleFmt = "Day %d is here whenever you're ready: %s"

	pathReminderPauseDays = 3

	PrefPathReminder = "path_reminder"
)

type SetRemindRequest struct {
	RemindTime *string `json:"remind_time"`
}

func ValidRemindTime(s string) bool {
	t, err := time.Parse(remindTimeLayout, s)
	return err == nil && t.Format(remindTimeLayout) == s
}

func (r *Repo) RemindTime(ctx context.Context, userID, pathID string) (*string, error) {
	var t *string
	err := r.pool.QueryRow(ctx,
		`SELECT to_char(remind_time, 'HH24:MI') FROM user_paths WHERE user_id = $1 AND path_id = $2`, userID, pathID).Scan(&t)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("paths: get remind time: %w", err)
	}
	return t, nil
}

func (r *Repo) SetRemindTime(ctx context.Context, userID, pathID string, hhmm *string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE user_paths SET remind_time = $3::time WHERE user_id = $1 AND path_id = $2`, userID, pathID, hhmm)
	if err != nil {
		return fmt.Errorf("paths: set remind time: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (h *Handler) SetRemind(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SetRemindRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.RemindTime != nil && !ValidRemindTime(*req.RemindTime) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"remind_time": "remind_time must be a time as HH:MM (24-hour) or null.",
		})
		return
	}
	pathID := chi.URLParam(r, "id")
	if err := h.repo.SetRemindTime(r.Context(), claims.UserID, pathID, req.RemindTime); err != nil {
		writeDomainError(w, err)
		return
	}
	path, err := h.repo.GetPath(r.Context(), pathID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

type Reminders struct {
	pool  *pgxpool.Pool
	notif *notifications.Service

	unsubscribeLink func(userID string) string
}

func NewReminders(pool *pgxpool.Pool, notif *notifications.Service, unsubscribeLink func(userID string) string) *Reminders {
	return &Reminders{pool: pool, notif: notif, unsubscribeLink: unsubscribeLink}
}

type reminderCandidate struct {
	UserID, PathID, Slug, Title, OrgID, Timezone, RemindTime string
}

func (s *Reminders) reminderCandidates(ctx context.Context) ([]reminderCandidate, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT up.user_id, p.id, p.slug, p.name, COALESCE(p.org_id, om.org_id)::text,
		        COALESCE(NULLIF(prof.timezone, ''), 'UTC'), to_char(up.remind_time, 'HH24:MI')
		   FROM user_paths up
		   JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL
		   LEFT JOIN user_profiles prof ON prof.user_id = up.user_id
		   LEFT JOIN LATERAL (SELECT org_id FROM org_members
		                       WHERE user_id = up.user_id AND status = 'active' ORDER BY joined_at LIMIT 1) om ON true
		  WHERE up.remind_time IS NOT NULL AND up.started_on IS NOT NULL AND COALESCE(p.org_id, om.org_id) IS NOT NULL
		    AND COALESCE(prof.notifications->>$1::text, 'true') <> 'false'`, PrefPathReminder)
	if err != nil {
		return nil, fmt.Errorf("paths: reminder candidates: %w", err)
	}
	defer rows.Close()
	var out []reminderCandidate
	for rows.Next() {
		var c reminderCandidate
		if err := rows.Scan(&c.UserID, &c.PathID, &c.Slug, &c.Title, &c.OrgID, &c.Timezone, &c.RemindTime); err != nil {
			return nil, fmt.Errorf("paths: scan reminder candidate: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func reminderBody(plan DayPlan) string {
	var lines []string
	for _, it := range plan.Today {
		if it.Done {
			continue
		}
		line := "- " + it.Title
		if it.Cue != "" {
			line += " (" + it.Cue + ")"
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, "Nothing new today")
	}
	if n := len(plan.CarriedOver); n > 0 && !plan.Paused {
		lines = append(lines, fmt.Sprintf("%d carried over", n))
	}
	return strings.Join(lines, "\n")
}

func (s *Reminders) Run(ctx context.Context, now time.Time) (sent int, err error) {
	cands, err := s.reminderCandidates(ctx)
	if err != nil {
		return 0, err
	}
	for _, c := range cands {
		loc, lerr := time.LoadLocation(c.Timezone)
		if lerr != nil {
			loc = time.UTC
		}
		local := now.In(loc)
		if local.Format("15") != c.RemindTime[:2] {
			continue
		}
		plans, err := dayPlansIn(ctx, s.pool, c.OrgID, c.UserID, c.PathID, local)
		if err != nil {
			return sent, err
		}
		if len(plans) == 0 {
			continue
		}
		if open, carried := plans[0].Open(); open+carried == 0 || pauseTooLong(plans[0], local) {
			continue
		}
		if err := s.notify(ctx, c, plans[0]); err != nil {
			slog.ErrorContext(ctx, "paths: path reminder failed", "user_id", c.UserID, "path_id", c.PathID, "error", err)
			continue
		}
		sent++
	}
	return sent, nil
}

func pauseTooLong(plan DayPlan, local time.Time) bool {
	if !plan.Paused || plan.PausedSince == nil {
		return false
	}
	since, err := time.Parse(time.DateOnly, *plan.PausedSince)
	return err == nil && int(dateOf(local).Sub(since).Hours()/24) >= pathReminderPauseDays
}

func (s *Reminders) notify(ctx context.Context, c reminderCandidate, plan DayPlan) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: reminder begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	body := reminderBody(plan)
	titleFmt := pathReminderTitleFmt
	if plan.Paused {
		titleFmt = pathReminderPausedTitleFmt
	}
	link := fmt.Sprintf(pathReminderLinkFmt, c.Slug)
	entity := "path"
	if err := s.notif.Notify(ctx, tx, notifications.New{
		OrgID: c.OrgID, UserID: c.UserID, Type: NotifTypePathReminder,
		Title: fmt.Sprintf(titleFmt, plan.Day, c.Title), Body: &body, LinkURL: &link,
		EntityType: &entity, EntityID: &c.PathID, Priority: notifications.PriorityLow,
		DedupeKey: fmt.Sprintf("path-reminder:%s:%s", c.PathID, plan.LocalDate),
		AlsoEmail: true, UnsubscribeLink: s.unsubscribeLink(c.UserID),
	}); err != nil {
		return fmt.Errorf("paths: reminder notify: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: reminder commit: %w", err)
	}
	return nil
}
