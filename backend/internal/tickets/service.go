package tickets

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/mindforge/backend/internal/config"
	"github.com/nayanjaiswal1/kit/pagination"
)

var ErrInvalid = errors.New("tickets: invalid input")

type Service struct {
	repo *Repo
	cfg  *config.Config
}

func NewService(repo *Repo, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func canAccess(t Ticket, callerID string, canManage bool) bool {
	if callerID == t.RequesterID || canManage {
		return true
	}
	return t.AssignedTo != nil && *t.AssignedTo == callerID
}

func (s *Service) Kind(ctx context.Context, orgID, ticketID string) (string, error) {
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return "", err
	}
	return t.Kind, nil
}

func (s *Service) CreateSupportTicket(ctx context.Context, orgID, userID, subject, body string) (Ticket, error) {
	if len(subject) < 3 || len(subject) > 200 {
		return Ticket{}, fmt.Errorf("%w: subject must be between 3 and 200 characters", ErrInvalid)
	}
	if len(body) < 1 || len(body) > 4000 {
		return Ticket{}, fmt.Errorf("%w: message must be between 1 and 4000 characters", ErrInvalid)
	}
	category, priority := CategoryOther, PriorityNormal
	ticket, err := s.repo.CreateWithMessage(ctx, Ticket{
		OrgID: orgID, Kind: KindSupport, RequesterID: userID,
		Subject: &subject, Category: &category, Priority: &priority,
	}, body)
	if err != nil {
		return Ticket{}, err
	}
	s.notifyCreated(ctx, ticket)
	return ticket, nil
}

func (s *Service) Get(ctx context.Context, orgID, ticketID, callerID string, canManage bool) (TicketDetail, error) {
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return TicketDetail{}, err
	}
	if !canAccess(t, callerID, canManage) {
		return TicketDetail{}, ErrForbidden
	}
	msgs, err := s.repo.ListMessages(ctx, orgID, ticketID, t.Kind)
	if err != nil {
		return TicketDetail{}, fmt.Errorf("tickets: get detail: %w", err)
	}
	return TicketDetail{Ticket: t, Messages: msgs}, nil
}

func (s *Service) ListQueue(ctx context.Context, orgID, kind string, status, assignedTo *string, p pagination.Params) (pagination.Page[Ticket], error) {
	return s.repo.List(ctx, orgID, Filter{Kind: kind, Status: status, AssignedTo: assignedTo}, p)
}

func (s *Service) ListMine(ctx context.Context, orgID, userID string, kind *string, p pagination.Params) (pagination.Page[Ticket], error) {
	return s.repo.ListMine(ctx, orgID, userID, kind, p)
}

func (s *Service) SendMessage(ctx context.Context, orgID, ticketID, senderID, body string, canManage bool) (Message, error) {
	if len(body) < 1 || len(body) > 4000 {
		return Message{}, fmt.Errorf("%w: message must be between 1 and 4000 characters", ErrInvalid)
	}
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return Message{}, err
	}
	if !canAccess(t, senderID, canManage) {
		return Message{}, ErrForbidden
	}
	if t.Status == StatusClosed {
		return Message{}, fmt.Errorf("%w: this ticket is closed", ErrInvalid)
	}
	msg, err := s.repo.CreateMessage(ctx, orgID, ticketID, t.Kind, senderID, body)
	if err != nil {
		return Message{}, err
	}
	s.notifyReply(ctx, t, msg, senderID)
	return msg, nil
}

func (s *Service) ListMessages(ctx context.Context, orgID, ticketID, callerID string, canManage bool) ([]Message, error) {
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return nil, err
	}
	if !canAccess(t, callerID, canManage) {
		return nil, ErrForbidden
	}
	return s.repo.ListMessages(ctx, orgID, ticketID, t.Kind)
}

func (s *Service) SetStatus(ctx context.Context, orgID, ticketID, status, actorID string) (Ticket, error) {
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	if t.Kind != KindSupport {
		return Ticket{}, fmt.Errorf("%w: status can only be set directly on support tickets", ErrInvalid)
	}
	if !IsValidStatus(t.Kind, status) {
		return Ticket{}, fmt.Errorf("%w: status must be one of open, in_progress, resolved, closed", ErrInvalid)
	}
	return s.repo.UpdateStatus(ctx, orgID, ticketID, status, actorID)
}

func (s *Service) SetProperties(ctx context.Context, orgID, ticketID, category, priority string) (Ticket, error) {
	t, err := s.repo.Get(ctx, orgID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	if t.Kind != KindSupport {
		return Ticket{}, fmt.Errorf("%w: category and priority only apply to support tickets", ErrInvalid)
	}
	if !IsValidCategory(category) {
		return Ticket{}, fmt.Errorf("%w: category must be one of technical, billing, account, course_content, other", ErrInvalid)
	}
	if !IsValidPriority(priority) {
		return Ticket{}, fmt.Errorf("%w: priority must be one of low, normal, high", ErrInvalid)
	}
	return s.repo.UpdateProperties(ctx, orgID, ticketID, category, priority)
}

func threadDomain(emailFrom string) string {
	if i := strings.LastIndex(emailFrom, "@"); i >= 0 {
		return emailFrom[i+1:]
	}
	return "mindforge.local"
}

func rootMessageID(domain, ticketID string) string {
	return fmt.Sprintf("<ticket-%s@%s>", ticketID, domain)
}

func childMessageID(domain, ticketID, suffix string) string {
	return fmt.Sprintf("<ticket-%s-%s@%s>", ticketID, suffix, domain)
}

func (s *Service) notifyCreated(ctx context.Context, t Ticket) {
	domain := threadDomain(s.cfg.EmailFrom)
	root := rootMessageID(domain, t.ID)
	link := s.cfg.FrontendURL + "/support?ticket=" + t.ID
	subject := *t.Subject

	if requester, err := s.repo.userContact(ctx, t.RequesterID); err != nil {
		slog.ErrorContext(ctx, "tickets: resolve requester contact", "ticket_id", t.ID, "error", err)
	} else if requester.Email != "" {
		greeting := "Hi"
		if requester.Name != "" {
			greeting = "Hi " + requester.Name
		}
		body := fmt.Sprintf("%s,\n\nWe've received your support ticket \"%s\" and will get back to you soon.\n\nView it here:\n%s\n\nThe MindForge Team",
			greeting, subject, link)
		if err := s.repo.enqueueEmail(ctx, "ticket-created-requester:"+t.ID, requester.Email, requester.Name,
			"We've received your ticket: "+subject, body,
			childMessageID(domain, t.ID, "created-requester"), root,
		); err != nil {
			slog.ErrorContext(ctx, "tickets: enqueue requester confirmation", "ticket_id", t.ID, "error", err)
		}
	}

	staff, err := s.repo.manageContacts(ctx, t.OrgID, ManagePermission[KindSupport])
	if err != nil {
		slog.ErrorContext(ctx, "tickets: resolve support staff contacts", "ticket_id", t.ID, "error", err)
		return
	}
	body := fmt.Sprintf("A new support ticket was raised.\n\nSubject: %s\n\nView it here:\n%s", subject, link)
	for _, staffer := range staff {
		if err := s.repo.enqueueEmail(ctx, fmt.Sprintf("ticket-created-staff:%s:%s", t.ID, staffer.ID), staffer.Email, staffer.Name,
			"New support ticket: "+subject, body,
			childMessageID(domain, t.ID, "created-staff-"+staffer.ID), root,
		); err != nil {
			slog.ErrorContext(ctx, "tickets: enqueue staff alert", "ticket_id", t.ID, "staff_id", staffer.ID, "error", err)
		}
	}
}

func (s *Service) notifyReply(ctx context.Context, t Ticket, msg Message, senderID string) {
	domain := threadDomain(s.cfg.EmailFrom)
	root := rootMessageID(domain, t.ID)
	subject := "your mentor ticket"
	link := s.cfg.FrontendURL + "/mentoring/tickets/" + t.ID + "/chat"
	if t.Kind == KindSupport {
		subject = *t.Subject
		link = s.cfg.FrontendURL + "/support?ticket=" + t.ID
	}
	body := fmt.Sprintf("There's a new reply on ticket \"%s\":\n\n%s\n\nView the full conversation:\n%s", subject, msg.Body, link)

	var recipients []contact
	var err error
	switch {
	case senderID == t.RequesterID && t.AssignedTo != nil:
		var c contact
		if c, err = s.repo.userContact(ctx, *t.AssignedTo); err == nil {
			recipients = []contact{c}
		}
	case senderID == t.RequesterID:
		recipients, err = s.repo.manageContacts(ctx, t.OrgID, ManagePermission[t.Kind])
	default:
		var c contact
		if c, err = s.repo.userContact(ctx, t.RequesterID); err == nil {
			recipients = []contact{c}
		}
	}
	if err != nil {
		slog.ErrorContext(ctx, "tickets: resolve reply-notification recipients", "ticket_id", t.ID, "error", err)
		return
	}

	for _, r := range recipients {
		if r.Email == "" {
			continue
		}
		if err := s.repo.enqueueEmail(ctx, fmt.Sprintf("ticket-reply:%s:%s", msg.ID, r.ID), r.Email, r.Name,
			"New reply on your ticket: "+subject, body,
			childMessageID(domain, t.ID, "reply-"+msg.ID+"-"+r.ID), root,
		); err != nil {
			slog.ErrorContext(ctx, "tickets: enqueue reply notification", "ticket_id", t.ID, "recipient_id", r.ID, "error", err)
		}
	}
}
