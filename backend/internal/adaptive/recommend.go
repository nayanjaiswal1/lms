package adaptive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/courses"
)

const (
	KindChallenge = "challenge"
	KindReview    = "review"
	KindLesson    = "lesson"
	KindCourse    = "course"

	maxItems      = 5
	maxReviews    = 2
	maxCandidates = 20
	refreshBatch  = 500
	activeDays    = 14

	easy   = "easy"
	medium = "medium"
	hard   = "hard"
)

type Item struct {
	Kind       string `json:"kind"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	Reason     string `json:"reason"`
	Difficulty string `json:"difficulty,omitempty"`
	CourseSlug string `json:"course_slug,omitempty"`
	ModuleID   string `json:"module_id,omitempty"`
	PathSlug   string `json:"path_slug,omitempty"`
	Done       bool   `json:"done"`
}

type moduleGate interface {
	CheckModuleAccess(ctx context.Context, orgID, userID, moduleID string) (courses.CourseModule, error)
}

type Service struct {
	pool *pgxpool.Pool
	gate moduleGate
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, gate moduleGate) *Service {
	return &Service{pool: pool, gate: gate, now: time.Now}
}

type rate struct{ solved, tried int }

func (r rate) atLeast(min float64) bool {
	return r.tried > 0 && float64(r.solved)/float64(r.tried) >= min
}

func targetDifficulty(rates map[string]rate) string {
	switch {
	case rates[medium].atLeast(0.7) && rates[hard].atLeast(0.5):
		return hard
	case rates[easy].atLeast(0.8) && (rates[medium].tried == 0 || rates[medium].atLeast(0.5)):
		return medium
	default:
		return easy
	}
}

func (s *Service) Today(ctx context.Context, orgID, userID string) ([]Item, error) {
	day := s.now().UTC().Format(time.DateOnly)
	items, savedDay, err := s.cached(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	if savedDay != day {
		fresh, err := s.Refresh(ctx, orgID, userID)
		if err != nil {
			slog.ErrorContext(ctx, "adaptive: refresh failed, serving the last list", "error", err)
			if savedDay == "" {
				return nil, err
			}
		} else {
			items = fresh
		}
	}
	if items, err = s.markDone(ctx, userID, items); err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(items, func(it Item) bool { return it.Done && it.Kind == KindLesson }) {
		return items, nil
	}
	fresh, err := s.Refresh(ctx, orgID, userID)
	if err != nil {
		slog.ErrorContext(ctx, "adaptive: refresh after a finished lesson failed", "error", err)
		return items, nil
	}
	return fresh, nil
}

func (s *Service) cached(ctx context.Context, orgID, userID string) ([]Item, string, error) {
	var items []Item
	var day time.Time
	err := s.pool.QueryRow(ctx, `SELECT items, day FROM daily_recommendations WHERE user_id = $1 AND org_id = $2 ORDER BY day DESC LIMIT 1`,
		userID, orgID).Scan(&items, &day)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("adaptive: load recommendations: %w", err)
	}
	return items, day.Format(time.DateOnly), nil
}

func (s *Service) markDone(ctx context.Context, userID string, items []Item) ([]Item, error) {
	if items == nil {
		items = []Item{}
	}
	for i := range items {
		var query string
		switch items[i].Kind {
		case KindChallenge:
			query = `SELECT EXISTS (SELECT 1 FROM coding_problem_submissions WHERE user_id = $1 AND problem_id = $2::uuid AND status = 'accepted')`
		case KindLesson:
			query = `SELECT EXISTS (SELECT 1 FROM module_progress WHERE user_id = $1 AND module_id = $2::uuid AND status = 'completed')`
		case KindCourse:
			query = `SELECT EXISTS (SELECT 1 FROM enrollments WHERE user_id = $1 AND course_id = $2::uuid)`
		case KindReview:
			query = `SELECT EXISTS (SELECT 1 FROM user_topics WHERE user_id = $1 AND topic_key = $2 AND status NOT IN ('gap', 'stuck'))`
		default:
			continue
		}
		if err := s.pool.QueryRow(ctx, query, userID, items[i].ID).Scan(&items[i].Done); err != nil {
			return nil, fmt.Errorf("adaptive: check item: %w", err)
		}
	}
	return items, nil
}

func (s *Service) Refresh(ctx context.Context, orgID, userID string) ([]Item, error) {
	items, err := s.build(ctx, orgID, userID)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("adaptive: encode recommendations: %w", err)
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO daily_recommendations (org_id, user_id, day, items) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, org_id, day) DO UPDATE SET items = EXCLUDED.items, created_at = now()`,
		orgID, userID, s.now().UTC().Format(time.DateOnly), body); err != nil {
		return nil, fmt.Errorf("adaptive: save recommendations: %w", err)
	}
	return items, nil
}

func (s *Service) RefreshActive(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT a.org_id::text, a.user_id::text FROM user_active_days a
		 JOIN org_members om ON om.org_id = a.org_id AND om.user_id = a.user_id AND om.status = 'active'
		 WHERE a.day > $1::date - $2::int
		   AND NOT EXISTS (SELECT 1 FROM daily_recommendations d WHERE d.user_id = a.user_id AND d.org_id = a.org_id AND d.day = $1::date)
		 LIMIT $3`, s.now().UTC().Format(time.DateOnly), activeDays, refreshBatch)
	if err != nil {
		return 0, fmt.Errorf("adaptive: active learners: %w", err)
	}
	type learner struct{ Org, User string }
	learners, err := pgx.CollectRows(rows, pgx.RowToStructByPos[learner])
	if err != nil {
		return 0, fmt.Errorf("adaptive: active learner rows: %w", err)
	}
	done := 0
	var failed error
	for _, l := range learners {
		if err := errors.Join(s.adaptPaths(ctx, l.Org, l.User), s.refreshQuietly(ctx, l.Org, l.User)); err != nil {
			slog.ErrorContext(ctx, "adaptive: learner refresh failed", "user_id", l.User, "error", err)
			failed = errors.Join(failed, err)
			continue
		}
		done++
	}
	return done, failed
}

func (s *Service) refreshQuietly(ctx context.Context, orgID, userID string) error {
	_, err := s.Refresh(ctx, orgID, userID)
	return err
}

func (s *Service) build(ctx context.Context, orgID, userID string) ([]Item, error) {
	items := []Item{}
	for _, step := range []func(context.Context, string, string) ([]Item, error){s.challenge, s.reviews, s.nextLesson} {
		found, err := step(ctx, orgID, userID)
		if err != nil {
			return nil, err
		}
		items = append(items, found...)
	}
	more, err := s.newCourses(ctx, orgID, userID, maxItems-len(items))
	if err != nil {
		return nil, err
	}
	return append(items, more...), nil
}

func (s *Service) open(ctx context.Context, orgID, userID, moduleID string) (bool, error) {
	_, err := s.gate.CheckModuleAccess(ctx, orgID, userID, moduleID)
	var locked courses.ModuleLockedError
	if errors.As(err, &locked) || errors.Is(err, courses.ErrForbidden) || errors.Is(err, courses.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (s *Service) challenge(ctx context.Context, orgID, userID string) ([]Item, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT lower(p.difficulty), count(DISTINCT p.id) FILTER (WHERE sub.status = 'accepted')::int, count(DISTINCT p.id)::int
		 FROM coding_problem_submissions sub JOIN coding_problems p ON p.id = sub.problem_id
		 WHERE sub.user_id = $1 GROUP BY 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("adaptive: success rates: %w", err)
	}
	rates := map[string]rate{}
	var level string
	var r rate
	if _, err := pgx.ForEachRow(rows, []any{&level, &r.solved, &r.tried}, func() error { rates[level] = r; return nil }); err != nil {
		return nil, fmt.Errorf("adaptive: success rate rows: %w", err)
	}
	target := targetDifficulty(rates)
	rows, err = s.pool.Query(ctx,
		`WITH tried AS (
		   SELECT p.module_id, p.id, bool_or(sub.status = 'accepted') AS solved
		   FROM coding_problem_submissions sub JOIN coding_problems p ON p.id = sub.problem_id
		   WHERE sub.user_id = $1 GROUP BY p.module_id, p.id),
		 weak AS (SELECT module_id, count(*) FILTER (WHERE NOT solved) AS misses FROM tried GROUP BY module_id)
		 SELECT p.id::text, p.title, lower(p.difficulty), c.slug, cm.id::text, cm.title, COALESCE(w.misses, 0)::int
		 FROM coding_problems p
		 JOIN course_modules cm ON cm.id = p.module_id AND cm.deleted_at IS NULL
		 JOIN courses c ON c.id = cm.course_id AND c.org_id = $2 AND c.status = 'published'
		 JOIN enrollments e ON e.course_id = c.id AND e.user_id = $1 AND e.archived_at IS NULL
		 LEFT JOIN weak w ON w.module_id = cm.id
		 WHERE p.retired_at IS NULL AND NOT EXISTS (SELECT 1 FROM tried t WHERE t.id = p.id AND t.solved)
		 ORDER BY COALESCE(w.misses, 0) DESC, lower(p.difficulty) = $3 DESC, md5(p.id::text || $1::text || $4::text), p.id
		 LIMIT $5`, userID, orgID, target, s.now().UTC().Format(time.DateOnly), maxCandidates)
	if err != nil {
		return nil, fmt.Errorf("adaptive: problems: %w", err)
	}
	type problem struct {
		ID, Title, Difficulty, Slug, ModuleID, Topic string
		Misses                                       int
	}
	problems, err := pgx.CollectRows(rows, pgx.RowToStructByPos[problem])
	if err != nil {
		return nil, fmt.Errorf("adaptive: problem rows: %w", err)
	}
	for _, p := range problems {
		ok, err := s.open(ctx, orgID, userID, p.ModuleID)
		if err != nil {
			return nil, fmt.Errorf("adaptive: problem access: %w", err)
		}
		if !ok {
			continue
		}
		reason := "Matches your current level"
		if p.Misses > 0 {
			reason = "You found " + p.Topic + " hard, so practise it again"
		}
		return []Item{{Kind: KindChallenge, ID: p.ID, Title: p.Title, Reason: reason, Difficulty: p.Difficulty, CourseSlug: p.Slug, ModuleID: p.ModuleID}}, nil
	}
	return nil, nil
}

func (s *Service) reviews(ctx context.Context, orgID, userID string) ([]Item, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT ON (ut.updated_at, ut.topic_key) ut.topic_key, pi.title, p.slug
		 FROM user_topics ut
		 JOIN path_items pi ON pi.topic_key = ut.topic_key
		 JOIN paths p ON p.id = pi.path_id AND p.deleted_at IS NULL AND (p.org_id IS NULL OR p.org_id = $2)
		 JOIN user_paths up ON up.path_id = p.id AND up.user_id = ut.user_id
		 WHERE ut.user_id = $1 AND ut.status IN ('gap', 'stuck')
		 ORDER BY ut.updated_at, ut.topic_key, up.added_at LIMIT $3`, userID, orgID, maxReviews)
	if err != nil {
		return nil, fmt.Errorf("adaptive: weak topics: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Item, error) {
		it := Item{Kind: KindReview, Reason: "You marked or missed this topic"}
		err := row.Scan(&it.ID, &it.Title, &it.PathSlug)
		return it, err
	})
}

func (s *Service) nextLesson(ctx context.Context, orgID, userID string) ([]Item, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT ON (last_at, c.id) cm.id::text, cm.title, c.slug, c.title
		 FROM enrollments e
		 JOIN courses c ON c.id = e.course_id AND c.org_id = $2 AND c.status = 'published'
		 JOIN course_sections cs ON cs.course_id = c.id
		 JOIN course_modules cm ON cm.section_id = cs.id AND cm.deleted_at IS NULL AND (cm.type <> 'lab' OR cm.lab_is_required)
		 LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = e.user_id
		 CROSS JOIN LATERAL (SELECT COALESCE(max(updated_at), e.enrolled_at) AS last_at FROM module_progress WHERE course_id = c.id AND user_id = e.user_id) l
		 WHERE e.user_id = $1 AND e.archived_at IS NULL AND e.completed_at IS NULL AND COALESCE(mp.status, '') <> 'completed'
		 ORDER BY last_at DESC, c.id, cs.position, cm.position LIMIT 5`, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("adaptive: next lesson: %w", err)
	}
	type lesson struct{ ID, Title, Slug, Course string }
	lessons, err := pgx.CollectRows(rows, pgx.RowToStructByPos[lesson])
	if err != nil {
		return nil, fmt.Errorf("adaptive: next lesson rows: %w", err)
	}
	for _, l := range lessons {
		ok, err := s.open(ctx, orgID, userID, l.ID)
		if err != nil {
			return nil, fmt.Errorf("adaptive: lesson access: %w", err)
		}
		if ok {
			return []Item{{Kind: KindLesson, ID: l.ID, Title: l.Title, Reason: "Next in " + l.Course, CourseSlug: l.Slug, ModuleID: l.ID}}, nil
		}
	}
	return nil, nil
}

func (s *Service) newCourses(ctx context.Context, orgID, userID string, limit int) ([]Item, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := s.pool.Query(ctx,
		`WITH weak AS (
		   SELECT lower(t) AS tag FROM attempt_answers aa
		   JOIN assessment_attempts at ON at.id = aa.attempt_id AND at.user_id = $1 AND at.org_id = $2
		   JOIN questions q ON q.id = aa.question_id CROSS JOIN LATERAL unnest(q.tags) t
		   WHERE aa.is_correct IS NOT NULL GROUP BY 1 HAVING avg(aa.is_correct::int) < 0.5)
		 SELECT c.id::text, c.title, c.slug, c.difficulty,
		        COALESCE((SELECT t FROM unnest(c.tags) t WHERE lower(t) IN (SELECT tag FROM weak) ORDER BY t LIMIT 1), '')
		 FROM courses c
		 WHERE c.org_id = $2 AND c.status = 'published'
		   AND NOT EXISTS (SELECT 1 FROM enrollments e WHERE e.course_id = c.id AND e.user_id = $1)
		 ORDER BY EXISTS (SELECT 1 FROM unnest(c.tags) t WHERE lower(t) IN (SELECT tag FROM weak)) DESC,
		          array_position(ARRAY['beginner', 'intermediate', 'advanced', 'expert'], c.difficulty),
		          (SELECT count(*) FROM enrollments e WHERE e.course_id = c.id) DESC, c.id
		 LIMIT $3`, userID, orgID, limit)
	if err != nil {
		return nil, fmt.Errorf("adaptive: courses: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Item, error) {
		it := Item{Kind: KindCourse, Reason: "A good course to start"}
		var tag string
		err := row.Scan(&it.ID, &it.Title, &it.CourseSlug, &it.Difficulty, &tag)
		if tag != "" {
			it.Reason = "Covers a topic where you lost points"
		}
		return it, err
	})
}
