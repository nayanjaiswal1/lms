package courses

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"golang.org/x/sync/errgroup"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/embedcache"
	"github.com/mindforge/backend/internal/ppp"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/storage"
)

type Service struct {
	repo       *Repo
	store      storage.StorageClient
	ai         llm.LLMProvider
	cfg        *config.Config
	rewardsSvc *rewards.Service
	quota      AssetQuota
	embeddings *embedcache.Cache
	audit      *authz.AuditRepo
	pricing    *ppp.Service
	videos     VideoStore
}

func (s *Service) SetPricing(p *ppp.Service) { s.pricing = p }

type AssetQuota interface {
	Reserve(ctx context.Context, orgID, key string, size int64) error
	Discard(ctx context.Context, orgID, key string) error
}

func NewService(repo *Repo, store storage.StorageClient, aiProvider llm.LLMProvider, cfg *config.Config, rewardsSvc *rewards.Service, quota AssetQuota) *Service {
	svc := &Service{repo: repo, store: store, ai: aiProvider, cfg: cfg, rewardsSvc: rewardsSvc, quota: quota}
	if repo != nil {
		svc.audit = authz.NewAuditRepo(repo.Pool())
	}
	return svc
}

func (s *Service) DeleteAssetObject(ctx context.Context, key string) {
	if key == "" {
		return
	}
	remove := s.store.Delete
	if isVideoKey(key) && s.videos != nil {
		remove = s.videos.Delete
	}
	if err := remove(ctx, key); err != nil {
		slog.Warn("courses: delete released asset", "key", key, "err", err)
	}
}

func (s *Service) CompleteModule(ctx context.Context, userID, orgID, moduleID, courseID string) (ModuleProgress, *rewards.AwardResult, error) {
	now := time.Now()
	updated, wasAlreadyCompleted, err := s.repo.UpsertProgressCompleted(ctx, ModuleProgress{
		UserID:      userID,
		ModuleID:    moduleID,
		CourseID:    courseID,
		Status:      ProgressCompleted,
		CompletedAt: &now,
	})
	if err != nil {
		return ModuleProgress{}, nil, fmt.Errorf("courses.CompleteModule: %w", err)
	}

	if wasAlreadyCompleted || s.rewardsSvc == nil {
		return updated, nil, nil
	}

	refType := "module"
	result := s.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
		UserID:    userID,
		OrgID:     orgID,
		CourseID:  &courseID,
		Reason:    "module_completed",
		RefID:     &moduleID,
		RefType:   &refType,
		XP:        rewards.XPModuleCompleted,
		DedupeKey: "module_completed:" + moduleID,
	})
	if result.Repeat {
		return updated, &result, nil
	}

	streakResult := s.rewardsSvc.UpdateStreakAndCheckMilestones(ctx, userID, orgID)
	result.XPGained += streakResult.XPGained
	result.NewAchievements = append(result.NewAchievements, streakResult.NewAchievements...)
	if streakResult.NewLevel != nil {
		result.NewLevel = streakResult.NewLevel
	}

	cp, cpErr := s.repo.GetCourseProgress(ctx, userID, courseID)
	if cpErr != nil {
		slog.Error("courses: check completion for rewards", "course", courseID, "err", cpErr)
	} else if cp.Total > 0 && cp.Completed == cp.Total {
		refTypeCourse := "course"
		courseResult := s.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
			UserID:    userID,
			OrgID:     orgID,
			CourseID:  &courseID,
			Reason:    "course_completed",
			RefID:     &courseID,
			RefType:   &refTypeCourse,
			XP:        rewards.XPCourseCompleted,
			DedupeKey: "course_completed:" + courseID,
		})
		if !courseResult.Repeat && s.audit != nil {
			if err := s.audit.Write(ctx, orgID, userID, "course.completed", "course", courseID, nil); err != nil {
				slog.ErrorContext(ctx, "courses: record completion audit", "course", courseID, "error", err)
			}
		}
		result.XPGained += courseResult.XPGained
		result.NewAchievements = append(result.NewAchievements, courseResult.NewAchievements...)
		if courseResult.NewLevel != nil {
			result.NewLevel = courseResult.NewLevel
		}
	}

	return updated, &result, nil
}

func (s *Service) CompleteModuleForAssessment(ctx context.Context, orgID, userID, assessmentID string) (*rewards.AwardResult, error) {
	module, err := s.repo.GetModuleByAssessmentID(ctx, orgID, assessmentID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("courses.CompleteModuleForAssessment: %w", err)
	}
	_, result, err := s.CompleteModule(ctx, userID, orgID, module.ID, module.CourseID)
	return result, err
}

func (s *Service) GetCourseDetailForViewer(ctx context.Context, orgID, userID, slug string) (CourseDetailForViewer, error) {
	tree, err := s.repo.GetCourseTreeBySlug(ctx, orgID, userID, slug)
	if err != nil {
		return CourseDetailForViewer{}, fmt.Errorf("courses.GetCourseDetailForViewer: %w", err)
	}
	detail := CourseDetailForViewer{CourseTree: tree}

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { detail.Bundles, err = s.repo.GetBundlesForCourse(gctx, orgID, tree.ID); return })
	g.Go(func() error {
		enrolled, err := s.repo.IsEnrolled(gctx, userID, tree.ID)
		if err != nil {
			return fmt.Errorf("courses: check enrollment: %w", err)
		}
		detail.IsEnrolled = enrolled
		return nil
	})
	if err := g.Wait(); err != nil {
		return CourseDetailForViewer{}, fmt.Errorf("courses.GetCourseDetailForViewer: %w", err)
	}
	if err := s.restrictTreeForViewer(ctx, orgID, userID, &detail.CourseTree, detail.IsEnrolled); err != nil {
		return CourseDetailForViewer{}, fmt.Errorf("courses.GetCourseDetailForViewer: %w", err)
	}
	if s.pricing != nil && !detail.IsEnrolled && !tree.IsFree && tree.PriceCents > 0 {
		q, err := s.pricing.QuoteCourse(ctx, orgID, tree.ID, tree.PriceCents)
		if err != nil {
			slog.WarnContext(ctx, "courses: regional price quote", "course", tree.ID, "error", err)
		} else if q.Percent > 0 {
			detail.RegionalPrice = &q
		}
	}
	if !detail.IsEnrolled {
		return detail, nil
	}

	var (
		cp      CourseProgress
		modules []ModuleProgress
	)
	g, gctx = errgroup.WithContext(ctx)
	g.Go(func() (err error) { cp, err = s.repo.GetCourseProgress(gctx, userID, tree.ID); return })
	g.Go(func() (err error) { modules, err = s.repo.GetModuleProgressForCourse(gctx, userID, tree.ID); return })
	g.Go(func() error {
		rev, err := s.repo.GetMyReview(gctx, userID, tree.ID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("courses.GetCourseDetailForViewer: %w", err)
		}
		detail.MyRating = &rev.Rating
		detail.MyComment = rev.Comment
		return nil
	})
	if err := g.Wait(); err != nil {
		return CourseDetailForViewer{}, fmt.Errorf("courses.GetCourseDetailForViewer: %w", err)
	}
	detail.Progress = &CourseProgressSummary{Completed: cp.Completed, Total: cp.Total, Pct: cp.Pct, Modules: modules}
	return detail, nil
}

func (s *Service) GetCourseTree(ctx context.Context, orgID, userID, courseID string) (CourseTree, error) {
	tree, err := s.repo.GetCourseTree(ctx, orgID, userID, courseID)
	if err != nil {
		return CourseTree{}, fmt.Errorf("courses.GetCourseTree: %w", err)
	}
	enrolled, err := s.repo.IsEnrolled(ctx, userID, tree.ID)
	if err != nil {
		return CourseTree{}, fmt.Errorf("courses: check enrollment: %w", err)
	}
	if err := s.restrictTreeForViewer(ctx, orgID, userID, &tree, enrolled); err != nil {
		return CourseTree{}, fmt.Errorf("courses.GetCourseTree: %w", err)
	}
	return tree, nil
}

func (s *Service) restrictTreeForViewer(ctx context.Context, orgID, userID string, tree *CourseTree, enrolled bool) error {
	staff := tree.CreatorID == userID
	if !staff {
		var err error
		if staff, err = s.repo.IsOrgStaff(ctx, orgID, userID); err != nil {
			return fmt.Errorf("courses.restrictTreeForViewer: %w", err)
		}
	}
	if staff {
		return nil
	}
	redactTreeForLearner(tree)
	if enrolled {
		return s.lockTree(ctx, userID, tree)
	}
	if tree.Status != StatusPublished {
		return ErrNotFound
	}
	for si := range tree.Sections {
		for mi := range tree.Sections[si].Modules {
			m := &tree.Sections[si].Modules[mi]
			if m.IsFreePreview {
				continue
			}
			m.ContentBody, m.StorageKey, m.AssessmentID, m.LabID, m.KnowledgeCheck = nil, nil, nil, nil, nil
		}
	}
	return nil
}

func redactTreeForLearner(tree *CourseTree) {
	for si := range tree.Sections {
		for mi := range tree.Sections[si].Modules {
			redactModuleForLearner(&tree.Sections[si].Modules[mi])
		}
	}
}

func (s *Service) lockTree(ctx context.Context, userID string, tree *CourseTree) error {
	locks, err := s.repo.moduleLocks(ctx, userID, tree.ID)
	if err != nil {
		return fmt.Errorf("courses.lockTree: %w", err)
	}
	if !tree.EnforceSequential && len(locks) == 0 {
		return nil
	}
	progress, err := s.repo.GetModuleProgressForCourse(ctx, userID, tree.ID)
	if err != nil {
		return fmt.Errorf("courses.lockTree: %w", err)
	}
	done := make(map[string]bool, len(progress))
	for _, p := range progress {
		done[p.ModuleID] = p.Status == ProgressCompleted
	}
	locked := false
	for si := range tree.Sections {
		for mi := range tree.Sections[si].Modules {
			m := &tree.Sections[si].Modules[mi]
			lock, gated := locks[m.ID]
			if (gated && !m.IsFreePreview) || (locked && tree.EnforceSequential) {
				m.lock(lock)
			}
			if !done[m.ID] && (m.Type != ModuleTypeLab || m.LabIsRequired) {
				locked = true
			}
		}
	}
	return nil
}

func (s *Service) GetModuleContent(ctx context.Context, orgID, userID, moduleID string) (ModuleContent, error) {
	m, err := s.checkEnrolled(ctx, orgID, userID, moduleID)
	if err != nil {
		return ModuleContent{}, fmt.Errorf("courses.GetModuleContent: %w", err)
	}

	staff, err := s.repo.IsOrgStaff(ctx, orgID, userID)
	if err != nil {
		return ModuleContent{}, fmt.Errorf("courses.GetModuleContent: %w", err)
	}
	if !staff {
		redactModuleForLearner(&m)
	}
	mc := ModuleContent{Module: m}

	if m.StorageKey != nil && *m.StorageKey != "" && !isVideoKey(*m.StorageKey) {
		url, err := s.store.PresignedGetURL(ctx, *m.StorageKey, time.Hour)
		if err == nil {
			mc.ContentURL = &url
		}
	}

	return mc, nil
}

func (s *Service) checkEnrolled(ctx context.Context, orgID, userID, moduleID string) (CourseModule, error) {
	m, err := s.repo.GetModule(ctx, orgID, moduleID)
	if err != nil {
		return CourseModule{}, fmt.Errorf("courses.checkEnrolled: %w", err)
	}
	if m.IsFreePreview {
		if err := s.CheckGeo(ctx, orgID, userID, m.CourseID); err != nil {
			return CourseModule{}, err
		}
		return m, nil
	}
	enrolled, err := s.repo.IsEnrolled(ctx, userID, m.CourseID)
	if err != nil {
		return CourseModule{}, fmt.Errorf("courses.checkEnrolled: %w", err)
	}
	if !enrolled {
		return CourseModule{}, ErrForbidden
	}
	if err := s.checkUnlocked(ctx, orgID, userID, m); err != nil {
		return CourseModule{}, err
	}
	return m, nil
}

func (s *Service) checkUnlocked(ctx context.Context, orgID, userID string, m CourseModule) error {
	seq, err := s.repo.IsSequential(ctx, m.CourseID)
	if err != nil {
		return err
	}
	locks, err := s.repo.moduleLocks(ctx, userID, m.CourseID)
	if err != nil {
		return err
	}
	var locked *ModuleLockedError
	if lock, gated := locks[m.ID]; gated {
		locked = &ModuleLockedError{BlockingModuleID: lock.requires, Reason: lock.reason, UnlocksAt: lock.unlocksAt}
	} else if seq {
		blocker, err := s.repo.BlockingModuleID(ctx, userID, m)
		if err != nil {
			return err
		}
		if blocker != "" {
			locked = &ModuleLockedError{BlockingModuleID: blocker}
		}
	}
	if locked == nil {
		return nil
	}
	staff, err := s.repo.IsOrgStaff(ctx, orgID, userID)
	if err != nil {
		return fmt.Errorf("courses.checkUnlocked: %w", err)
	}
	if staff {
		return nil
	}
	return *locked
}

func (s *Service) CheckModuleAccess(ctx context.Context, orgID, userID, moduleID string) (CourseModule, error) {
	return s.checkEnrolled(ctx, orgID, userID, moduleID)
}

func (s *Service) GetMyLessonNote(ctx context.Context, orgID, userID, moduleID string) (LessonNote, error) {
	if _, err := s.checkEnrolled(ctx, orgID, userID, moduleID); err != nil {
		return LessonNote{}, fmt.Errorf("courses.GetMyLessonNote: %w", err)
	}
	return s.repo.GetMyLessonNote(ctx, userID, moduleID)
}

func (s *Service) GetMyReflection(ctx context.Context, orgID, userID, moduleID string) (LessonReflection, error) {
	if _, err := s.checkEnrolled(ctx, orgID, userID, moduleID); err != nil {
		return LessonReflection{}, fmt.Errorf("courses.GetMyReflection: %w", err)
	}
	return s.repo.GetMyReflection(ctx, userID, moduleID)
}

func (s *Service) SaveLessonNote(ctx context.Context, orgID, userID, moduleID, content, source string) (LessonNote, error) {
	if _, err := s.checkEnrolled(ctx, orgID, userID, moduleID); err != nil {
		return LessonNote{}, fmt.Errorf("courses.SaveLessonNote: %w", err)
	}
	return s.repo.UpsertLessonNote(ctx, LessonNote{
		OrgID: orgID, UserID: userID, ModuleID: moduleID, Content: content, Source: source,
	})
}

func (s *Service) LogUnderstanding(ctx context.Context, orgID, userID, moduleID, summary string) (LessonReflection, error) {
	if _, err := s.checkEnrolled(ctx, orgID, userID, moduleID); err != nil {
		return LessonReflection{}, fmt.Errorf("courses.LogUnderstanding: %w", err)
	}
	return s.repo.UpsertReflection(ctx, LessonReflection{
		OrgID: orgID, UserID: userID, ModuleID: moduleID, Response: summary, Source: "ai",
	})
}

func (s *Service) GetLearningContext(ctx context.Context, orgID, userID string) (LearningContext, error) {
	enrollments, err := s.repo.AllMyEnrollments(ctx, userID, orgID, false)
	if err != nil {
		return LearningContext{}, fmt.Errorf("courses.GetLearningContext: %w", err)
	}

	courses := make([]CourseProgressBrief, 0, len(enrollments))
	for _, e := range enrollments {
		courses = append(courses, CourseProgressBrief{
			CourseID: e.Course.ID, Title: e.Course.Title,
			Completed: e.Progress.Completed, Total: e.Progress.Total, Pct: e.Progress.Pct,
		})
	}

	const recentLimit = 10
	reflections, err := s.repo.GetRecentReflections(ctx, orgID, userID, recentLimit)
	if err != nil {
		return LearningContext{}, fmt.Errorf("courses.GetLearningContext: %w", err)
	}

	return LearningContext{Courses: courses, RecentReflections: reflections}, nil
}

const MaxPresignedUploadBytes = 2 * 1024 * 1024 * 1024

func (s *Service) PresignedUploadURL(ctx context.Context, orgID, courseID, moduleID, mimeType string, sizeBytes int64) (string, map[string]string, string, error) {
	if _, err := CheckUploadMime(mimeType, nil); err != nil {
		return "", nil, "", err
	}
	ext := mimeExtension(mimeType)
	key := "orgs/" + orgID + "/courses/" + courseID + "/modules/" + moduleID + "/" + authtoken.RandomHex(8) + ext
	if err := s.reserve(ctx, orgID, key, sizeBytes); err != nil {
		return "", nil, "", err
	}
	url, fields, err := s.store.PresignedPost(ctx, key, mimeType, sizeBytes)
	if err != nil {
		s.discard(ctx, orgID, key)
		return "", nil, "", fmt.Errorf("courses.PresignedUploadURL: %w", err)
	}
	return url, fields, key, nil
}

func (s *Service) UploadAsset(ctx context.Context, orgID, contentType string, size int64, r io.Reader) (string, string, error) {
	ext := mimeExtension(contentType)
	if ext == "" {
		return "", "", ErrUnsupportedMime
	}
	key := "orgs/" + orgID + "/uploads/" + authtoken.RandomHex(16) + ext
	if err := s.reserve(ctx, orgID, key, size); err != nil {
		return "", "", err
	}
	url, err := s.store.Upload(ctx, key, contentType, r, size)
	if err != nil {
		s.discard(ctx, orgID, key)
		return "", "", fmt.Errorf("upload asset: %w", err)
	}
	return url, key, nil
}

func (s *Service) reserve(ctx context.Context, orgID, key string, size int64) error {
	if s.quota == nil {
		return nil
	}
	return s.quota.Reserve(ctx, orgID, key, size)
}

func (s *Service) discard(ctx context.Context, orgID, key string) {
	if s.quota == nil {
		return
	}
	if err := s.quota.Discard(ctx, orgID, key); err != nil {
		slog.Error("courses: discard asset reservation", "key", key, "err", err)
	}
}

var mimeExtMap = map[string]string{
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
}

var ErrUnsupportedMime = errors.New("courses: unsupported file type")

func CheckUploadMime(claimed string, head []byte) (string, error) {
	mt := strings.ToLower(claimed)
	if _, ok := mimeExtMap[mt]; !ok {
		return "", ErrUnsupportedMime
	}
	if head != nil && http.DetectContentType(head) != mt {
		return "", ErrUnsupportedMime
	}
	return mt, nil
}

func mimeExtension(mimeType string) string {
	if ext, ok := mimeExtMap[strings.ToLower(mimeType)]; ok {
		return ext
	}
	return ""
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	base := slugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "course"
	}
	if len(base) > 60 {
		base = base[:60]
	}
	return base + "-" + authtoken.RandomHex(4)
}
