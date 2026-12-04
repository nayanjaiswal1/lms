package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/labs"
)

type Service struct {
	pool           *pgxpool.Pool
	repo           *Repo
	coursesRepo    *courses.Repo
	labsRepo       *labs.Repo
	labsSvc        *labs.Service
	assessmentRepo *assessment.Repo
	images         imagePolicy
}

type imagePolicy interface {
	CheckImageAllowed(ctx context.Context, orgID, image string) error
}

func NewService(pool *pgxpool.Pool, repo *Repo, coursesRepo *courses.Repo, labsRepo *labs.Repo, labsSvc *labs.Service, assessmentRepo *assessment.Repo) *Service {
	return &Service{
		pool: pool, repo: repo, coursesRepo: coursesRepo,
		labsRepo: labsRepo, labsSvc: labsSvc, assessmentRepo: assessmentRepo, images: labsSvc,
	}
}

func (s *Service) List(ctx context.Context, orgID string, f ListFilter) (ItemPage, error) {
	kinds := make([]string, 0, len(f.Kinds))
	for _, k := range f.Kinds {
		if validKinds[k] {
			kinds = append(kinds, k)
		}
	}
	f.Kinds = kinds
	return s.repo.List(ctx, orgID, f)
}

func (s *Service) Preview(ctx context.Context, orgID, kind, itemID string) (any, error) {
	switch kind {
	case KindLab, KindDebug:
		lab, err := s.labsRepo.GetLabForPlacement(ctx, itemID, orgID)
		if err != nil {
			return nil, mapNotFound(err)
		}
		var tasks []labs.TaskSnapshot
		if lab.IsPublished && lab.PublishedVersionID != nil {
			tasks, err = s.labsRepo.GetPublishedVersion(ctx, *lab.PublishedVersionID)
			if err != nil {
				return nil, fmt.Errorf("library.Service.Preview: get published version: %w", err)
			}
		}
		return labs.BuildStudentPreview(lab, tasks), nil
	case KindQuiz:
		a, err := s.assessmentRepo.GetAssessment(ctx, orgID, itemID)
		if err != nil {
			return nil, mapNotFound(err)
		}
		questions, err := s.assessmentRepo.ListAssessmentQuestions(ctx, a.ID, assessment.AssessmentQuestionFilter{})
		if err != nil {
			return nil, fmt.Errorf("library.Service.Preview: list questions: %w", err)
		}
		return map[string]any{"assessment": a, "questions": questions}, nil
	case KindNotes:
		m, err := s.coursesRepo.GetModule(ctx, orgID, itemID)
		if err != nil {
			return nil, mapNotFound(err)
		}
		if m.Type != courses.ModuleTypeNotes {
			return nil, ErrItemNotEligible
		}
		return map[string]any{
			"id": m.ID, "title": m.Title, "content_body": m.ContentBody,
			"estimated_minutes": m.EstimatedMinutes,
		}, nil
	default:
		return nil, ErrInvalidKind
	}
}

func (s *Service) Try(ctx context.Context, orgID, userID, kind, itemID string) (*labs.LabSession, error) {
	if !isLabKind(kind) {
		return nil, ErrInvalidKind
	}
	if _, err := s.labsRepo.GetLabForPlacement(ctx, itemID, orgID); err != nil {
		return nil, mapNotFound(err)
	}
	session, err := s.labsSvc.StartSession(ctx, itemID, userID, orgID, true, "", nil)
	if err != nil {
		return nil, fmt.Errorf("library.Try: %w", err)
	}
	return session, nil
}

func (s *Service) Attach(ctx context.Context, orgID, actorUserID string, req AttachReq) (courses.CourseModule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.Service.Attach: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	inserted, err := s.AttachTx(ctx, tx, orgID, actorUserID, req)
	if err != nil {
		return courses.CourseModule{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.Service.Attach: commit: %w", err)
	}
	return inserted, nil
}

func (s *Service) AttachTx(ctx context.Context, tx pgx.Tx, orgID, actorUserID string, req AttachReq) (courses.CourseModule, error) {
	if !validKinds[req.Kind] {
		return courses.CourseModule{}, ErrInvalidKind
	}

	section, err := s.coursesRepo.LockSectionForOrg(ctx, tx, orgID, req.SectionID)
	if err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.AttachTx: %w", err)
	}

	mod, err := s.resolveAttachModule(ctx, tx, orgID, section, req)
	if err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.AttachTx: %w", err)
	}

	position := req.Position
	if position == nil {
		var count int
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(MAX(position) + 1, 0) FROM course_modules WHERE section_id = $1 AND deleted_at IS NULL`,
			section.ID,
		).Scan(&count); err != nil {
			return courses.CourseModule{}, fmt.Errorf("library.Service.Attach: compute append position: %w", err)
		}
		position = &count
	}
	mod.Position = *position

	if err := s.coursesRepo.ShiftModulePositionsTx(ctx, tx, section.ID, *position); err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.AttachTx: %w", err)
	}

	inserted, err := s.coursesRepo.InsertModuleTx(ctx, tx, mod)
	if err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.AttachTx: %w", err)
	}

	afterState, _ := json.Marshal(map[string]any{
		"kind": req.Kind, "item_id": req.ItemID, "section_id": section.ID, "position": inserted.Position,
	})
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state)
		 VALUES ($1, $2, 'library.attach', 'course_module', $3, $4)`,
		orgID, actorUserID, inserted.ID, afterState,
	); err != nil {
		return courses.CourseModule{}, fmt.Errorf("library.Service.Attach: write audit log: %w", err)
	}

	return inserted, nil
}

func (s *Service) resolveAttachModule(ctx context.Context, tx pgx.Tx, orgID string, section courses.CourseSection, req AttachReq) (courses.CourseModule, error) {
	base := courses.CourseModule{CourseID: section.CourseID, SectionID: section.ID}

	switch req.Kind {
	case KindLab, KindDebug:
		lab, err := s.labsRepo.GetLabForPlacementTx(ctx, tx, req.ItemID, orgID)
		if err != nil {
			return courses.CourseModule{}, mapNotFound(err)
		}
		if !lab.IsPublished {
			return courses.CourseModule{}, ErrItemNotEligible
		}

		if err := s.images.CheckImageAllowed(ctx, orgID, lab.Environment); err != nil {
			return courses.CourseModule{}, err
		}
		base.Type = courses.ModuleTypeLab
		base.Title = titleOr(req.Title, lab.Title)
		base.LabID = &lab.ID
		base.LabIsRequired = req.IsRequired
		return base, nil

	case KindQuiz:
		a, err := s.assessmentRepo.GetAssessment(ctx, orgID, req.ItemID)
		if err != nil {
			return courses.CourseModule{}, mapNotFound(err)
		}
		if a.Status != assessment.StatusPublished {
			return courses.CourseModule{}, ErrItemNotEligible
		}
		base.Type = courses.ModuleTypeAssessment
		base.Title = titleOr(req.Title, a.Title)
		base.AssessmentID = &a.ID
		return base, nil

	case KindNotes:
		src, err := s.coursesRepo.GetModule(ctx, orgID, req.ItemID)
		if err != nil {
			return courses.CourseModule{}, mapNotFound(err)
		}
		if src.Type != courses.ModuleTypeNotes {
			return courses.CourseModule{}, ErrItemNotEligible
		}
		base.Type = courses.ModuleTypeNotes
		base.Title = titleOr(req.Title, src.Title)
		base.ContentBody = src.ContentBody
		base.EstimatedMinutes = src.EstimatedMinutes
		base.CopiedFromModuleID = &src.ID
		return base, nil

	default:
		return courses.CourseModule{}, ErrInvalidKind
	}
}

func titleOr(override *string, fallback string) string {
	if override != nil && strings.TrimSpace(*override) != "" {
		return *override
	}
	return fallback
}

func mapNotFound(err error) error {
	if errors.Is(err, courses.ErrNotFound) || errors.Is(err, labs.ErrNotFound) || errors.Is(err, assessment.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
