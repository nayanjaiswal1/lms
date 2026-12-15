package feedback

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalid = errors.New("feedback: invalid input")

var ErrForbidden = errors.New("feedback: forbidden")

type MentorshipVerifier interface {
	HasBeenMentoredBy(ctx context.Context, orgID, studentID, mentorID string) (bool, error)
}

type Service struct {
	repo       *Repo
	mentorship MentorshipVerifier
}

func NewService(repo *Repo, mentorship MentorshipVerifier) *Service {
	return &Service{repo: repo, mentorship: mentorship}
}

func (s *Service) Submit(ctx context.Context, orgID *string, userID string, req SubmitRequest) (Feedback, error) {
	if req.Kind == "" {
		req.Kind = KindRating
	}
	if !IsValidSubjectType(req.SubjectType) {
		return Feedback{}, fmt.Errorf("%w: subject_type must be one of course, assessment, lab, mentor, mentor_session, module", ErrInvalid)
	}
	if !IsValidKind(req.Kind) {
		return Feedback{}, fmt.Errorf("%w: kind must be one of rating, experience, helpful", ErrInvalid)
	}
	if req.SubjectID == "" {
		return Feedback{}, fmt.Errorf("%w: subject_id is required", ErrInvalid)
	}
	if err := validateAnswer(req); err != nil {
		return Feedback{}, err
	}
	if (req.SubjectType == SubjectTypeModule) != (req.Kind == KindHelpful) {
		return Feedback{}, fmt.Errorf("%w: lessons take kind helpful, and only lessons do", ErrInvalid)
	}
	if req.SubjectType == SubjectTypeModule {
		if orgID == nil {
			return Feedback{}, fmt.Errorf("%w: org_id is required for lesson feedback", ErrInvalid)
		}
		enrolled, err := s.repo.EnrolledInModuleCourse(ctx, *orgID, userID, req.SubjectID)
		if err != nil {
			return Feedback{}, err
		}
		if !enrolled {
			return Feedback{}, fmt.Errorf("%w: only learners enrolled in the course can rate its lessons", ErrForbidden)
		}
	}
	if req.SubjectType == SubjectTypeMentor && req.Kind == KindRating {
		if orgID == nil {
			return Feedback{}, fmt.Errorf("%w: org_id is required for mentor feedback", ErrInvalid)
		}
		mentored, err := s.mentorship.HasBeenMentoredBy(ctx, *orgID, userID, req.SubjectID)
		if err != nil {
			return Feedback{}, fmt.Errorf("feedback: verify mentorship: %w", err)
		}
		if !mentored {
			return Feedback{}, fmt.Errorf("%w: you can only rate a mentor who has mentored you", ErrForbidden)
		}
	}
	return s.repo.Upsert(ctx, orgID, userID, req)
}

func validateAnswer(req SubmitRequest) error {
	if req.Kind != KindHelpful && req.Helpful != nil {
		return fmt.Errorf("%w: helpful is only for kind helpful", ErrInvalid)
	}
	if req.Kind == KindHelpful {
		if req.Rating != nil || req.Experience != nil {
			return fmt.Errorf("%w: kind helpful takes only helpful and comment", ErrInvalid)
		}
		if !req.Skip && req.Helpful == nil {
			return fmt.Errorf("%w: helpful is required unless skip is true", ErrInvalid)
		}
		if req.Skip && req.Helpful != nil {
			return fmt.Errorf("%w: omit the answer when skipping", ErrInvalid)
		}
		return nil
	}
	if req.Kind == KindRating && req.Experience != nil {
		return fmt.Errorf("%w: experience is only for kind experience", ErrInvalid)
	}
	if req.Kind == KindExperience && req.Rating != nil {
		return fmt.Errorf("%w: rating is only for kind rating", ErrInvalid)
	}
	if req.Skip {
		if req.Rating != nil || req.Experience != nil {
			return fmt.Errorf("%w: omit the answer when skipping", ErrInvalid)
		}
		return nil
	}
	if req.Kind == KindExperience {
		if req.Experience == nil {
			return fmt.Errorf("%w: experience is required unless skip is true", ErrInvalid)
		}
		if _, ok := validExperiences[*req.Experience]; !ok {
			return fmt.Errorf("%w: experience must be one of smooth, issue, complaint", ErrInvalid)
		}
		return nil
	}
	if req.Rating == nil {
		return fmt.Errorf("%w: rating is required unless skip is true", ErrInvalid)
	}
	if *req.Rating < 1 || *req.Rating > 5 {
		return fmt.Errorf("%w: rating must be between 1 and 5", ErrInvalid)
	}
	return nil
}

func (s *Service) GetMine(ctx context.Context, kind Kind, subjectType SubjectType, subjectID, userID string) (Feedback, error) {
	if !IsValidSubjectType(subjectType) {
		return Feedback{}, fmt.Errorf("%w: subject_type must be one of course, assessment, lab, mentor, mentor_session, module", ErrInvalid)
	}
	if !IsValidKind(kind) {
		return Feedback{}, fmt.Errorf("%w: kind must be one of rating, experience, helpful", ErrInvalid)
	}
	return s.repo.GetMine(ctx, kind, subjectType, subjectID, userID)
}

const (
	defaultReviewLimit = 10
	maxReviewLimit     = 50
)

func (s *Service) ListPublic(ctx context.Context, orgID *string, subjectType SubjectType, subjectID string, limit int) ([]PublicReview, error) {
	if !IsValidSubjectType(subjectType) {
		return nil, fmt.Errorf("%w: subject_type must be one of course, assessment, lab, mentor, mentor_session, module", ErrInvalid)
	}
	if limit <= 0 {
		limit = defaultReviewLimit
	} else if limit > maxReviewLimit {
		limit = maxReviewLimit
	}
	return s.repo.ListPublic(ctx, orgID, subjectType, subjectID, limit)
}
