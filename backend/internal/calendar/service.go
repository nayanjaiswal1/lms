package calendar

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/validate"
)

var ErrInvalid = errors.New("calendar: invalid input")

var ErrForbidden = errors.New("calendar: forbidden")

const PermissionManageEvents = "calendar.events.manage"

const maxRangeWindow = 366 * 24 * time.Hour

type Service struct {
	repo     *Repo
	authzSvc *authz.Service

	sendInvite func(to, eventTitle, token string) error
}

func NewService(repo *Repo, authzSvc *authz.Service, cfg *config.Config) *Service {
	return &Service{
		repo: repo, authzSvc: authzSvc,
		sendInvite: func(to, eventTitle, token string) error {
			return auth.SendCalendarInvite(cfg, to, eventTitle, token)
		},
	}
}

func normalizeAndValidateEvent(e Event) (Event, error) {
	if !IsValidEventType(e.EventType) {
		return Event{}, fmt.Errorf("%w: event_type must be one of mentor_session, live_class, deadline, custom, task", ErrInvalid)
	}
	if len(e.Title) < 1 || len(e.Title) > 200 {
		return Event{}, fmt.Errorf("%w: title must be between 1 and 200 characters", ErrInvalid)
	}
	if e.Visibility == "" {
		e.Visibility = VisibilityPrivate
	}
	if !IsValidVisibility(e.Visibility) {
		return Event{}, fmt.Errorf("%w: visibility must be one of private, shared, public", ErrInvalid)
	}
	if e.StartsAt.IsZero() {
		return Event{}, fmt.Errorf("%w: starts_at is required", ErrInvalid)
	}
	if !validate.ValidOptionalRange(e.StartsAt, e.EndsAt) {
		return Event{}, fmt.Errorf("%w: ends_at must be after starts_at", ErrInvalid)
	}
	if e.RecurrenceRule != nil && *e.RecurrenceRule != "" {
		if _, err := ParseRRule(*e.RecurrenceRule); err != nil {
			return Event{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	if e.Kind == "" {
		e.Kind = KindOther
	}
	if !IsValidKind(e.Kind) {
		return Event{}, fmt.Errorf("%w: kind must be one of interview, deadline, study, other", ErrInvalid)
	}
	if e.Status == "" {
		e.Status = EventStatusScheduled
	}
	if !IsValidEventStatus(e.Status) {
		return Event{}, fmt.Errorf("%w: status must be one of scheduled, done, passed, rejected, offer, cancelled", ErrInvalid)
	}
	for field, v := range map[string]*string{"company": e.Company, "round": e.Round} {
		if v != nil && utf8.RuneCountInString(*v) > MaxLabelLen {
			return Event{}, fmt.Errorf("%w: %s must be at most %d characters", ErrInvalid, field, MaxLabelLen)
		}
	}
	if e.Priority != nil && *e.Priority != "" && !IsValidPriority(*e.Priority) {
		return Event{}, fmt.Errorf("%w: priority must be one of low, medium, high, urgent", ErrInvalid)
	}
	return e, nil
}

func checkStatusChange(base, patch Event) error {
	if (patch.Status == EventStatusCancelled) != (base.Status == EventStatusCancelled) {
		return fmt.Errorf("%w: cancel or restore an event with delete or restore, not by setting status", ErrInvalid)
	}
	recurring := patch.RecurrenceParentID == nil && patch.RecurrenceRule != nil && *patch.RecurrenceRule != ""
	if recurring && patch.Status != EventStatusScheduled && patch.Status != base.Status {
		return fmt.Errorf("%w: a recurring series stays scheduled; set the outcome on one occurrence (scope=single with occurrence_starts_at)", ErrInvalid)
	}
	return nil
}

func (s *Service) CreateEvent(ctx context.Context, e Event, attendeeUserIDs []string) (Event, error) {
	e, err := normalizeAndValidateEvent(e)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.CreateEvent: %w", err)
	}
	if err := checkStatusChange(Event{Status: EventStatusScheduled}, e); err != nil {
		return Event{}, fmt.Errorf("calendar.CreateEvent: %w", err)
	}

	var created Event
	err = s.repo.tx(ctx, func(tx pgx.Tx) error {
		var txErr error
		created, txErr = s.repo.CreateTx(ctx, tx, e)
		if txErr != nil {
			return txErr
		}
		if txErr = s.repo.AddAttendeeTx(ctx, tx, created.ID, created.CreatedBy, AttendeeRoleOwner); txErr != nil {
			return txErr
		}
		for _, uid := range attendeeUserIDs {
			if uid == "" || uid == created.CreatedBy {
				continue
			}
			if txErr = s.repo.AddAttendeeTx(ctx, tx, created.ID, uid, AttendeeRoleViewer); txErr != nil {
				return txErr
			}
		}
		return nil
	})
	if err != nil {
		return Event{}, fmt.Errorf("calendar.CreateEvent: %w", err)
	}
	return created, nil
}

func (s *Service) GetEvent(ctx context.Context, orgID, eventID, callerID string) (Event, []Attendee, []EventInvite, error) {
	event, err := s.repo.GetByID(ctx, orgID, eventID)
	if errors.Is(err, ErrNotFound) {
		event, err = s.repo.GetForExternalAttendee(ctx, eventID, callerID)
		if err != nil {
			return Event{}, nil, nil, fmt.Errorf("calendar.GetEvent: %w", err)
		}
	} else if err != nil {
		return Event{}, nil, nil, fmt.Errorf("calendar.GetEvent: %w", err)
	} else {
		canView, err := s.canView(ctx, orgID, eventID, callerID)
		if err != nil {
			return Event{}, nil, nil, fmt.Errorf("calendar.GetEvent: %w", err)
		}
		if !canView {
			return Event{}, nil, nil, ErrForbidden
		}
	}
	attendees, err := s.repo.GetAttendees(ctx, eventID)
	if err != nil {
		return Event{}, nil, nil, fmt.Errorf("calendar.GetEvent: %w", err)
	}
	pendingInvites, err := s.repo.ListPendingInvitesByEvent(ctx, eventID)
	if err != nil {
		return Event{}, nil, nil, fmt.Errorf("calendar.GetEvent: %w", err)
	}
	return event, attendees, pendingInvites, nil
}

func (s *Service) ListRange(ctx context.Context, orgID, callerID string, from, to time.Time) ([]Event, error) {
	if !to.After(from) {
		return nil, fmt.Errorf("%w: to must be after from", ErrInvalid)
	}
	if to.Sub(from) > maxRangeWindow {
		return nil, fmt.Errorf("%w: date range cannot exceed %d days", ErrInvalid, int(maxRangeWindow.Hours()/24))
	}
	return s.repo.ListRange(ctx, orgID, callerID, from, to)
}

func (s *Service) canView(ctx context.Context, orgID, eventID, callerID string) (bool, error) {
	ok, err := s.repo.CanAccessEvent(ctx, orgID, eventID, callerID)
	if err != nil {
		return false, fmt.Errorf("calendar.canView: %w", err)
	}
	if ok {
		return true, nil
	}
	return s.authzSvc.HasPermission(ctx, callerID, orgID, PermissionManageEvents)
}

func (s *Service) canMutate(ctx context.Context, orgID, eventID, callerID string) (bool, error) {
	role, ok, err := s.repo.GetAttendeeRole(ctx, eventID, callerID)
	if err != nil {
		return false, fmt.Errorf("calendar.canMutate: %w", err)
	}
	if ok && (role == AttendeeRoleOwner || role == AttendeeRoleEditor) {
		return true, nil
	}
	return s.authzSvc.HasPermission(ctx, callerID, orgID, PermissionManageEvents)
}

func (s *Service) UpdateEvent(ctx context.Context, orgID, eventID, callerID, scope string, occurrenceStartsAt *time.Time, patch Event) (Event, error) {
	patch, err := normalizeAndValidateEvent(patch)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateEvent: %w", err)
	}
	base, err := s.repo.GetByID(ctx, orgID, eventID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateEvent: %w", err)
	}
	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateEvent: %w", err)
	}
	if !allowed {
		return Event{}, ErrForbidden
	}

	isMaster := base.RecurrenceParentID == nil && base.RecurrenceRule != nil && *base.RecurrenceRule != ""
	if isMaster && scope == ScopeSingle {
		if occurrenceStartsAt == nil {
			return Event{}, fmt.Errorf("%w: occurrence_starts_at is required when scope=single on a recurring event", ErrInvalid)
		}

		if patch.Status == EventStatusCancelled {
			return Event{}, fmt.Errorf("%w: cancel an occurrence with delete (scope=single), not by setting status", ErrInvalid)
		}
		return s.detachOccurrence(ctx, orgID, base, *occurrenceStartsAt, patch)
	}

	patch.RecurrenceParentID = base.RecurrenceParentID
	if err := checkStatusChange(base, patch); err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateEvent: %w", err)
	}
	patch.ID = base.ID
	updated, err := s.repo.Update(ctx, orgID, patch)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateEvent: %w", err)
	}
	return updated, nil
}

func (s *Service) detachOccurrence(ctx context.Context, orgID string, base Event, occurrenceStartsAt time.Time, patch Event) (Event, error) {
	var detached Event
	err := s.repo.tx(ctx, func(tx pgx.Tx) error {
		detachedRow := Event{
			OrgID:              orgID,
			CreatedBy:          base.CreatedBy,
			EventType:          patch.EventType,
			Title:              patch.Title,
			Notes:              patch.Notes,
			MeetingURL:         patch.MeetingURL,
			StartsAt:           patch.StartsAt,
			EndsAt:             patch.EndsAt,
			AllDay:             patch.AllDay,
			Visibility:         patch.Visibility,
			GroupID:            patch.GroupID,
			CourseID:           patch.CourseID,
			EntityType:         patch.EntityType,
			EntityID:           patch.EntityID,
			RecurrenceParentID: &base.ID,
			Priority:           patch.Priority,
			Kind:               patch.Kind,
			Status:             patch.Status,
			Company:            patch.Company,
			Round:              patch.Round,
		}
		var txErr error
		detached, txErr = s.repo.CreateDetachedTx(ctx, tx, detachedRow)
		if txErr != nil {
			return txErr
		}

		attendees, txErr := s.repo.ListAttendeeUserIDsTx(ctx, tx, base.ID)
		if txErr != nil {
			return txErr
		}
		for _, a := range attendees {
			if txErr = s.repo.AddAttendeeTx(ctx, tx, detached.ID, a.UserID, a.Role); txErr != nil {
				return txErr
			}
		}

		return s.repo.AddExcludedOccurrenceTx(ctx, tx, orgID, base.ID, occurrenceStartsAt)
	})
	if err != nil {
		return Event{}, fmt.Errorf("calendar.detachOccurrence: %w", err)
	}
	return detached, nil
}

func (s *Service) UpdateNotes(ctx context.Context, orgID, eventID, callerID string, notes *string) (Event, error) {
	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.UpdateNotes: %w", err)
	}
	if !allowed {
		return Event{}, ErrForbidden
	}
	return s.repo.UpdateNotes(ctx, orgID, eventID, notes)
}

func (s *Service) SetCompleted(ctx context.Context, orgID, eventID, callerID string, completed bool) (Event, error) {
	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.SetCompleted: %w", err)
	}
	if !allowed {
		return Event{}, ErrForbidden
	}
	return s.repo.SetCompleted(ctx, orgID, eventID, completed)
}

func (s *Service) DeleteEvent(ctx context.Context, orgID, eventID, callerID, scope string, occurrenceStartsAt *time.Time) error {
	base, err := s.repo.GetByID(ctx, orgID, eventID)
	if err != nil {
		return fmt.Errorf("calendar.DeleteEvent: %w", err)
	}
	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return fmt.Errorf("calendar.DeleteEvent: %w", err)
	}
	if !allowed {
		return ErrForbidden
	}

	isMaster := base.RecurrenceParentID == nil && base.RecurrenceRule != nil && *base.RecurrenceRule != ""
	if isMaster && scope == ScopeSingle {
		if occurrenceStartsAt == nil {
			return fmt.Errorf("%w: occurrence_starts_at is required when scope=single on a recurring event", ErrInvalid)
		}
		return s.repo.tx(ctx, func(tx pgx.Tx) error {
			return s.repo.AddExcludedOccurrenceTx(ctx, tx, orgID, base.ID, *occurrenceStartsAt)
		})
	}

	_, err = s.repo.Cancel(ctx, orgID, eventID)
	return err
}

func (s *Service) RestoreEvent(ctx context.Context, orgID, eventID, callerID string) (Event, error) {
	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.RestoreEvent: %w", err)
	}
	if !allowed {
		return Event{}, ErrForbidden
	}
	return s.repo.Restore(ctx, orgID, eventID)
}

func (s *Service) RSVP(ctx context.Context, eventID, callerID, status string) (Attendee, error) {
	if !IsValidRSVPStatus(status) {
		return Attendee{}, fmt.Errorf("%w: rsvp_status must be one of pending, accepted, declined", ErrInvalid)
	}
	attendee, err := s.repo.UpdateRSVP(ctx, eventID, callerID, status)
	if err != nil {
		return Attendee{}, fmt.Errorf("calendar.RSVP: %w", err)
	}
	return attendee, nil
}

var ErrFeedTokenExists = errors.New("calendar: feed token already issued")

func (s *Service) GetOrCreateFeedURL(ctx context.Context, backendURL, orgID, callerID string, rotate bool) (string, error) {
	_, exists, err := s.repo.GetFeedTokenHash(ctx, callerID, orgID)
	if err != nil {
		return "", fmt.Errorf("calendar.GetOrCreateFeedURL: %w", err)
	}
	if exists && !rotate {
		return "", ErrFeedTokenExists
	}

	rawToken, hash, err := newFeedToken(callerID, orgID)
	if err != nil {
		return "", fmt.Errorf("calendar: generate feed token: %w", err)
	}
	if err := s.repo.UpsertFeedTokenHash(ctx, callerID, orgID, hash); err != nil {
		return "", fmt.Errorf("calendar.GetOrCreateFeedURL: %w", err)
	}
	return backendURL + "/api/calendar/events.ics?token=" + rawToken, nil
}

func (s *Service) VerifyFeedToken(ctx context.Context, rawToken string) (userID, orgID string, err error) {
	hash := hashToken(rawToken)
	return s.repo.ResolveFeedTokenHash(ctx, hash)
}
