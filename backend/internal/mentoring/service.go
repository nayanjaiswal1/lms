package mentoring

import (
	"context"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/ppp"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/coupons"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/tickets"
	"github.com/nayanjaiswal1/kit/pagination"
)

var ErrInvalid = errors.New("mentoring: invalid input")

type Service struct {
	repo        *Repo
	tickets     *tickets.Repo
	providers   *payments.Registry
	coupons     *coupons.Service
	coursesRepo *courses.Repo
	packs       PackConfirmer
	frontendURL string
	currency    string
	pricing     *ppp.Service
	billing     *billing.Service

	subscriptions SubscriptionEvents
}

type SubscriptionEvents interface {
	ApplyEvent(ctx context.Context, provider string, ev payments.SubscriptionEvent, eventRowID string) error

	RecordRefund(ctx context.Context, provider string, ev payments.Event) (matched bool, err error)
}

func (s *Service) SetSubscriptions(e SubscriptionEvents) { s.subscriptions = e }

func (s *Service) SetBilling(b *billing.Service) { s.billing = b }

func (s *Service) SetPricing(p *ppp.Service) { s.pricing = p }

type PackConfirmer interface {
	ConfirmPackPurchase(ctx context.Context, providerName, providerRef, paymentRef string, amountCents int, currency string, succeeded bool) (matched bool, err error)

	ReversePackPurchase(ctx context.Context, providerName, paymentRef string, amountCents int) (matched bool, err error)
}

func NewService(repo *Repo, ticketsRepo *tickets.Repo, providers *payments.Registry, couponsSvc *coupons.Service, coursesRepo *courses.Repo, packs PackConfirmer, cfg *config.Config) *Service {
	return &Service{
		repo: repo, tickets: ticketsRepo, providers: providers, coupons: couponsSvc, coursesRepo: coursesRepo,
		packs: packs, frontendURL: cfg.FrontendURL, currency: cfg.PaymentsCurrency,
	}
}

func (s *Service) RequestMentor(ctx context.Context, orgID, userID, courseID string) (tickets.Ticket, error) {
	enrolled, err := s.coursesRepo.IsEnrolled(ctx, userID, courseID)
	if err != nil {
		return tickets.Ticket{}, fmt.Errorf("mentoring: request mentor: check enrollment: %w", err)
	}
	if !enrolled {
		return tickets.Ticket{}, fmt.Errorf("%w: you must be enrolled in this course to request a mentor", ErrInvalid)
	}

	var ticket tickets.Ticket
	err = s.repo.tx(ctx, func(tx pgx.Tx) error {
		hasMentor, txErr := s.repo.HasActiveMentor(ctx, tx, orgID, userID)
		if txErr != nil {
			return txErr
		}
		if hasMentor {
			return ErrAlreadyHasMentor
		}
		created, txErr := s.tickets.CreateTx(ctx, tx, tickets.Ticket{
			OrgID:       orgID,
			Kind:        tickets.KindMentorship,
			RequesterID: userID,
			CourseID:    &courseID,
		})
		if txErr != nil {
			return txErr
		}
		ticket = created
		return nil
	})
	if err != nil {
		return tickets.Ticket{}, err
	}
	return ticket, nil
}

func (s *Service) ClaimTicket(ctx context.Context, orgID, ticketID, mentorID string) (tickets.Ticket, error) {
	return s.repo.ClaimTicket(ctx, orgID, ticketID, mentorID)
}

func (s *Service) AssignTicket(ctx context.Context, orgID, ticketID, mentorID, assignedBy string) (tickets.Ticket, error) {
	isMentor, err := s.repo.IsMentor(ctx, orgID, mentorID)
	if err != nil {
		return tickets.Ticket{}, fmt.Errorf("mentoring.AssignTicket: %w", err)
	}
	if !isMentor {
		return tickets.Ticket{}, fmt.Errorf("%w: mentor_id must be a mentor in this organization", ErrInvalid)
	}
	return s.repo.AssignTicket(ctx, orgID, ticketID, mentorID, assignedBy)
}

func (s *Service) CloseTicket(ctx context.Context, orgID, ticketID string) (tickets.Ticket, error) {
	return s.repo.CloseTicket(ctx, orgID, ticketID)
}

func (s *Service) GetTicket(ctx context.Context, orgID, ticketID string) (tickets.Ticket, error) {
	return s.tickets.Get(ctx, orgID, ticketID)
}

func (s *Service) ListMentorDirectory(ctx context.Context, orgID string) ([]MentorDirectoryEntry, error) {
	return s.repo.ListMentorDirectory(ctx, orgID)
}

func (s *Service) GetMentorProfile(ctx context.Context, orgID, mentorID string) (MentorProfile, error) {
	return s.repo.GetMentorProfile(ctx, orgID, mentorID)
}

func (s *Service) SetMentorVerified(ctx context.Context, orgID, mentorID string, verified bool, callerID string) error {
	isMentor, err := s.repo.IsMentor(ctx, orgID, mentorID)
	if err != nil {
		return fmt.Errorf("mentoring.SetMentorVerified: %w", err)
	}
	if !isMentor {
		return fmt.Errorf("%w: mentor_id must be a mentor in this organization", ErrInvalid)
	}
	return s.repo.SetMentorVerified(ctx, mentorID, verified, callerID)
}

func (s *Service) GetOrCreateConversation(ctx context.Context, orgID, studentID, mentorID string) (MentorConversation, error) {
	if studentID == mentorID {
		return MentorConversation{}, fmt.Errorf("%w: cannot start a conversation with yourself", ErrInvalid)
	}
	isMentor, err := s.repo.IsMentor(ctx, orgID, mentorID)
	if err != nil {
		return MentorConversation{}, fmt.Errorf("mentoring.GetOrCreateConversation: %w", err)
	}
	if !isMentor {
		return MentorConversation{}, fmt.Errorf("%w: mentor_id must be a mentor in this organization", ErrInvalid)
	}
	return s.repo.GetOrCreateConversation(ctx, orgID, studentID, mentorID)
}

func (s *Service) ListMyConversations(ctx context.Context, orgID, callerID string, p pagination.Params) (pagination.Page[MentorConversation], error) {
	return s.repo.ListMyConversations(ctx, orgID, callerID, p)
}

func (s *Service) SendConversationMessage(ctx context.Context, orgID, conversationID, senderID, body string) (DirectMessage, error) {
	if len(body) < 1 || len(body) > 4000 {
		return DirectMessage{}, fmt.Errorf("%w: message must be between 1 and 4000 characters", ErrInvalid)
	}
	conv, err := s.repo.GetConversation(ctx, orgID, conversationID)
	if err != nil {
		return DirectMessage{}, fmt.Errorf("mentoring.SendConversationMessage: %w", err)
	}
	if senderID != conv.StudentID && senderID != conv.MentorID {
		return DirectMessage{}, ErrForbidden
	}
	return s.repo.CreateDirectMessage(ctx, orgID, conversationID, senderID, body)
}

func (s *Service) ListConversationMessages(ctx context.Context, orgID, conversationID, callerID string, p pagination.Params) (pagination.Page[DirectMessage], error) {
	conv, err := s.repo.GetConversation(ctx, orgID, conversationID)
	if err != nil {
		return pagination.Page[DirectMessage]{}, fmt.Errorf("mentoring.ListConversationMessages: %w", err)
	}
	if callerID != conv.StudentID && callerID != conv.MentorID {
		return pagination.Page[DirectMessage]{}, ErrForbidden
	}
	return s.repo.ListDirectMessages(ctx, orgID, conversationID, p)
}

func (s *Service) ListTicketChangeRequests(ctx context.Context, orgID, ticketID string) ([]ChangeRequest, error) {
	if _, err := s.tickets.Get(ctx, orgID, ticketID); err != nil {
		return nil, fmt.Errorf("mentoring.ListTicketChangeRequests: %w", err)
	}
	return s.repo.ListChangeRequestsByTicket(ctx, ticketID)
}

func (s *Service) ListTicketReports(ctx context.Context, orgID, ticketID string) ([]Report, error) {
	if _, err := s.tickets.Get(ctx, orgID, ticketID); err != nil {
		return nil, fmt.Errorf("mentoring.ListTicketReports: %w", err)
	}
	return s.repo.ListReportsByTicket(ctx, ticketID)
}

func (s *Service) HasBeenMentoredBy(ctx context.Context, orgID, studentID, mentorID string) (bool, error) {
	return s.repo.HasBeenMentoredBy(ctx, orgID, studentID, mentorID)
}

func (s *Service) HasCompletedPurchase(ctx context.Context, userID, courseID string) (bool, error) {
	return s.repo.HasCompletedPurchase(ctx, userID, courseID)
}

func (s *Service) ReportMentor(ctx context.Context, orgID, mentorID, reporterID, reason, description string, ticketID *string) (Report, error) {
	if !IsValidReportReason(reason) {
		return Report{}, fmt.Errorf("%w: reason must be one of unresponsive, inappropriate_behavior, unqualified, other", ErrInvalid)
	}
	if len(description) < 10 || len(description) > 2000 {
		return Report{}, fmt.Errorf("%w: description must be between 10 and 2000 characters", ErrInvalid)
	}
	return s.repo.CreateReport(ctx, Report{
		OrgID:       orgID,
		MentorID:    mentorID,
		ReporterID:  reporterID,
		TicketID:    ticketID,
		Reason:      reason,
		Description: description,
	})
}

func (s *Service) ListReports(ctx context.Context, orgID string, status *string) ([]Report, error) {
	return s.repo.ListReports(ctx, orgID, status)
}

func (s *Service) ResolveReport(ctx context.Context, orgID, reportID, resolvedBy, status, note string) (Report, error) {
	if !IsValidReportResolution(status) {
		return Report{}, fmt.Errorf("%w: status must be resolved or dismissed", ErrInvalid)
	}
	return s.repo.ResolveReport(ctx, orgID, reportID, resolvedBy, status, note)
}

func (s *Service) RequestMentorChange(ctx context.Context, orgID, ticketID, studentID, reason string) (ChangeRequest, error) {
	if len(reason) < 10 || len(reason) > 1000 {
		return ChangeRequest{}, fmt.Errorf("%w: reason must be between 10 and 1000 characters", ErrInvalid)
	}
	ticket, err := s.tickets.Get(ctx, orgID, ticketID)
	if err != nil {
		return ChangeRequest{}, fmt.Errorf("mentoring.RequestMentorChange: %w", err)
	}
	if ticket.RequesterID != studentID {
		return ChangeRequest{}, ErrForbidden
	}
	if ticket.Status != TicketStatusAssigned {
		return ChangeRequest{}, fmt.Errorf("%w: only an assigned ticket can request a mentor change", ErrInvalid)
	}
	return s.repo.CreateChangeRequest(ctx, ChangeRequest{
		OrgID:     orgID,
		TicketID:  ticketID,
		StudentID: studentID,
		Reason:    reason,
	})
}

func (s *Service) ListChangeRequests(ctx context.Context, orgID string, status *string, p pagination.Params) (pagination.Page[ChangeRequest], error) {
	return s.repo.ListChangeRequests(ctx, orgID, status, p)
}

func (s *Service) ApproveChangeRequest(ctx context.Context, orgID, requestID, reviewedBy, note string) (ChangeRequest, tickets.Ticket, error) {
	return s.repo.ApproveChangeRequest(ctx, orgID, requestID, reviewedBy, note)
}

func (s *Service) DenyChangeRequest(ctx context.Context, orgID, requestID, reviewedBy, note string) (ChangeRequest, error) {
	return s.repo.DenyChangeRequest(ctx, orgID, requestID, reviewedBy, note)
}
