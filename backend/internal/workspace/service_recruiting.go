package workspace

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/pagination"
)

const jobWorkspaceProjectInviteEmail = "workspace.project_invite_email"

var controlCharPattern = regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]`)

func stripControlChars(s string) string { return controlCharPattern.ReplaceAllString(s, "") }

func isAcceptingStatus(status string) bool {
	return status == ProjectRecruiting || status == ProjectActive
}

func (s *Service) GetPublicProject(ctx context.Context, shareToken string) (*PublicProject, error) {
	p, orgName, err := s.repo.GetProjectByShareToken(ctx, s.pool, shareToken)
	if err != nil {
		return nil, err
	}
	if !isAcceptingStatus(p.ProjectStatus) {
		return nil, ErrNotFound
	}

	seats, err := s.SeatsUsed(ctx, s.pool, p.ID)
	if err != nil {
		return nil, err
	}
	seatsLeft := p.TeamSizeMax - seats
	if seatsLeft < 0 {
		seatsLeft = 0
	}

	open, closedReason := true, ""
	switch {
	case !p.AcceptingInterests:
		open, closedReason = false, "not_accepting"
	case p.InterestDeadline != nil && p.InterestDeadline.Before(time.Now()):
		open, closedReason = false, "deadline_passed"
	case seatsLeft <= 0:
		open, closedReason = false, "seats_full"
	}

	return &PublicProject{
		Title: p.Title, Requirement: p.Requirement, Skills: p.Skills, InterestDeadline: p.InterestDeadline,
		TeamSizeMin: p.TeamSizeMin, TeamSizeMax: p.TeamSizeMax, SeatsLeft: seatsLeft,
		Open: open, ClosedReason: closedReason, OrgName: orgName,
	}, nil
}

type validatedInterest struct {
	Name         string
	Email        string
	Skills       []string
	PortfolioURL *string
	Message      *string
}

func validateInterest(req SubmitInterestRequest) (*validatedInterest, error) {
	fields := map[string]string{}
	name := strings.TrimSpace(stripControlChars(req.Name))
	if name == "" || len(name) > InterestNameMaxLen {
		fields["name"] = fmt.Sprintf("Name must be 1-%d characters.", InterestNameMaxLen)
	}
	var email string
	if trimmed := strings.TrimSpace(req.Email); trimmed == "" || len(trimmed) > InterestEmailMaxLen {
		fields["email"] = "A valid email address is required."
	} else if addr, err := mail.ParseAddress(trimmed); err != nil {
		fields["email"] = "A valid email address is required."
	} else {
		email = strings.ToLower(addr.Address)
	}
	skills, skillsErr := normalizeSkills(req.Skills)
	if skillsErr != "" {
		fields["skills"] = skillsErr
	}
	var portfolioURL *string
	if p := strings.TrimSpace(req.PortfolioURL); p != "" {
		if len(p) > PortfolioURLMaxLen || !(strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://")) {
			fields["portfolio_url"] = "Portfolio link must be a valid http(s) URL."
		} else {
			portfolioURL = &p
		}
	}
	var message *string
	if m := strings.TrimSpace(stripControlChars(req.Message)); m != "" {
		if len(m) > InterestMessageMax {
			fields["message"] = fmt.Sprintf("Message must be %d characters or fewer.", InterestMessageMax)
		} else {
			message = &m
		}
	}
	if len(fields) > 0 {
		return nil, &FieldError{Fields: fields}
	}

	return &validatedInterest{Name: name, Email: email, Skills: skills, PortfolioURL: portfolioURL, Message: message}, nil
}

func (s *Service) SubmitInterest(ctx context.Context, shareToken string, req SubmitInterestRequest) error {
	if req.Website != "" {
		return nil
	}

	v, err := validateInterest(req)
	if err != nil {
		return err
	}

	p, _, err := s.repo.GetProjectByShareToken(ctx, s.pool, shareToken)
	if err != nil {
		return err
	}
	if !isAcceptingStatus(p.ProjectStatus) {
		return ErrNotFound
	}

	deadlinePassed := p.InterestDeadline != nil && p.InterestDeadline.Before(time.Now())
	seats, err := s.SeatsUsed(ctx, s.pool, p.ID)
	if err != nil {
		return err
	}
	if !p.AcceptingInterests || deadlinePassed || seats >= p.TeamSizeMax {
		return nil
	}

	if _, err := s.repo.UpsertInterest(ctx, s.pool, p.ID, nil, v.Name, v.Email, v.Skills, v.PortfolioURL, v.Message, ReapplyCooldown); err != nil {
		return err
	}
	return nil
}

func (s *Service) ListInterests(ctx context.Context, pc *ProjectCtx, status, cursor string, limit int) (Page[Interest], error) {
	limit = clampLimit(limit)
	cursorAt, cursorID, err := pagination.DecodeCursor(cursor, "workspace")
	if err != nil {
		cursorAt, cursorID = time.Time{}, ""
	}
	items, err := s.repo.ListInterests(ctx, s.pool, pc.ProjectID, status, cursorAt, cursorID, limit+1)
	if err != nil {
		return Page[Interest]{}, err
	}
	page := Page[Interest]{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func (s *Service) ReviewInterest(ctx context.Context, pc *ProjectCtx, interestID, decision string) (*ReviewInterestResult, error) {
	switch decision {
	case "accept":
		return s.acceptInterest(ctx, pc, interestID)
	case "reject":
		i, err := s.repo.RejectInterest(ctx, s.pool, pc.ProjectID, interestID, pc.UserID)
		if err != nil {
			return nil, err
		}
		writeAudit(ctx, s.pool, pc.OrgID, &pc.UserID, "project.interest_rejected", "project_interest", interestID, nil)
		return &ReviewInterestResult{Interest: *i, Outcome: "rejected"}, nil
	default:
		return nil, fmt.Errorf("%w: decision must be \"accept\" or \"reject\"", ErrInvalidInput)
	}
}

func (s *Service) acceptInterest(ctx context.Context, pc *ProjectCtx, interestID string) (*ReviewInterestResult, error) {
	if allowed, retryAfter := s.limiter.Allow(ctx, "rl:pw:accept:"+pc.ProjectID, s.cfg.Workspace.AcceptPerProjectDay, 24*time.Hour); !allowed {
		return nil, &RateLimitError{RetryAfter: retryAfter}
	}

	var (
		result       *ReviewInterestResult
		projectTitle string
		inviteID     string
		notifyUser   string
	)
	err := s.repo.InTx(ctx, func(tx pgx.Tx) error {
		p, err := s.repo.LockProject(ctx, tx, pc.ProjectID)
		if err != nil {
			return err
		}
		projectTitle = p.Title

		interest, err := s.repo.GetInterest(ctx, tx, pc.ProjectID, interestID)
		if err != nil {
			return err
		}
		if interest.Status != InterestNew {
			return ErrAlreadyReviewed
		}

		seatMembers, err := s.repo.CountSeatMembers(ctx, tx, pc.ProjectID)
		if err != nil {
			return err
		}
		pendingInterests, err := s.repo.CountAcceptedPendingInterests(ctx, tx, pc.ProjectID)
		if err != nil {
			return err
		}
		if seatMembers+pendingInterests >= p.TeamSizeMax {
			return ErrSeatsFull
		}

		existingUserID, isMember, err := s.repo.FindActiveOrgMemberByEmail(ctx, tx, pc.OrgID, interest.Email)
		if err != nil {
			return err
		}

		var outcome string
		if isMember {
			if err := s.repo.UpsertMember(ctx, tx, pc.ProjectID, existingUserID, RoleMember, MemberInvited, &pc.UserID); err != nil {
				return fmt.Errorf("workspace: accept interest: add member: %w", err)
			}
			accepted, err := s.repo.AcceptInterest(ctx, tx, pc.ProjectID, interestID, pc.UserID, nil)
			if err != nil {
				return err
			}
			interest = accepted
			outcome = "member_invited"
			notifyUser = existingUserID
		} else {
			newInviteID, err := s.invites.CreateForProject(ctx, tx, pc.OrgID, pc.UserID, interest.Email)
			if err != nil {
				return fmt.Errorf("workspace: accept interest: create invite: %w", err)
			}
			accepted, err := s.repo.AcceptInterest(ctx, tx, pc.ProjectID, interestID, pc.UserID, &newInviteID)
			if err != nil {
				return err
			}
			interest = accepted
			outcome = "invited"
			inviteID = newInviteID
		}

		writeAudit(ctx, tx, pc.OrgID, &pc.UserID, "project.interest_accepted", "project_interest", interestID,
			map[string]string{"outcome": outcome})
		result = &ReviewInterestResult{Interest: *interest, Outcome: outcome}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if notifyUser != "" {
		s.notifyAddedToProject(ctx, pc.OrgID, notifyUser, pc.ProjectID, projectTitle)
	}
	if inviteID != "" {
		s.enqueueInviteEmail(ctx, pc.OrgID, inviteID, projectTitle)
	}
	return result, nil
}

func (s *Service) notifyAddedToProject(ctx context.Context, orgID, userID, projectID, projectTitle string) {
	if s.notif == nil {
		return
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "workspace: begin notify tx", "error", err)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	err = s.notif.Notify(ctx, tx, notifications.New{
		OrgID: orgID, UserID: userID, Type: "workspace.added_to_project",
		Title:      fmt.Sprintf("You've been added to %q", projectTitle),
		LinkURL:    strPtrWS("/workspaces/" + projectID),
		EntityType: strPtrWS("workspace_project"), EntityID: &projectID,
		Priority:  notifications.PriorityNormal,
		DedupeKey: fmt.Sprintf("workspace.added_to_project:%s:%s", projectID, userID),
	})
	if err != nil {
		slog.ErrorContext(ctx, "workspace: notify added to project", "error", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.ErrorContext(ctx, "workspace: commit notify tx", "error", err)
	}
}

func strPtrWS(s string) *string { return &s }

func (s *Service) enqueueInviteEmail(ctx context.Context, orgID, inviteID, projectTitle string) {
	if s.jobs == nil {
		return
	}
	idempotencyKey := "workspace.project_invite_email:" + inviteID
	if _, err := jobs.Enqueue(ctx, s.pool, s.jobs, jobs.EnqueueParams{
		Handler:        jobWorkspaceProjectInviteEmail,
		Priority:       jobs.PriorityHigh,
		Payload:        map[string]string{"org_id": orgID, "invite_id": inviteID, "project_title": projectTitle},
		OrgID:          &orgID,
		IdempotencyKey: &idempotencyKey,
	}); err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		slog.ErrorContext(ctx, "workspace: enqueue invite email", "invite_id", inviteID, "error", err)
	}
}

func (s *Service) SeatsUsed(ctx context.Context, db DBTX, projectID string) (int, error) {
	members, err := s.repo.CountSeatMembers(ctx, db, projectID)
	if err != nil {
		return 0, err
	}
	pending, err := s.repo.CountAcceptedPendingInterests(ctx, db, projectID)
	if err != nil {
		return 0, err
	}
	return members + pending, nil
}

func (s *Service) ExpireInvitedInterests(ctx context.Context) (int64, error) {
	return s.repo.ExpireInvitedInterests(ctx)
}

func (s *Service) PurgeInterests(ctx context.Context) (int64, error) {
	return s.repo.PurgeInterests(ctx, InterestRetention)
}

func (s *Service) ListDiscoverable(ctx context.Context, orgID, userID, cursor string, limit int) (Page[DiscoverProject], error) {
	limit = clampLimit(limit)
	cursorAt, cursorID, err := pagination.DecodeCursor(cursor, "workspace")
	if err != nil {
		cursorAt, cursorID = time.Time{}, ""
	}
	items, err := s.repo.ListDiscoverable(ctx, orgID, userID, cursorAt, cursorID, limit+1)
	if err != nil {
		return Page[DiscoverProject]{}, err
	}
	page := Page[DiscoverProject]{Items: items}
	if len(items) > limit {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func (s *Service) ApplyInterest(ctx context.Context, orgID, userID, projectID string, req SubmitInterestRequest) error {
	p, err := s.repo.GetProject(ctx, s.pool, orgID, projectID)
	if err != nil {
		return err
	}
	if !isAcceptingStatus(p.ProjectStatus) {
		return ErrNotFound
	}
	name, email, err := s.repo.GetUserNameEmail(ctx, s.pool, userID)
	if err != nil {
		return err
	}
	req.Name, req.Email = name, email
	v, err := validateInterest(req)
	if err != nil {
		return err
	}

	if allowed, retryAfter := s.limiter.Allow(ctx, "rl:pw:int:userday:"+userID, s.cfg.Workspace.InterestPerEmailDay, 24*time.Hour); !allowed {
		return &RateLimitError{RetryAfter: retryAfter}
	}

	if member, err := s.repo.IsActiveOrInvitedMember(ctx, s.pool, projectID, userID); err != nil {
		return err
	} else if member {
		return ErrAlreadyMember
	}
	seats, err := s.SeatsUsed(ctx, s.pool, projectID)
	if err != nil {
		return err
	}
	if !p.AcceptingInterests || (p.InterestDeadline != nil && p.InterestDeadline.Before(time.Now())) || seats >= p.TeamSizeMax {
		return fmt.Errorf("%w: this workspace is not accepting interests", ErrConflict)
	}
	if exists, err := s.repo.InterestExistsForEmail(ctx, s.pool, projectID, v.Email); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("%w: you have already applied to this workspace", ErrConflict)
	}
	ok, err := s.repo.UpsertInterest(ctx, s.pool, projectID, &userID, v.Name, v.Email, v.Skills, v.PortfolioURL, v.Message, ReapplyCooldown)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: you can reapply once the cooldown has passed", ErrConflict)
	}
	return nil
}

func (s *Service) WithdrawInterest(ctx context.Context, orgID, userID, projectID string) error {
	if _, err := s.repo.GetProject(ctx, s.pool, orgID, projectID); err != nil {
		return err
	}
	return s.repo.WithdrawInterest(ctx, s.pool, projectID, userID)
}

func (s *Service) ListMyInterests(ctx context.Context, orgID, userID string) ([]MyInterest, error) {
	return s.repo.ListMyInterests(ctx, orgID, userID)
}
