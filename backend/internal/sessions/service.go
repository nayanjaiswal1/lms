package sessions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/meetings"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/validate"
)

type CalendarProjector interface {
	CreateEvent(ctx context.Context, e calendar.Event, attendeeUserIDs []string) (calendar.Event, error)
	DeleteEvent(ctx context.Context, orgID, eventID, callerID, scope string, occurrenceStartsAt *time.Time) error
	UpdateEvent(ctx context.Context, orgID, eventID, callerID, scope string, occurrenceStartsAt *time.Time, patch calendar.Event) (calendar.Event, error)
}

type Service struct {
	repo        *Repo
	calendar    CalendarProjector
	providers   *payments.Registry
	currency    string
	frontendURL string
	links       *meetings.Service
	notif       *notifications.Service
}

func NewService(repo *Repo, cal CalendarProjector, providers *payments.Registry, cfg *config.Config) *Service {
	return &Service{
		repo:        repo,
		calendar:    cal,
		providers:   providers,
		currency:    cfg.PaymentsCurrency,
		frontendURL: cfg.FrontendURL,
	}
}

func (s *Service) Repo() *Repo { return s.repo }

func (s *Service) SetMeetings(m *meetings.Service) { s.links = m }

func (s *Service) SetNotifications(n *notifications.Service) { s.notif = n }

func (s *Service) SetBilling(b *billing.Service) { s.repo.billing = b }

func (s *Service) GetConfig(ctx context.Context, orgID string) (Config, error) {
	return s.repo.GetConfig(ctx, orgID)
}

func (s *Service) UpdateConfig(ctx context.Context, c Config) (Config, error) {
	switch {
	case c.CancelCutoffHours < 0 || c.CancelCutoffHours > 336:
		return Config{}, fmt.Errorf("%w: cancellation cutoff must be between 0 and 336 hours", ErrInvalid)
	case c.MinNoticeHours < 0 || c.MinNoticeHours > 336:
		return Config{}, fmt.Errorf("%w: minimum notice must be between 0 and 336 hours", ErrInvalid)
	case c.BookingHorizonDays < 1 || c.BookingHorizonDays > 365:
		return Config{}, fmt.Errorf("%w: booking horizon must be between 1 and 365 days", ErrInvalid)
	case c.MaxUpcomingPerStudent < 1 || c.MaxUpcomingPerStudent > 100:
		return Config{}, fmt.Errorf("%w: the upcoming-session limit must be between 1 and 100", ErrInvalid)
	case c.DefaultDuration < 5 || c.DefaultDuration > 480:
		return Config{}, fmt.Errorf("%w: default duration must be between 5 and 480 minutes", ErrInvalid)
	case len(c.PaymentNote) > 1000:
		return Config{}, fmt.Errorf("%w: keep the payment details under 1000 characters", ErrInvalid)
	case c.MeetingURL != "" && !validMeetingURL(c.MeetingURL):
		return Config{}, fmt.Errorf("%w: the meeting link must start with https://", ErrInvalid)
	}
	return s.repo.UpsertConfig(ctx, c)
}

func (s *Service) ListAvailability(ctx context.Context, orgID, mentorID string) ([]AvailabilityRule, []AvailabilityException, error) {
	rules, err := s.repo.ListRules(ctx, orgID, mentorID)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now()
	exceptions, err := s.repo.ListExceptions(ctx, orgID, mentorID, now.AddDate(0, 0, -7), now.AddDate(0, 0, 180))
	if err != nil {
		return nil, nil, err
	}
	return rules, exceptions, nil
}

func (s *Service) ReplaceAvailability(ctx context.Context, orgID, mentorID string, rules []AvailabilityRule) ([]AvailabilityRule, error) {
	isMentor, err := s.repo.IsMentorInOrg(ctx, orgID, mentorID)
	if err != nil {
		return nil, err
	}
	if !isMentor {
		return nil, fmt.Errorf("%w: only a mentor can publish availability", ErrForbidden)
	}
	for i := range rules {
		rules[i].OrgID = orgID
		rules[i].MentorID = mentorID
		if rules[i].Timezone == "" {
			rules[i].Timezone = "UTC"
		}
		if rules[i].SlotMinutes == 0 {
			rules[i].SlotMinutes = 30
		}
		if err := validateRule(rules[i]); err != nil {
			return nil, err
		}
	}
	return s.repo.ReplaceRules(ctx, orgID, mentorID, rules)
}

func (s *Service) AddException(ctx context.Context, e AvailabilityException) (AvailabilityException, error) {
	if e.Timezone == "" {
		e.Timezone = "UTC"
	}
	if e.SlotMinutes == 0 {
		e.SlotMinutes = 30
	}
	if err := validateException(e); err != nil {
		return AvailabilityException{}, err
	}
	return s.repo.CreateException(ctx, e)
}

func (s *Service) DeleteException(ctx context.Context, orgID, mentorID, id string) error {
	return s.repo.DeleteException(ctx, orgID, mentorID, id)
}

func (s *Service) Slots(ctx context.Context, orgID, mentorID string, from, to time.Time) ([]Slot, error) {
	cfg, err := s.repo.GetConfig(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, ErrBookingDisabled
	}
	rules, err := s.repo.ListRules(ctx, orgID, mentorID)
	if err != nil {
		return nil, err
	}
	exceptions, err := s.repo.ListExceptions(ctx, orgID, mentorID, from, to)
	if err != nil {
		return nil, err
	}
	busy, err := s.repo.BusyRanges(ctx, orgID, mentorID, from, to)
	if err != nil {
		return nil, err
	}
	return ExpandSlots(rules, exceptions, busy, from, to, time.Now(), cfg)
}

type BookRequest struct {
	OrgID      string
	CallerID   string
	MentorID   string
	StudentID  string
	GroupID    string
	Title      string
	Agenda     string
	MeetingURL string
	StartsAt   time.Time
	EndsAt     time.Time
}

func (s *Service) Book(ctx context.Context, req BookRequest) (Session, error) {
	cfg, err := s.repo.GetConfig(ctx, req.OrgID)
	if err != nil {
		return Session{}, err
	}
	if !cfg.Enabled {
		return Session{}, ErrBookingDisabled
	}

	if (req.StudentID == "") == (req.GroupID == "") {
		return Session{}, fmt.Errorf("%w: a session is booked for either one student or one group", ErrInvalid)
	}
	if !validate.ValidRange(req.StartsAt, req.EndsAt) {
		return Session{}, fmt.Errorf("%w: the session must end after it starts", ErrInvalid)
	}
	if req.Title == "" {
		req.Title = "Mentor session"
	}
	if len(req.Title) > 200 {
		return Session{}, fmt.Errorf("%w: title must be 200 characters or fewer", ErrInvalid)
	}

	if req.MeetingURL == "" {
		req.MeetingURL = cfg.MeetingURL
	}

	now := time.Now()
	if req.StartsAt.Before(now.Add(time.Duration(cfg.MinNoticeHours) * time.Hour)) {
		return Session{}, fmt.Errorf("%w: sessions must be booked at least %d hour(s) in advance", ErrInvalid, cfg.MinNoticeHours)
	}
	if req.StartsAt.After(now.AddDate(0, 0, cfg.BookingHorizonDays)) {
		return Session{}, fmt.Errorf("%w: sessions cannot be booked more than %d days ahead", ErrInvalid, cfg.BookingHorizonDays)
	}

	isMentor, err := s.repo.IsMentorInOrg(ctx, req.OrgID, req.MentorID)
	if err != nil {
		return Session{}, err
	}
	if !isMentor {
		return Session{}, fmt.Errorf("%w: that user is not a mentor in this organization", ErrInvalid)
	}

	if req.StudentID != "" && req.CallerID != req.StudentID && req.CallerID != req.MentorID {
		return Session{}, ErrForbidden
	}
	if req.StudentID != "" {
		member, err := s.repo.IsOrgMember(ctx, req.OrgID, req.StudentID)
		if err != nil {
			return Session{}, err
		}
		if !member {
			return Session{}, fmt.Errorf("%w: that student is not a member of this organization", ErrInvalid)
		}
	}

	var created Session
	err = s.repo.tx(ctx, func(tx pgx.Tx) error {
		if req.StudentID != "" {
			upcoming, txErr := s.repo.CountUpcomingForStudent(ctx, tx, req.OrgID, req.StudentID)
			if txErr != nil {
				return txErr
			}
			if upcoming >= cfg.MaxUpcomingPerStudent {
				return ErrTooManyUpcoming
			}

			if cfg.RequireCredits {
				if txErr := s.repo.lockUserCredits(ctx, tx, req.OrgID, req.StudentID); txErr != nil {
					return txErr
				}
				balance, txErr := s.repo.creditBalanceTx(ctx, tx, req.OrgID, req.StudentID)
				if txErr != nil {
					return txErr
				}
				if balance < 1 {
					return ErrInsufficientCredits
				}
			}
		}

		session := Session{
			OrgID: req.OrgID, MentorID: req.MentorID, Title: req.Title,
			StartsAt: req.StartsAt, EndsAt: req.EndsAt, BookedBy: req.CallerID,
		}
		if req.StudentID != "" {
			session.StudentID = &req.StudentID
		}
		if req.GroupID != "" {
			session.GroupID = &req.GroupID
		}
		if req.Agenda != "" {
			session.Agenda = &req.Agenda
		}
		if req.MeetingURL != "" {
			session.MeetingURL = &req.MeetingURL
		}

		var txErr error
		created, txErr = s.repo.CreateSessionTx(ctx, tx, session)
		if txErr != nil {
			return txErr
		}
		if req.MeetingURL == "" {
			provider, txErr := s.links.RequestLinkTx(ctx, tx, req.OrgID, created.ID)
			if txErr != nil {
				return txErr
			}
			if provider != "" {
				pending := meetings.LinkPending
				created.MeetingProvider, created.LinkStatus = &provider, &pending
			}
		}

		if req.StudentID != "" && cfg.RequireCredits {
			if _, txErr := s.repo.insertLedgerTx(ctx, tx, req.OrgID, req.StudentID, -1,
				ReasonBooking, &created.ID, nil, nil, &req.CallerID); txErr != nil {
				return txErr
			}
		}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	s.tellOther(ctx, created, req.CallerID, "booked")

	eventID, err := s.projectToCalendar(ctx, created)
	if err != nil {
		slog.Error("sessions: session booked but calendar projection failed",
			"session_id", created.ID, "err", err)
		return created, nil
	}
	if err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		return s.repo.SetCalendarEventIDTx(ctx, tx, created.ID, eventID)
	}); err != nil {
		slog.Error("sessions: could not link calendar event to session",
			"session_id", created.ID, "event_id", eventID, "err", err)
		return created, nil
	}
	created.CalendarEventID = &eventID
	return created, nil
}

func (s *Service) projectToCalendar(ctx context.Context, sess Session) (string, error) {
	attendees := []string{sess.MentorID}
	if sess.StudentID != nil {
		attendees = append(attendees, *sess.StudentID)
	}
	if sess.GroupID != nil {
		members, err := s.repo.ListGroupMemberIDs(ctx, sess.OrgID, *sess.GroupID)
		if err != nil {
			return "", err
		}
		attendees = append(attendees, members...)
	}

	entityType := "mentor_session"
	endsAt := sess.EndsAt
	event := calendar.Event{
		OrgID:      sess.OrgID,
		CreatedBy:  sess.BookedBy,
		EventType:  calendar.EventTypeMentorSession,
		Title:      sess.Title,
		Notes:      sess.Agenda,
		MeetingURL: sess.MeetingURL,
		StartsAt:   sess.StartsAt,
		EndsAt:     &endsAt,
		Visibility: calendar.VisibilityShared,
		GroupID:    sess.GroupID,
		EntityType: &entityType,
		EntityID:   &sess.ID,
	}
	created, err := s.calendar.CreateEvent(ctx, event, attendees)
	if err != nil {
		return "", fmt.Errorf("sessions: project to calendar: %w", err)
	}
	return created.ID, nil
}

type CancelResult struct {
	Session       Session `json:"session"`
	CreditRefund  bool    `json:"credit_refunded"`
	WithinCutoff  bool    `json:"within_cutoff"`
	CutoffHours   int     `json:"cutoff_hours"`
	AlreadyClosed bool    `json:"already_closed"`
}

func (s *Service) Cancel(ctx context.Context, orgID, sessionID, callerID, reason string) (CancelResult, error) {
	cfg, err := s.repo.GetConfig(ctx, orgID)
	if err != nil {
		return CancelResult{}, err
	}

	var result CancelResult
	result.CutoffHours = cfg.CancelCutoffHours

	err = s.repo.tx(ctx, func(tx pgx.Tx) error {
		sess, txErr := s.repo.getSessionUnscoped(ctx, tx, orgID, sessionID)
		if txErr != nil {
			return txErr
		}
		if sess.MentorID != callerID && (sess.StudentID == nil || *sess.StudentID != callerID) && sess.BookedBy != callerID {
			return ErrForbidden
		}
		if sess.Status != StatusScheduled {
			result.Session = sess
			result.AlreadyClosed = true
			return nil
		}

		var reasonPtr *string
		if reason != "" {
			reasonPtr = &reason
		}
		transitioned, txErr := s.repo.CancelSessionTx(ctx, tx, sessionID, callerID, reasonPtr)
		if txErr != nil {
			return txErr
		}
		if !transitioned {
			result.Session = sess
			result.AlreadyClosed = true
			return nil
		}

		cutoff := sess.StartsAt.Add(-time.Duration(cfg.CancelCutoffHours) * time.Hour)
		result.WithinCutoff = time.Now().After(cutoff)
		byMentor := callerID == sess.MentorID

		if sess.StudentID != nil && cfg.RequireCredits && (!result.WithinCutoff || byMentor) {
			if txErr := s.repo.lockUserCredits(ctx, tx, orgID, *sess.StudentID); txErr != nil {
				return txErr
			}

			inserted, txErr := s.repo.insertLedgerTx(ctx, tx, orgID, *sess.StudentID, 1,
				ReasonCancellationRefund, &sessionID, nil, nil, &callerID)
			if txErr != nil {
				return txErr
			}
			result.CreditRefund = inserted
		}

		sess.Status = StatusCancelled
		sess.CancelledBy = &callerID
		sess.CancelReason = reasonPtr
		result.Session = sess
		return nil
	})
	if err != nil {
		return CancelResult{}, err
	}

	if !result.AlreadyClosed {
		s.tellOther(ctx, result.Session, callerID, "cancelled")
	}
	if !result.AlreadyClosed && result.Session.CalendarEventID != nil {
		if err := s.calendar.DeleteEvent(ctx, orgID, *result.Session.CalendarEventID, callerID, calendar.ScopeSingle, nil); err != nil {
			slog.Error("sessions: session cancelled but calendar event remains",
				"session_id", sessionID, "event_id", *result.Session.CalendarEventID, "err", err)
		}
	}
	return result, nil
}

func (s *Service) RetryLink(ctx context.Context, orgID, sessionID, callerID string) error {
	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return err
	}
	if sess.MentorID != callerID {
		return ErrForbidden
	}
	return s.repo.RetryLink(ctx, orgID, sessionID)
}

func (s *Service) SetOutcome(ctx context.Context, orgID, sessionID, callerID, status string) (Session, error) {
	if status != StatusCompleted && status != StatusNoShow {
		return Session{}, fmt.Errorf("%w: outcome must be completed or no_show", ErrInvalid)
	}
	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return Session{}, err
	}
	if sess.MentorID != callerID {
		return Session{}, ErrForbidden
	}
	if sess.StartsAt.After(time.Now()) {
		return Session{}, fmt.Errorf("%w: a session cannot be closed out before it starts", ErrInvalid)
	}
	return s.repo.SetOutcome(ctx, orgID, sessionID, status)
}

func (s *Service) SubmitFeedback(ctx context.Context, orgID, sessionID, callerID string, rating int, comment string) (Feedback, error) {
	if rating < 1 || rating > 5 {
		return Feedback{}, fmt.Errorf("%w: rating must be between 1 and 5", ErrInvalid)
	}
	if len(comment) > 2000 {
		return Feedback{}, fmt.Errorf("%w: comment must be 2000 characters or fewer", ErrInvalid)
	}
	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return Feedback{}, err
	}
	if sess.Status == StatusCancelled {
		return Feedback{}, fmt.Errorf("%w: a cancelled session cannot be rated", ErrInvalid)
	}
	if sess.EndsAt.After(time.Now()) {
		return Feedback{}, fmt.Errorf("%w: feedback opens once the session has ended", ErrInvalid)
	}

	role := RoleStudent
	if callerID == sess.MentorID {
		role = RoleMentor
	}
	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}
	return s.repo.UpsertFeedback(ctx, Feedback{
		SessionID: sessionID, AuthorID: callerID, AuthorRole: role,
		Rating: rating, Comment: commentPtr,
	})
}

func (s *Service) SaveNotes(ctx context.Context, orgID, sessionID, callerID, body string, visibleToStudent bool) (Notes, error) {
	if len(body) > 20000 {
		return Notes{}, fmt.Errorf("%w: notes must be 20000 characters or fewer", ErrInvalid)
	}
	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return Notes{}, err
	}
	if sess.MentorID != callerID {
		return Notes{}, ErrForbidden
	}
	return s.repo.UpsertNotes(ctx, Notes{
		SessionID: sessionID, MentorID: callerID, Body: body, VisibleToStudent: visibleToStudent,
	})
}

type SessionDetail struct {
	Session  Session    `json:"session"`
	Feedback []Feedback `json:"feedback"`
	Notes    *Notes     `json:"notes"`

	MyFeedback *Feedback `json:"my_feedback"`
}

func (s *Service) GetDetail(ctx context.Context, orgID, sessionID, callerID string) (SessionDetail, error) {
	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return SessionDetail{}, err
	}
	feedback, err := s.repo.ListFeedback(ctx, sessionID)
	if err != nil {
		return SessionDetail{}, err
	}
	notes, err := s.repo.GetNotes(ctx, sessionID, callerID == sess.MentorID)
	if err != nil {
		return SessionDetail{}, err
	}

	detail := SessionDetail{Session: sess, Feedback: feedback, Notes: notes}
	for i := range feedback {
		if feedback[i].AuthorID == callerID {
			detail.MyFeedback = &feedback[i]
			break
		}
	}
	return detail, nil
}

func (s *Service) ListSessions(ctx context.Context, orgID, callerID, scope string, limit int) ([]Session, error) {
	switch scope {
	case ScopeUpcoming, ScopePast, ScopeAll:
	case "":
		scope = ScopeAll
	default:
		return nil, fmt.Errorf("%w: scope must be upcoming, past, or all", ErrInvalid)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.ListSessions(ctx, orgID, callerID, scope, limit)
}

func (s *Service) MenteeProgress(ctx context.Context, orgID, mentorID, studentID string) (MenteeProgress, error) {
	isMentor, err := s.repo.IsMentorInOrg(ctx, orgID, mentorID)
	if err != nil {
		return MenteeProgress{}, err
	}
	if !isMentor {
		return MenteeProgress{}, ErrForbidden
	}
	hasMentored, err := s.repo.HasMentoredStudent(ctx, orgID, mentorID, studentID)
	if err != nil {
		return MenteeProgress{}, err
	}
	if !hasMentored {
		return MenteeProgress{}, ErrForbidden
	}
	return s.repo.MenteeProgress(ctx, orgID, mentorID, studentID)
}

func (s *Service) Reschedule(ctx context.Context, orgID, sessionID, callerID string, startsAt, endsAt time.Time) (Session, error) {
	if !validate.ValidRange(startsAt, endsAt) {
		return Session{}, fmt.Errorf("%w: the session must end after it starts", ErrInvalid)
	}
	cfg, err := s.repo.GetConfig(ctx, orgID)
	if err != nil {
		return Session{}, err
	}
	if startsAt.Before(time.Now().Add(time.Duration(cfg.MinNoticeHours) * time.Hour)) {
		return Session{}, fmt.Errorf("%w: sessions must be moved to a time at least %d hour(s) away", ErrInvalid, cfg.MinNoticeHours)
	}

	sess, err := s.repo.GetSession(ctx, orgID, sessionID, callerID)
	if err != nil {
		return Session{}, err
	}
	if sess.MentorID != callerID && (sess.StudentID == nil || *sess.StudentID != callerID) {
		return Session{}, ErrForbidden
	}
	if sess.Status != StatusScheduled {
		return Session{}, fmt.Errorf("%w: only a scheduled session can be moved", ErrInvalid)
	}

	moved, err := s.repo.Reschedule(ctx, orgID, sessionID, startsAt, endsAt)
	if err != nil {
		return Session{}, err
	}

	s.tellOther(ctx, moved, callerID, "moved")

	if moved.CalendarEventID != nil {
		patch := calendar.Event{
			EventType: calendar.EventTypeMentorSession, Title: moved.Title,
			Notes: moved.Agenda, MeetingURL: moved.MeetingURL,
			StartsAt: startsAt, EndsAt: &endsAt, Visibility: calendar.VisibilityShared,
			GroupID: moved.GroupID,
		}
		if _, err := s.calendar.UpdateEvent(ctx, orgID, *moved.CalendarEventID, callerID, calendar.ScopeSingle, nil, patch); err != nil {
			slog.Error("sessions: session moved but calendar event still shows the old time",
				"session_id", sessionID, "event_id", *moved.CalendarEventID, "err", err)
		}
	}
	return moved, nil
}

type CreditSummary struct {
	Balance int           `json:"balance"`
	Entries []LedgerEntry `json:"entries"`
}

func (s *Service) Credits(ctx context.Context, orgID, userID string) (CreditSummary, error) {
	balance, err := s.repo.CreditBalance(ctx, orgID, userID)
	if err != nil {
		return CreditSummary{}, err
	}
	entries, err := s.repo.ListLedger(ctx, orgID, userID, 50)
	if err != nil {
		return CreditSummary{}, err
	}
	return CreditSummary{Balance: balance, Entries: entries}, nil
}

func (s *Service) GrantCredits(ctx context.Context, orgID, userID string, delta int, note, actorID string) (int, error) {
	if delta == 0 {
		return 0, fmt.Errorf("%w: the number of credits must not be zero", ErrInvalid)
	}
	if delta > 1000 || delta < -1000 {
		return 0, fmt.Errorf("%w: grant at most 1000 credits at a time", ErrInvalid)
	}
	member, err := s.repo.IsOrgMember(ctx, orgID, userID)
	if err != nil {
		return 0, err
	}
	if !member {
		return 0, fmt.Errorf("%w: that user is not a member of this organization", ErrInvalid)
	}
	return s.repo.GrantCredits(ctx, orgID, userID, delta, note, actorID)
}

func (s *Service) RecordPayment(ctx context.Context, orgID, userID string, credits, amountCents int, note, actorID string) (int, error) {
	if credits == 0 || amountCents == 0 || (credits > 0) != (amountCents > 0) {
		return 0, fmt.Errorf("%w: enter the money received and the number of classes it pays for", ErrInvalid)
	}
	if max(credits, -credits) > 1000 || max(amountCents, -amountCents) > 100_000_000 {
		return 0, fmt.Errorf("%w: that payment is too large", ErrInvalid)
	}
	if len(note) > 500 {
		return 0, fmt.Errorf("%w: keep the note under 500 characters", ErrInvalid)
	}
	member, err := s.repo.IsOrgMember(ctx, orgID, userID)
	if err != nil {
		return 0, err
	}
	if !member {
		return 0, fmt.Errorf("%w: that user is not a member of this organization", ErrInvalid)
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	return s.repo.RecordPayment(ctx, orgID, userID, credits, amountCents, s.currency, notePtr, actorID)
}
