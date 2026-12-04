package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
)

type mentorEscalationStep struct {
	Level int
	Days  int
}

var mentorEscalationSteps = []mentorEscalationStep{
	{Level: 1, Days: 1},
	{Level: 2, Days: 3},
	{Level: 3, Days: 7},
}

type staleMentorTicket struct {
	ID          string
	OrgID       string
	CourseTitle string
}

type contact struct {
	ID    string
	Email string
	Name  string
}

type MentorEscalationHandler struct {
	pool *pgxpool.Pool
	cfg  *config.Config
}

func NewMentorEscalationHandler(pool *pgxpool.Pool, cfg *config.Config) *MentorEscalationHandler {
	return &MentorEscalationHandler{pool: pool, cfg: cfg}
}

func (h *MentorEscalationHandler) Handle(ctx context.Context, _ jobs.Job) error {
	total := 0
	for _, step := range mentorEscalationSteps {
		n, err := h.escalateStep(ctx, step)
		if err != nil {
			return fmt.Errorf("handlers.mentor_escalation: level %d: %w", step.Level, err)
		}
		total += n
	}
	if total > 0 {
		slog.InfoContext(ctx, "handlers.mentor_escalation: tickets escalated", "count", total)
	}
	return nil
}

func (h *MentorEscalationHandler) escalateStep(ctx context.Context, step mentorEscalationStep) (int, error) {
	rows, err := h.pool.Query(ctx,
		`SELECT conv.id, conv.org_id, co.title
		 FROM conversations conv
		 JOIN courses co ON co.id = conv.course_id
		 WHERE conv.kind = 'mentorship'
		   AND conv.status = 'open'
		   AND conv.escalation_level < $1
		   AND conv.created_at <= now() - make_interval(days => $2::int)
		 LIMIT 500`,
		step.Level, step.Days,
	)
	if err != nil {
		return 0, fmt.Errorf("query stale tickets: %w", err)
	}
	var tickets []staleMentorTicket
	for rows.Next() {
		var t staleMentorTicket
		if err := rows.Scan(&t.ID, &t.OrgID, &t.CourseTitle); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan stale ticket: %w", err)
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("stale ticket rows: %w", err)
	}
	rows.Close()
	if len(tickets) == 0 {
		return 0, nil
	}

	mentorCache := map[string][]contact{}
	staffCache := map[string][]contact{}

	escalated := 0
	for _, t := range tickets {
		var recipients []contact
		if step.Level == 1 {
			recipients, err = h.orgMentors(ctx, t.OrgID, mentorCache)
		} else {
			recipients, err = h.orgAssignStaff(ctx, t.OrgID, staffCache)
		}
		if err != nil {
			return escalated, fmt.Errorf("resolve recipients for org %s: %w", t.OrgID, err)
		}

		for _, r := range recipients {
			if err := h.enqueueEmail(ctx,
				fmt.Sprintf("mentor_escalation:%s:%d:%s", t.ID, step.Level, r.ID),
				r.Email, r.Name, staffSubject(step.Level, t.CourseTitle), staffBody(step.Level, t.CourseTitle, h.cfg.FrontendURL),
			); err != nil {
				return escalated, err
			}
		}

		tag, err := h.pool.Exec(ctx,
			`UPDATE conversations SET escalation_level = $1 WHERE id = $2 AND escalation_level < $1`,
			step.Level, t.ID,
		)
		if err != nil {
			return escalated, fmt.Errorf("mark ticket %s escalated: %w", t.ID, err)
		}
		if tag.RowsAffected() > 0 {
			escalated++
		}
	}
	return escalated, nil
}

const (
	mentoringClaimTicketsPermission  = "mentoring.claim_tickets"
	mentoringAssignTicketsPermission = "mentoring.assign_tickets"
)

func (h *MentorEscalationHandler) permissionContacts(ctx context.Context, orgID, code string, cache map[string][]contact) ([]contact, error) {
	if c, ok := cache[orgID]; ok {
		return c, nil
	}
	ids, err := authz.NewRepo(h.pool).OrgPermissionHolders(ctx, orgID, code)
	if err != nil {
		return nil, fmt.Errorf("query %s holders: %w", code, err)
	}
	rows, err := h.pool.Query(ctx,
		`SELECT id, email, name FROM users WHERE id = ANY($1::uuid[]) AND email <> ''`, ids)
	if err != nil {
		return nil, fmt.Errorf("query %s holder contacts: %w", code, err)
	}
	defer rows.Close()
	contacts, err := scanContacts(rows)
	if err != nil {
		return nil, err
	}
	cache[orgID] = contacts
	return contacts, nil
}

func (h *MentorEscalationHandler) orgMentors(ctx context.Context, orgID string, cache map[string][]contact) ([]contact, error) {
	return h.permissionContacts(ctx, orgID, mentoringClaimTicketsPermission, cache)
}

func (h *MentorEscalationHandler) orgAssignStaff(ctx context.Context, orgID string, cache map[string][]contact) ([]contact, error) {
	return h.permissionContacts(ctx, orgID, mentoringAssignTicketsPermission, cache)
}

func scanContacts(rows pgx.Rows) ([]contact, error) {
	var contacts []contact
	for rows.Next() {
		var c contact
		if err := rows.Scan(&c.ID, &c.Email, &c.Name); err != nil {
			return nil, fmt.Errorf("scan contact: %w", err)
		}
		contacts = append(contacts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("contact rows: %w", err)
	}
	return contacts, nil
}

func (h *MentorEscalationHandler) enqueueEmail(ctx context.Context, idempKey, to, toName, subject, body string) error {
	payload, err := json.Marshal(map[string]any{
		"type":    "notification",
		"to":      to,
		"to_name": toName,
		"template_data": map[string]any{
			"subject": subject,
			"body":    body,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal escalation email payload: %w", err)
	}
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 VALUES ($1, 'queued', $2, $3, $4)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		HandlerEmailSend, jobs.PriorityNormal, payload, idempKey,
	); err != nil {
		return fmt.Errorf("insert escalation email job (to=%s): %w", to, err)
	}
	return nil
}

func staffSubject(level int, courseTitle string) string {
	switch level {
	case 1:
		return fmt.Sprintf("A student needs a mentor — %s", courseTitle)
	case 2:
		return fmt.Sprintf("Escalation: mentor ticket unassigned for 3 days — %s", courseTitle)
	default:
		return fmt.Sprintf("URGENT: mentor ticket unassigned for 7 days — %s", courseTitle)
	}
}

func staffBody(level int, courseTitle, frontendURL string) string {
	link := frontendURL + "/mentoring/tickets"
	switch level {
	case 1:
		return fmt.Sprintf("A student purchasing \"%s\" has been waiting a day for a mentor.\n\nClaim it here:\n%s", courseTitle, link)
	case 2:
		return fmt.Sprintf("A mentor ticket for \"%s\" has been open for 3 days with no mentor assigned. Please assign one.\n\n%s", courseTitle, link)
	default:
		return fmt.Sprintf("A mentor ticket for \"%s\" has been open for a full week with no mentor assigned. This needs immediate attention.\n\n%s", courseTitle, link)
	}
}
