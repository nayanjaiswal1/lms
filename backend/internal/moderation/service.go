package moderation

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalid = errors.New("moderation: invalid input")

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateReport(ctx context.Context, callerOrgID, reporterID, contentType, contentID, reason, description string) (Report, error) {
	if !IsValidContentType(contentType) {
		return Report{}, fmt.Errorf("%w: content_type must be one of wiki_page, course_module", ErrInvalid)
	}
	if !IsValidReason(reason) {
		return Report{}, fmt.Errorf("%w: reason must be one of illegal, copyright, spam, harassment, other", ErrInvalid)
	}

	orgID, err := s.repo.ContentOrgID(ctx, contentType, contentID)
	if err != nil {
		return Report{}, fmt.Errorf("moderation.CreateReport: %w", err)
	}

	if orgID != callerOrgID {
		return Report{}, ErrNotFound
	}

	var desc *string
	if description != "" {
		desc = &description
	}
	return s.repo.CreateReport(ctx, Report{
		OrgID:       orgID,
		ReporterID:  reporterID,
		ContentType: contentType,
		ContentID:   contentID,
		Reason:      reason,
		Description: desc,
	})
}

func (s *Service) ListReports(ctx context.Context, orgID string, status, contentType *string) ([]Report, error) {
	return s.repo.ListReports(ctx, orgID, status, contentType)
}

func (s *Service) ReportCounts(ctx context.Context, orgID string) (counts map[string]int, open int, err error) {
	counts, err = s.repo.StatusCounts(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	return counts, counts[StatusPending] + counts[StatusReviewing], nil
}

func (s *Service) Resolve(ctx context.Context, orgID, reportID, status, resolvedBy, note string) (Report, error) {
	if !IsValidStatus(status) {
		return Report{}, fmt.Errorf("%w: status must be one of pending, reviewing, removed, dismissed", ErrInvalid)
	}
	rp, err := s.repo.GetReport(ctx, orgID, reportID)
	if err != nil {
		return Report{}, fmt.Errorf("moderation.Resolve: %w", err)
	}

	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	updated, err := s.repo.Resolve(ctx, orgID, reportID, status, resolvedBy, notePtr)
	if err != nil {
		return Report{}, fmt.Errorf("moderation.Resolve: %w", err)
	}

	if status == StatusRemoved {
		if err := s.repo.TakeDownContent(ctx, rp.ContentType, rp.ContentID); err != nil {
			return Report{}, fmt.Errorf("moderation.Resolve: %w", err)
		}
	}
	return updated, nil
}
