package courses

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/contentrelease/servable"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/pagination"
	"golang.org/x/sync/errgroup"
)

var ErrNotFound = errors.New("courses: not found")
var ErrForbidden = errors.New("courses: forbidden")
var ErrConflict = errors.New("courses: conflict")

// ModuleLockedError means an enforce_sequential course blocks the module until
// BlockingModuleID is complete.
type ModuleLockedError struct{ BlockingModuleID string }

func (e ModuleLockedError) Error() string {
	return "courses: module locked until " + e.BlockingModuleID + " is complete"
}

// ValidationError is returned by Service methods that are reachable directly
// from an MCP tool call — with no HTTP handler in front of them to pre-check
// input — when a caller-supplied field would otherwise fail a DB CHECK
// constraint. Handler-level pre-checks (e.g. CreateCourse's inline title/
// difficulty validation) exist for immediate UI feedback; this is the
// boundary-of-last-resort so a bad field from an AI client surfaces as a
// clean 422 with a field name instead of a raw wrapped Postgres error
// mapped to a generic 500 by writeDomainError's default case.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string { return e.Message }

// courseRatingJoin aggregates course_reviews per course; joined wherever a
// query needs avg_rating/review_count alongside the courses row (aliased c).
const courseRatingJoin = `
			 LEFT JOIN (
			   SELECT subject_id AS course_id, AVG(rating) AS avg_rating, COUNT(*) AS review_count
			   FROM feedback WHERE subject_type='course' AND kind='rating' GROUP BY subject_id
			 ) cr ON cr.course_id = c.id`

type Repo struct {
	pool *pgxpool.Pool
}

// Pool exposes the underlying connection pool for callers that need to build
// middleware over the same database (e.g. Idempotency). Kept read-only by convention: use the Repo's own methods for
// queries that belong to this domain.
func (r *Repo) Pool() *pgxpool.Pool { return r.pool }

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("courses: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("courses.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("courses: commit tx: %w", err)
	}
	return nil
}

// CreateCourse inserts a new course and its default "Introduction" section
// atomically inside a single transaction.
func (r *Repo) CreateCourse(ctx context.Context, c Course) (Course, error) {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO courses (org_id, creator_id, title, slug, description, cover_url, difficulty, tags, status, price_cents, is_free, estimated_hours, starts_at, ends_at, disable_code_run, disable_reflection, disable_knowledge_check, enforce_sequential, duration_days)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,NULLIF($19::int, 0))
			 RETURNING id, created_at, updated_at`,
			c.OrgID, c.CreatorID, c.Title, c.Slug, c.Description, c.CoverURL, c.Difficulty,
			c.Tags, c.Status, c.PriceCents, c.IsFree, c.EstimatedHours, c.StartsAt, c.EndsAt,
			c.DisableCodeRun, c.DisableReflection, c.DisableKnowledgeCheck, c.EnforceSequential, c.DurationDays,
		).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return fmt.Errorf("courses: create: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'Introduction', 0)`,
			c.ID,
		); err != nil {
			return fmt.Errorf("courses: create default section: %w", err)
		}
		return nil
	})
	if err != nil {
		return Course{}, fmt.Errorf("courses.CreateCourse: %w", err)
	}
	return c, nil
}

// GetCourse returns a single course by ID with org scope.
func (r *Repo) GetCourse(ctx context.Context, orgID, id string) (Course, error) {
	var c Course
	err := r.pool.QueryRow(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url, c.difficulty, c.tags,
		        c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public, c.estimated_hours, c.duration_days,
		        u.name, cr.avg_rating, COALESCE(cr.review_count, 0), c.starts_at, c.ends_at,
		        c.certificate_threshold_percent, c.disable_code_run, c.disable_reflection, c.disable_knowledge_check, c.enforce_sequential, c.created_at, c.updated_at
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 WHERE c.id = $1 AND c.org_id = $2`, id, orgID,
	).Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description, &c.CoverURL,
		&c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents, &c.IsFree, &c.IsPublic,
		&c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount, &c.StartsAt, &c.EndsAt,
		&c.CertificateThresholdPercent, &c.DisableCodeRun, &c.DisableReflection, &c.DisableKnowledgeCheck, &c.EnforceSequential, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Course{}, ErrNotFound
		}
		return Course{}, fmt.Errorf("courses: get: %w", err)
	}
	return c, nil
}

type CourseFilter struct {
	Status     string
	Difficulty string
	Search     string
	Limit      int
	Offset     int
	// CreatorID, when set (role=instructor on the handler), scopes the
	// listing to courses authored by this user — every status, including
	// drafts, is visible to its own author. When nil, this is the general
	// browse listing any authenticated user can call, so status is forced to
	// published below instead of trusting a caller-supplied Status — drafts
	// must never leak to non-authors here.
	CreatorID *string
}

// ListCourses returns courses matching the filter for an org.
func (r *Repo) ListCourses(ctx context.Context, orgID string, filter CourseFilter) ([]Course, int, error) {
	args := []any{orgID}
	where := "WHERE c.org_id = $1"
	n := 2

	if filter.CreatorID != nil {
		// Instructor's own catalog — every status, including drafts, is
		// visible to the author; an explicit status filter narrows further.
		where += fmt.Sprintf(" AND c.creator_id = $%d", n)
		args = append(args, *filter.CreatorID)
		n++
		if filter.Status != "" {
			where += fmt.Sprintf(" AND c.status = $%d", n)
			args = append(args, filter.Status)
			n++
		}
	} else {
		// General browse (students and anyone without role=instructor):
		// pin to published regardless of any status query param sent, so
		// drafts/in-review courses can never leak here.
		where += fmt.Sprintf(" AND c.status = $%d", n)
		args = append(args, StatusPublished)
		n++
	}
	if filter.Difficulty != "" {
		where += fmt.Sprintf(" AND c.difficulty = $%d", n)
		args = append(args, filter.Difficulty)
		n++
	}
	if filter.Search != "" {
		where += fmt.Sprintf(" AND (c.title ILIKE $%d OR c.description ILIKE $%d)", n, n)
		args = append(args, "%"+filter.Search+"%")
		n++
	}

	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM courses c `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("courses: count: %w", err)
	}

	args = append(args, limit, offset)
	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url,
		        c.difficulty, c.tags, c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public,
		        c.estimated_hours, c.duration_days, u.name, cr.avg_rating, COALESCE(cr.review_count, 0),
		        c.starts_at, c.ends_at, c.certificate_threshold_percent, c.created_at, c.updated_at,
		        (SELECT count(*) FROM enrollments e WHERE e.course_id = c.id)
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 `+where+fmt.Sprintf(` ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d`, n, n+1),
		args...)
	if err != nil {
		return nil, 0, fmt.Errorf("courses: list: %w", err)
	}
	defer rows.Close()

	out := []Course{}
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description,
			&c.CoverURL, &c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents,
			&c.IsFree, &c.IsPublic, &c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount,
			&c.StartsAt, &c.EndsAt, &c.CertificateThresholdPercent, &c.CreatedAt, &c.UpdatedAt, &c.EnrollmentCount); err != nil {
			return nil, 0, fmt.Errorf("courses: scan: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("courses: list rows: %w", err)
	}
	ptrs := make([]*Course, len(out))
	for i := range out {
		ptrs[i] = &out[i]
	}
	if err := r.attachInstructors(ctx, orgID, ptrs); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// attachInstructors fills Course.Instructor for every course in one batch
// query (no N+1). Bio, headline and profile slug are only exposed when the
// instructor opted into a public profile; the avatar and published-course
// count are already visible on the catalog itself.
func (r *Repo) attachInstructors(ctx context.Context, orgID string, courses []*Course) error {
	if len(courses) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(courses))
	ids := make([]string, 0, len(courses))
	for _, c := range courses {
		if _, dup := seen[c.CreatorID]; !dup {
			seen[c.CreatorID] = struct{}{}
			ids = append(ids, c.CreatorID)
		}
	}
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.avatar_url,
		        CASE WHEN p.public_enabled THEN p."current_role" END,
		        CASE WHEN p.public_enabled THEN p.bio END,
		        CASE WHEN p.public_enabled THEN p.profile_slug END,
		        (SELECT COUNT(*) FROM courses pc
		          WHERE pc.creator_id = u.id AND pc.org_id = $2 AND pc.status = 'published')
		 FROM users u
		 LEFT JOIN user_profiles p ON p.user_id = u.id
		 WHERE u.id = ANY($1::uuid[])`, ids, orgID)
	if err != nil {
		return fmt.Errorf("courses: instructor previews: %w", err)
	}
	defer rows.Close()
	byID := make(map[string]*InstructorPreview, len(ids))
	for rows.Next() {
		var id string
		p := &InstructorPreview{}
		if err := rows.Scan(&id, &p.AvatarURL, &p.Headline, &p.Bio, &p.ProfileSlug, &p.CourseCount); err != nil {
			return fmt.Errorf("courses: scan instructor preview: %w", err)
		}
		byID[id] = p
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("courses: instructor preview rows: %w", err)
	}
	for _, c := range courses {
		c.Instructor = byID[c.CreatorID]
	}
	return nil
}

// ListPublicCourses returns published courses whose instructors opted into
// the public marketplace. No org scope — this backs the anonymous
// landing-page catalog, so it must only ever expose opted-in rows.
func (r *Repo) ListPublicCourses(ctx context.Context, limit, offset int) ([]Course, int, error) {
	if limit <= 0 || limit > 50 {
		limit = 12
	}
	if offset < 0 {
		offset = 0
	}
	const where = `WHERE c.status = 'published' AND c.is_public`

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM courses c `+where).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("courses: public count: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url,
		        c.difficulty, c.tags, c.status, c.forked_from_id, c.price_cents, c.is_free,
		        c.is_public, c.estimated_hours, c.duration_days, u.name, cr.avg_rating, COALESCE(cr.review_count, 0),
		        c.starts_at, c.ends_at, c.certificate_threshold_percent, c.created_at, c.updated_at,
		        (SELECT count(*) FROM enrollments e WHERE e.course_id = c.id)
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 `+where+` ORDER BY COALESCE(cr.review_count, 0) DESC, c.created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("courses: public list: %w", err)
	}
	defer rows.Close()

	out := []Course{}
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description,
			&c.CoverURL, &c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents,
			&c.IsFree, &c.IsPublic, &c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount,
			&c.StartsAt, &c.EndsAt, &c.CertificateThresholdPercent, &c.CreatedAt, &c.UpdatedAt, &c.EnrollmentCount); err != nil {
			return nil, 0, fmt.Errorf("courses: public scan: %w", err)
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

// UpdateCourse updates mutable course metadata.
func (r *Repo) UpdateCourse(ctx context.Context, orgID string, c Course) (Course, error) {
	err := r.pool.QueryRow(ctx,
		`UPDATE courses SET title=$3, description=$4, cover_url=$5, difficulty=$6, tags=$7,
		        estimated_hours=$8, price_cents=$9, is_free=$10, is_public=$11, starts_at=$12, ends_at=$13,
		        disable_code_run=$14, disable_reflection=$15, disable_knowledge_check=$16, enforce_sequential=$17,
		        duration_days = CASE WHEN $18::int IS NULL THEN duration_days ELSE NULLIF($18, 0) END, updated_at=now()
		 WHERE id=$1 AND org_id=$2
		 RETURNING updated_at`,
		c.ID, orgID, c.Title, c.Description, c.CoverURL, c.Difficulty, c.Tags,
		c.EstimatedHours, c.PriceCents, c.IsFree, c.IsPublic, c.StartsAt, c.EndsAt, c.DisableCodeRun, c.DisableReflection, c.DisableKnowledgeCheck, c.EnforceSequential, c.DurationDays,
	).Scan(&c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Course{}, ErrNotFound
		}
		return Course{}, fmt.Errorf("courses: update: %w", err)
	}
	return c, nil
}

// PublishCourse transitions a course from draft/review to published.
func (r *Repo) PublishCourse(ctx context.Context, orgID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE courses SET status='published', updated_at=now()
		 WHERE id=$1 AND org_id=$2 AND status IN ('draft','review')`, id, orgID)
	if err != nil {
		return fmt.Errorf("courses: publish: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ArchiveCourse soft-archives a course.
func (r *Repo) ArchiveCourse(ctx context.Context, orgID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE courses SET status='archived', updated_at=now() WHERE id=$1 AND org_id=$2`, id, orgID)
	if err != nil {
		return fmt.Errorf("courses: archive: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetCourseBySlug returns a single course by slug with org scope — mirrors
// GetCourse, letting a caller that only has a URL slug (the course detail
// page) resolve it directly in SQL instead of fetching the whole catalog to
// find the one matching row.
func (r *Repo) GetCourseBySlug(ctx context.Context, orgID, slug string) (Course, error) {
	var c Course
	err := r.pool.QueryRow(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url, c.difficulty, c.tags,
		        c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public, c.estimated_hours, c.duration_days,
		        u.name, cr.avg_rating, COALESCE(cr.review_count, 0), c.starts_at, c.ends_at,
		        c.certificate_threshold_percent, c.disable_code_run, c.disable_reflection, c.disable_knowledge_check, c.enforce_sequential, c.created_at, c.updated_at
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 WHERE c.slug = $1 AND c.org_id = $2`, slug, orgID,
	).Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description, &c.CoverURL,
		&c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents, &c.IsFree, &c.IsPublic,
		&c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount, &c.StartsAt, &c.EndsAt,
		&c.CertificateThresholdPercent, &c.DisableCodeRun, &c.DisableReflection, &c.DisableKnowledgeCheck, &c.EnforceSequential, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Course{}, ErrNotFound
		}
		return Course{}, fmt.Errorf("courses: get by slug: %w", err)
	}
	return c, nil
}

// GetPublicCourseBySlug looks up a course for anonymous (no-auth) access —
// visible only if published and is_public. Slug is only unique per-org in
// the schema, so an org-less lookup could theoretically match more than one
// course; ORDER BY + LIMIT 1 picks the oldest deterministically rather than
// erroring, since a real slug collision across orgs isn't expected in this
// single-tenant-per-deployment product.
func (r *Repo) GetPublicCourseBySlug(ctx context.Context, slug string) (Course, error) {
	var c Course
	err := r.pool.QueryRow(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url, c.difficulty, c.tags,
		        c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public, c.estimated_hours, c.duration_days,
		        u.name, cr.avg_rating, COALESCE(cr.review_count, 0), c.starts_at, c.ends_at,
		        c.certificate_threshold_percent, c.disable_code_run, c.disable_reflection, c.disable_knowledge_check, c.enforce_sequential, c.created_at, c.updated_at
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 WHERE c.slug = $1 AND c.status = 'published' AND c.is_public
		 ORDER BY c.created_at LIMIT 1`, slug,
	).Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description, &c.CoverURL,
		&c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents, &c.IsFree, &c.IsPublic,
		&c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount, &c.StartsAt, &c.EndsAt,
		&c.CertificateThresholdPercent, &c.DisableCodeRun, &c.DisableReflection, &c.DisableKnowledgeCheck, &c.EnforceSequential, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Course{}, ErrNotFound
		}
		return Course{}, fmt.Errorf("courses: get public by slug: %w", err)
	}
	return c, nil
}

// GetPublicCourseTreeBySlug is the anonymous counterpart to
// GetCourseTreeBySlug — no org/user scoping, gated entirely by
// GetPublicCourseBySlug's is_public/published filter.
func (r *Repo) GetPublicCourseTreeBySlug(ctx context.Context, slug string) (CourseTree, error) {
	c, err := r.GetPublicCourseBySlug(ctx, slug)
	if err != nil {
		return CourseTree{}, fmt.Errorf("courses.GetPublicCourseTreeBySlug: %w", err)
	}
	return r.buildCourseTree(ctx, c)
}

// GetCourseTree loads a course with all its sections and modules in a single query.
func (r *Repo) GetCourseTree(ctx context.Context, orgID, userID, courseID string) (CourseTree, error) {
	c, err := r.GetCourse(ctx, orgID, courseID)
	if err != nil {
		return CourseTree{}, fmt.Errorf("courses.GetCourseTree: %w", err)
	}
	return r.buildCourseTree(ctx, c)
}

// GetCourseTreeBySlug is GetCourseTree's slug-keyed counterpart, used by the
// course detail page's slug-resolution endpoint.
func (r *Repo) GetCourseTreeBySlug(ctx context.Context, orgID, userID, slug string) (CourseTree, error) {
	c, err := r.GetCourseBySlug(ctx, orgID, slug)
	if err != nil {
		return CourseTree{}, fmt.Errorf("courses.GetCourseTreeBySlug: %w", err)
	}
	return r.buildCourseTree(ctx, c)
}

// buildCourseTree loads c's sections and modules — the shared body of
// GetCourseTree and GetCourseTreeBySlug, which differ only in how c itself
// was resolved (by id vs. by slug).
func (r *Repo) buildCourseTree(ctx context.Context, c Course) (CourseTree, error) {
	var (
		sections        []CourseSection
		modsBySectionID map[string][]CourseModule
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { sections, err = r.listCourseSections(gctx, c.ID); return })
	g.Go(func() (err error) { modsBySectionID, err = r.listCourseModulesBySection(gctx, c.ID); return })
	var problems map[string][]ModuleProblem
	g.Go(func() (err error) { problems, err = r.listCourseProblems(gctx, c.ID); return })
	if err := g.Wait(); err != nil {
		return CourseTree{}, fmt.Errorf("courses.buildCourseTree: %w", err)
	}
	for _, mods := range modsBySectionID {
		for i := range mods {
			mods[i].Problems = problems[mods[i].ID]
		}
	}

	tree := CourseTree{Course: c}
	for _, s := range sections {
		swm := SectionWithModules{CourseSection: s, Modules: modsBySectionID[s.ID]}
		if swm.Modules == nil {
			swm.Modules = []CourseModule{}
		}
		tree.Sections = append(tree.Sections, swm)
	}
	if tree.Sections == nil {
		tree.Sections = []SectionWithModules{}
	}
	return tree, nil
}

func (r *Repo) listCourseSections(ctx context.Context, courseID string) ([]CourseSection, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, course_id, title, position, group_title, created_at FROM course_sections
		 WHERE course_id = $1 ORDER BY position`, courseID)
	if err != nil {
		return nil, fmt.Errorf("courses: get sections: %w", err)
	}
	defer rows.Close()

	var sections []CourseSection
	for rows.Next() {
		var s CourseSection
		if err := rows.Scan(&s.ID, &s.CourseID, &s.Title, &s.Position, &s.GroupTitle, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("courses: scan section: %w", err)
		}
		sections = append(sections, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: section rows: %w", err)
	}
	return sections, nil
}

func (r *Repo) listCourseModulesBySection(ctx context.Context, courseID string) (map[string][]CourseModule, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, course_id, section_id, title, type, position, is_free_preview,
		        storage_key, duration_seconds, content_body, assessment_id, estimated_minutes,
		        lab_id, lab_is_required, copied_from_module_id,
		        starts_at, ends_at, created_at, updated_at
		 FROM course_modules WHERE course_id = $1 AND deleted_at IS NULL ORDER BY section_id, position`, courseID)
	if err != nil {
		return nil, fmt.Errorf("courses: get modules: %w", err)
	}
	defer rows.Close()

	modsBySectionID := map[string][]CourseModule{}
	for rows.Next() {
		var m CourseModule
		if err := rows.Scan(&m.ID, &m.CourseID, &m.SectionID, &m.Title, &m.Type, &m.Position,
			&m.IsFreePreview, &m.StorageKey, &m.DurationSeconds, &m.ContentBody,
			&m.AssessmentID, &m.EstimatedMinutes, &m.LabID, &m.LabIsRequired, &m.CopiedFromModuleID,
			&m.StartsAt, &m.EndsAt, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("courses: scan module: %w", err)
		}
		modsBySectionID[m.SectionID] = append(modsBySectionID[m.SectionID], m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: module rows: %w", err)
	}
	return modsBySectionID, nil
}

// listCourseProblems returns the live practice problems of a course by module.
func (r *Repo) listCourseProblems(ctx context.Context, courseID string) (map[string][]ModuleProblem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT p.module_id, p.id, p.title, p.difficulty
		 FROM coding_problems p JOIN course_modules m ON m.id = p.module_id
		 WHERE m.course_id = $1 AND m.deleted_at IS NULL AND p.retired_at IS NULL
		 ORDER BY p.module_id, p.position, p.id`, courseID)
	if err != nil {
		return nil, fmt.Errorf("courses: get problems: %w", err)
	}
	defer rows.Close()
	out := map[string][]ModuleProblem{}
	for rows.Next() {
		var moduleID string
		var p ModuleProblem
		if err := rows.Scan(&moduleID, &p.ID, &p.Title, &p.Difficulty); err != nil {
			return nil, fmt.Errorf("courses: scan problem: %w", err)
		}
		out[moduleID] = append(out[moduleID], p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: problem rows: %w", err)
	}
	return out, nil
}

// CreateSection inserts a course section.
func (r *Repo) CreateSection(ctx context.Context, s CourseSection) (CourseSection, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO course_sections (course_id, title, position)
		 VALUES ($1,$2, COALESCE((SELECT MAX(position)+1 FROM course_sections WHERE course_id=$1),0))
		 RETURNING id, position, created_at`,
		s.CourseID, s.Title,
	).Scan(&s.ID, &s.Position, &s.CreatedAt)
	if err != nil {
		return CourseSection{}, fmt.Errorf("courses: create section: %w", err)
	}
	return s, nil
}

// GetSectionForOrg returns a section only when its parent course belongs to orgID.
func (r *Repo) GetSectionForOrg(ctx context.Context, orgID, sectionID string) (CourseSection, error) {
	var s CourseSection
	err := r.pool.QueryRow(ctx,
		`SELECT cs.id, cs.course_id, cs.title, cs.position, cs.group_title, cs.created_at
		 FROM course_sections cs
		 JOIN courses c ON c.id = cs.course_id
		 WHERE cs.id = $1 AND c.org_id = $2`, sectionID, orgID,
	).Scan(&s.ID, &s.CourseID, &s.Title, &s.Position, &s.GroupTitle, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseSection{}, ErrNotFound
		}
		return CourseSection{}, fmt.Errorf("courses: get section for org: %w", err)
	}
	return s, nil
}

// UpdateSection updates section title.
func (r *Repo) UpdateSection(ctx context.Context, orgID string, s CourseSection) (CourseSection, error) {
	err := r.pool.QueryRow(ctx,
		`UPDATE course_sections cs SET title=$2
		 FROM courses c WHERE cs.id=$1 AND cs.course_id=c.id AND c.org_id=$3
		 RETURNING cs.id, cs.course_id, cs.title, cs.position, cs.group_title, cs.created_at`,
		s.ID, s.Title, orgID,
	).Scan(&s.ID, &s.CourseID, &s.Title, &s.Position, &s.GroupTitle, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseSection{}, ErrNotFound
		}
		return CourseSection{}, fmt.Errorf("courses: update section: %w", err)
	}
	return s, nil
}

// DeleteSection cascades to modules (FK ON DELETE CASCADE).
func (r *Repo) DeleteSection(ctx context.Context, orgID, sectionID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM course_sections cs USING courses c
		 WHERE cs.id=$1 AND cs.course_id=c.id AND c.org_id=$2`, sectionID, orgID)
	if err != nil {
		return fmt.Errorf("courses: delete section: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ReorderSections sets positions for all sections in a course in a single query.
func (r *Repo) ReorderSections(ctx context.Context, orgID, courseID string, sectionIDs []string) error {
	if len(sectionIDs) == 0 {
		return nil
	}
	positions := make([]int, len(sectionIDs))
	for i := range positions {
		positions[i] = i
	}
	return r.tx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE course_sections cs
			 SET position = u.pos
			 FROM unnest($1::uuid[], $2::int[]) AS u(id, pos)
			 JOIN courses c ON c.id = cs.course_id
			 WHERE cs.id = u.id AND c.id = $3 AND c.org_id = $4`,
			sectionIDs, positions, courseID, orgID)
		if err != nil {
			return fmt.Errorf("courses: reorder sections: %w", err)
		}
		return nil
	})
}

// CreateModule inserts a course module in a section.
// CreateModule inserts a module, leaving position unset so the
// course_modules_lock_section_trigger (migration 013) assigns MAX+1 under
// a per-section advisory lock — it serializes every insert path (this one,
// proposal approval, course forking, the roadmap job), not just this one.
func (r *Repo) CreateModule(ctx context.Context, m CourseModule) (CourseModule, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, is_free_preview,
		  storage_key, duration_seconds, content_body, assessment_id, estimated_minutes, starts_at, ends_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		 RETURNING id, position, created_at, updated_at`,
		m.CourseID, m.SectionID, m.Title, m.Type, m.IsFreePreview,
		m.StorageKey, m.DurationSeconds, m.ContentBody, m.AssessmentID, m.EstimatedMinutes,
		m.StartsAt, m.EndsAt,
	).Scan(&m.ID, &m.Position, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return CourseModule{}, fmt.Errorf("courses: create module: %w", err)
	}
	return m, nil
}

// InsertModuleTx inserts a module inside an existing transaction, reusing
// CreateModule's column list plus lab_id/lab_is_required/copied_from_module_id
// — the one shared insert path library.Service.Attach and the builder's
// publish-then-attach step both funnel through (docs/debug-labs.md L3), so a
// lab/quiz/notes placement and a plain video/pdf/notes module always land in
// course_modules the same way. m.Position is required (not auto-assigned):
// the caller has already locked the section and shifted any positions >= it.
func (r *Repo) InsertModuleTx(ctx context.Context, tx pgx.Tx, m CourseModule) (CourseModule, error) {
	err := tx.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, position, is_free_preview,
		  storage_key, duration_seconds, content_body, assessment_id, estimated_minutes, starts_at, ends_at,
		  lab_id, lab_is_required, copied_from_module_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
		 RETURNING id, position, created_at, updated_at`,
		m.CourseID, m.SectionID, m.Title, m.Type, m.Position, m.IsFreePreview,
		m.StorageKey, m.DurationSeconds, m.ContentBody, m.AssessmentID, m.EstimatedMinutes,
		m.StartsAt, m.EndsAt, m.LabID, m.LabIsRequired, m.CopiedFromModuleID,
	).Scan(&m.ID, &m.Position, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return CourseModule{}, fmt.Errorf("courses: insert module tx: %w", err)
	}
	return m, nil
}

// LockSectionForOrg row-locks a section (and its parent course) for the
// duration of tx, scoped to orgID — the first step of library.Service.Attach
// (docs/debug-labs.md L3 step 1), so two concurrent attaches into the same
// section can't both read the same "current module count" and pick
// colliding insert positions.
func (r *Repo) LockSectionForOrg(ctx context.Context, tx pgx.Tx, orgID, sectionID string) (CourseSection, error) {
	var s CourseSection
	err := tx.QueryRow(ctx,
		`SELECT cs.id, cs.course_id, cs.title, cs.position, cs.group_title, cs.created_at
		 FROM course_sections cs
		 JOIN courses c ON c.id = cs.course_id
		 WHERE cs.id = $1 AND c.org_id = $2
		 FOR UPDATE OF cs`, sectionID, orgID,
	).Scan(&s.ID, &s.CourseID, &s.Title, &s.Position, &s.GroupTitle, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseSection{}, ErrNotFound
		}
		return CourseSection{}, fmt.Errorf("courses: lock section for org: %w", err)
	}
	return s, nil
}

// ShiftModulePositionsTx bumps every non-deleted module in sectionID whose
// position is >= fromPosition up by one, opening a gap for an insert at
// fromPosition. Safe as a single bulk UPDATE only because
// course_modules_section_id_position_key is DEFERRABLE INITIALLY DEFERRED
// (migration 013) — the transient duplicate positions this creates mid-batch
// are only checked at COMMIT, by which time the caller's own insert (at the
// now-vacated fromPosition) has made every position unique again.
func (r *Repo) ShiftModulePositionsTx(ctx context.Context, tx pgx.Tx, sectionID string, fromPosition int) error {
	if _, err := tx.Exec(ctx,
		`UPDATE course_modules SET position = position + 1, updated_at = now()
		 WHERE section_id = $1 AND position >= $2 AND deleted_at IS NULL`,
		sectionID, fromPosition,
	); err != nil {
		return fmt.Errorf("courses: shift module positions: %w", err)
	}
	return nil
}

// GetModule returns a single module; respects org scope via course FK.
func (r *Repo) GetModule(ctx context.Context, orgID, moduleID string) (CourseModule, error) {
	var m CourseModule
	var knowledgeCheckRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT cm.id, cm.course_id, cm.section_id, cm.title, cm.type, cm.position,
		        cm.is_free_preview, cm.storage_key, cm.duration_seconds, cm.content_body,
		        cm.assessment_id, cm.estimated_minutes, cm.knowledge_check,
		        cm.lab_id, cm.lab_is_required, cm.copied_from_module_id,
		        cm.starts_at, cm.ends_at, cm.created_at, cm.updated_at
		 FROM course_modules cm
		 JOIN courses c ON c.id = cm.course_id
		 WHERE cm.id=$1 AND c.org_id=$2 AND cm.deleted_at IS NULL`, moduleID, orgID,
	).Scan(&m.ID, &m.CourseID, &m.SectionID, &m.Title, &m.Type, &m.Position,
		&m.IsFreePreview, &m.StorageKey, &m.DurationSeconds, &m.ContentBody,
		&m.AssessmentID, &m.EstimatedMinutes, &knowledgeCheckRaw,
		&m.LabID, &m.LabIsRequired, &m.CopiedFromModuleID,
		&m.StartsAt, &m.EndsAt, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseModule{}, ErrNotFound
		}
		return CourseModule{}, fmt.Errorf("courses: get module: %w", err)
	}
	if err := json.Unmarshal(knowledgeCheckRaw, &m.KnowledgeCheck); err != nil {
		return CourseModule{}, fmt.Errorf("courses: get module: decode knowledge_check: %w", err)
	}
	return m, nil
}

// GetModuleByAssessmentID returns the course module that embeds the given
// assessment, if any. Standalone assessments not attached to a course module
// return ErrNotFound — callers treat that as "nothing to auto-complete".
func (r *Repo) GetModuleByAssessmentID(ctx context.Context, orgID, assessmentID string) (CourseModule, error) {
	var m CourseModule
	err := r.pool.QueryRow(ctx,
		`SELECT cm.id, cm.course_id, cm.section_id, cm.title, cm.type, cm.position,
		        cm.is_free_preview, cm.storage_key, cm.duration_seconds, cm.content_body,
		        cm.assessment_id, cm.estimated_minutes, cm.starts_at, cm.ends_at, cm.created_at, cm.updated_at
		 FROM course_modules cm
		 JOIN courses c ON c.id = cm.course_id
		 WHERE cm.assessment_id=$1 AND c.org_id=$2 AND cm.deleted_at IS NULL`, assessmentID, orgID,
	).Scan(&m.ID, &m.CourseID, &m.SectionID, &m.Title, &m.Type, &m.Position,
		&m.IsFreePreview, &m.StorageKey, &m.DurationSeconds, &m.ContentBody,
		&m.AssessmentID, &m.EstimatedMinutes, &m.StartsAt, &m.EndsAt, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseModule{}, ErrNotFound
		}
		return CourseModule{}, fmt.Errorf("courses: get module by assessment: %w", err)
	}
	return m, nil
}

// UpdateModule updates mutable module fields.
func (r *Repo) UpdateModule(ctx context.Context, orgID string, m CourseModule) (CourseModule, string, error) {
	released := ""
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var oldKey *string
		err := tx.QueryRow(ctx,
			`SELECT cm.storage_key FROM course_modules cm JOIN courses c ON c.id = cm.course_id
			 WHERE cm.id=$1 AND c.org_id=$2 AND cm.deleted_at IS NULL FOR UPDATE OF cm`, m.ID, orgID).Scan(&oldKey)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock module: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`UPDATE course_modules cm SET title=$3, type=$4, is_free_preview=$5, storage_key=$6,
			        duration_seconds=$7, content_body=$8, assessment_id=$9, estimated_minutes=$10,
			        starts_at=$11, ends_at=$12, updated_at=now()
			 FROM courses c WHERE cm.id=$1 AND cm.course_id=c.id AND c.org_id=$2 AND cm.deleted_at IS NULL
			 RETURNING cm.updated_at`,
			m.ID, orgID, m.Title, m.Type, m.IsFreePreview, m.StorageKey, m.DurationSeconds,
			m.ContentBody, m.AssessmentID, m.EstimatedMinutes, m.StartsAt, m.EndsAt,
		).Scan(&m.UpdatedAt); err != nil {
			return fmt.Errorf("update module: %w", err)
		}
		if oldKey != nil && (m.StorageKey == nil || *m.StorageKey != *oldKey) {
			released, err = releaseModuleAsset(ctx, tx, orgID, m.ID, *oldKey, false)
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return CourseModule{}, "", ErrNotFound
		}
		return CourseModule{}, "", fmt.Errorf("courses: update module: %w", err)
	}
	return m, released, nil
}

// releaseModuleAsset gives key's bytes back to the org's storage quota once no
// other module can still serve the file: a live module with the same key, or a
// soft-deleted one that a content release still pins, keeps it. When dropping
// the module itself (moduleGone), a release pinning it keeps the file too.
// Returns the key to delete from object storage, or "" when it stays.
func releaseModuleAsset(ctx context.Context, tx pgx.Tx, orgID, moduleID, key string, moduleGone bool) (string, error) {
	const pinned = `EXISTS (SELECT 1 FROM content_releases cr, jsonb_array_elements(cr.manifest->'entities') ent
	                WHERE ent->>'kind' = 'module' AND ent->>'id' = cm.id::text)`
	var inUse bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM course_modules cm JOIN courses c ON c.id = cm.course_id
		   WHERE c.org_id = $1 AND cm.storage_key = $2 AND cm.id <> $3
		     AND (cm.deleted_at IS NULL OR `+pinned+`))
		 OR ($4 AND EXISTS (SELECT 1 FROM course_modules cm WHERE cm.id = $3 AND `+pinned+`))`,
		orgID, key, moduleID, moduleGone).Scan(&inUse); err != nil {
		return "", fmt.Errorf("check asset use: %w", err)
	}
	if inUse {
		return "", nil
	}
	if err := orgstorage.Release(ctx, tx, orgID, key); err != nil {
		return "", err
	}
	return key, nil
}

// SetModuleLabRequired updates a lab module's per-placement Required flag
// (course_modules.lab_is_required) — see module-editor.tsx's Required
// toggle. Scoped to type='lab' modules only; the generic UpdateModule path
// never touches lab_id/lab_is_required.
func (r *Repo) SetModuleLabRequired(ctx context.Context, orgID, moduleID string, required bool) (CourseModule, error) {
	var m CourseModule
	err := r.pool.QueryRow(ctx,
		`UPDATE course_modules cm SET lab_is_required=$3, updated_at=now()
		 FROM courses c WHERE cm.id=$1 AND cm.course_id=c.id AND c.org_id=$2 AND cm.deleted_at IS NULL AND cm.type='lab'
		 RETURNING cm.id, cm.course_id, cm.section_id, cm.title, cm.type, cm.position, cm.is_free_preview,
		           cm.storage_key, cm.duration_seconds, cm.content_body, cm.assessment_id, cm.estimated_minutes,
		           cm.lab_id, cm.lab_is_required, cm.copied_from_module_id, cm.starts_at, cm.ends_at, cm.created_at, cm.updated_at`,
		moduleID, orgID, required,
	).Scan(&m.ID, &m.CourseID, &m.SectionID, &m.Title, &m.Type, &m.Position, &m.IsFreePreview,
		&m.StorageKey, &m.DurationSeconds, &m.ContentBody, &m.AssessmentID, &m.EstimatedMinutes,
		&m.LabID, &m.LabIsRequired, &m.CopiedFromModuleID, &m.StartsAt, &m.EndsAt, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseModule{}, ErrNotFound
		}
		return CourseModule{}, fmt.Errorf("courses: set module lab required: %w", err)
	}
	return m, nil
}

// SetNotesModuleLab points a notes module at a published lab (or clears it
// when labID is nil). The lab must be one the org may place: its own, or a
// platform library lab — same visibility rule labs.Repo.GetLabByModuleID
// applies when serving it back to learners.
func (r *Repo) SetNotesModuleLab(ctx context.Context, orgID, moduleID string, labID *string) (CourseModule, error) {
	var m CourseModule
	err := r.pool.QueryRow(ctx,
		`UPDATE course_modules cm SET lab_id=$3, updated_at=now()
		 FROM courses c WHERE cm.id=$1 AND cm.course_id=c.id AND c.org_id=$2 AND cm.deleted_at IS NULL AND cm.type='notes'
		   AND ($3::uuid IS NULL OR EXISTS (
		     SELECT 1 FROM lab_definitions l
		     WHERE l.id=$3::uuid AND l.is_published=true AND (l.org_id=$2 OR l.library_visibility='platform')))
		 RETURNING cm.id, cm.course_id, cm.section_id, cm.title, cm.type, cm.position, cm.is_free_preview,
		           cm.storage_key, cm.duration_seconds, cm.content_body, cm.assessment_id, cm.estimated_minutes,
		           cm.lab_id, cm.lab_is_required, cm.copied_from_module_id, cm.starts_at, cm.ends_at, cm.created_at, cm.updated_at`,
		moduleID, orgID, labID,
	).Scan(&m.ID, &m.CourseID, &m.SectionID, &m.Title, &m.Type, &m.Position, &m.IsFreePreview,
		&m.StorageKey, &m.DurationSeconds, &m.ContentBody, &m.AssessmentID, &m.EstimatedMinutes,
		&m.LabID, &m.LabIsRequired, &m.CopiedFromModuleID, &m.StartsAt, &m.EndsAt, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseModule{}, ErrNotFound
		}
		return CourseModule{}, fmt.Errorf("courses: set notes module lab: %w", err)
	}
	return m, nil
}

// SoftDeleteModule sets deleted_at; the module remains in DB for progress integrity.
// Its file's bytes go back to the org's storage quota in the same transaction
// unless something still serves it; the returned key (empty if kept) is the
// object for the caller to remove from storage.
func (r *Repo) SoftDeleteModule(ctx context.Context, orgID, moduleID string) (string, error) {
	released := ""
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var key *string
		err := tx.QueryRow(ctx,
			`UPDATE course_modules cm SET deleted_at=now()
			 FROM courses c WHERE cm.id=$1 AND cm.course_id=c.id AND c.org_id=$2 AND cm.deleted_at IS NULL
			 RETURNING cm.storage_key`, moduleID, orgID).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("soft delete module: %w", err)
		}
		if key != nil && *key != "" {
			released, err = releaseModuleAsset(ctx, tx, orgID, moduleID, *key, true)
		}
		return err
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("courses: soft delete module: %w", err)
	}
	return released, nil
}

// ReorderModules sets positions for modules in a section in a single query.
func (r *Repo) ReorderModules(ctx context.Context, orgID, sectionID string, moduleIDs []string) error {
	if len(moduleIDs) == 0 {
		return nil
	}
	positions := make([]int, len(moduleIDs))
	for i := range positions {
		positions[i] = i
	}
	return r.tx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE course_modules cm
			 SET position = u.pos
			 FROM unnest($1::uuid[], $2::int[]) AS u(id, pos)
			 JOIN course_sections cs ON cs.id = cm.section_id
			 JOIN courses c ON c.id = cs.course_id
			 WHERE cm.id = u.id AND cs.id = $3 AND c.org_id = $4 AND cm.deleted_at IS NULL`,
			moduleIDs, positions, sectionID, orgID)
		if err != nil {
			return fmt.Errorf("courses: reorder modules: %w", err)
		}
		return nil
	})
}

// CreateEnrollment enrolls a user in a course. Ignores duplicate (ON CONFLICT DO NOTHING).
// A bundle course without a verified active release refuses (servable.ErrNotServable).
func (r *Repo) CreateEnrollment(ctx context.Context, e Enrollment) (Enrollment, error) {
	rel, err := servable.Resolve(ctx, r.pool, e.CourseID)
	if err != nil {
		return Enrollment{}, fmt.Errorf("courses: create enrollment: %w", err)
	}
	err = r.pool.QueryRow(ctx,
		`INSERT INTO enrollments (user_id, course_id, group_id, enrolled_by, release_id)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (user_id, course_id) DO NOTHING
		 RETURNING id, enrolled_at`,
		e.UserID, e.CourseID, e.GroupID, e.EnrolledBy, rel,
	).Scan(&e.ID, &e.EnrolledAt)
	if err != nil {
		return Enrollment{}, fmt.Errorf("courses: create enrollment: %w", err)
	}
	return e, nil
}

// CreateEnrollmentTx is the tx-aware counterpart of CreateEnrollment, used by
// mentoring.Service.PurchaseCourse so the paid-course enrollment insert
// stays identical to the free-course one (same ON CONFLICT DO NOTHING logic)
// instead of being duplicated in another package.
func (r *Repo) CreateEnrollmentTx(ctx context.Context, tx pgx.Tx, e Enrollment) (Enrollment, error) {
	rel, err := servable.Resolve(ctx, tx, e.CourseID)
	if err != nil {
		return Enrollment{}, fmt.Errorf("courses: create enrollment (tx): %w", err)
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO enrollments (user_id, course_id, group_id, enrolled_by, release_id)
		 VALUES ($1,$2,$3,$4,$5)
		 ON CONFLICT (user_id, course_id) DO NOTHING
		 RETURNING id, enrolled_at`,
		e.UserID, e.CourseID, e.GroupID, e.EnrolledBy, rel,
	).Scan(&e.ID, &e.EnrolledAt)
	if err != nil {
		return Enrollment{}, fmt.Errorf("courses: create enrollment (tx): %w", err)
	}
	return e, nil
}

// RevokeEnrollmentTx removes a course enrollment within tx — the mirror of
// CreateEnrollmentTx, used by mentoring.Service.Refund so a refunded
// purchase also revokes the access it granted. A no-op if the student was
// never enrolled (e.g. the enrollment was already removed by an admin).
func (r *Repo) RevokeEnrollmentTx(ctx context.Context, tx pgx.Tx, userID, courseID string) error {
	if _, err := tx.Exec(ctx,
		`DELETE FROM enrollments WHERE user_id = $1 AND course_id = $2`,
		userID, courseID,
	); err != nil {
		return fmt.Errorf("courses: revoke enrollment (tx): %w", err)
	}
	return nil
}

// IsEnrolled checks if a user is enrolled in a course.
func (r *Repo) IsEnrolled(ctx context.Context, userID, courseID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM enrollments WHERE user_id=$1 AND course_id=$2)`, userID, courseID,
	).Scan(&ok)
	return ok, err
}

// IsOrgStaff reports whether userID holds courses.edit in orgID (authors and
// reviewers of course content), via the effective_permissions view.
func (r *Repo) IsOrgStaff(ctx context.Context, orgID, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM effective_permissions
		   WHERE org_id = $1 AND user_id = $2 AND code = $3)`,
		orgID, userID, PermissionEdit,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("courses: check org staff: %w", err)
	}
	return ok, nil
}

// UpsertReview creates or updates the student's star rating (and optional written review) for a course.
func (r *Repo) UpsertReview(ctx context.Context, rev CourseReview) (CourseReview, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO feedback (org_id, subject_type, subject_id, user_id, rating, comment, kind)
		 SELECT c.org_id, 'course', c.id, $2, $3, NULLIF($4, ''), 'rating' FROM courses c WHERE c.id = $1
		 ON CONFLICT (kind, subject_type, subject_id, user_id) DO UPDATE
		   SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, updated_at = now()
		 RETURNING id, created_at, updated_at`,
		rev.CourseID, rev.UserID, rev.Rating, rev.Comment,
	).Scan(&rev.ID, &rev.CreatedAt, &rev.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseReview{}, ErrNotFound
		}
		return CourseReview{}, fmt.Errorf("courses: upsert review: %w", err)
	}
	return rev, nil
}

// GetMyReview returns the authenticated user's existing rating for a course, if any.
func (r *Repo) GetMyReview(ctx context.Context, userID, courseID string) (CourseReview, error) {
	var rev CourseReview
	err := r.pool.QueryRow(ctx,
		`SELECT id, subject_id, user_id, rating, COALESCE(comment, ''), created_at, updated_at
		 FROM feedback WHERE user_id = $1 AND subject_id = $2 AND subject_type='course' AND kind='rating'`, userID, courseID,
	).Scan(&rev.ID, &rev.CourseID, &rev.UserID, &rev.Rating, &rev.Comment, &rev.CreatedAt, &rev.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CourseReview{}, ErrNotFound
		}
		return CourseReview{}, fmt.Errorf("courses: get my review: %w", err)
	}
	return rev, nil
}

// UpsertReflection creates or updates the student's free-text reflection for
// a lesson module. One row per (user, module) — resubmitting replaces the
// previous answer rather than accumulating a history, same rationale as
// UpsertReview: only the current state matters to readers.
func (r *Repo) UpsertReflection(ctx context.Context, ref LessonReflection) (LessonReflection, error) {
	if ref.Source == "" {
		ref.Source = "manual"
	}
	err := r.pool.QueryRow(ctx,
		`WITH deleted AS (
		   DELETE FROM learning_annotations
		   WHERE user_id=$2 AND source_type='module' AND source_id=$3 AND annotation_type='reflection'
		   RETURNING id
		 )
		 INSERT INTO learning_annotations (org_id, user_id, source_type, source_id, annotation_type, text, meta)
		 VALUES ($1,$2,'module',$3,'reflection',$4,jsonb_build_object('source', $5))
		 RETURNING id, created_at, created_at`,
		ref.OrgID, ref.UserID, ref.ModuleID, ref.Response, ref.Source,
	).Scan(&ref.ID, &ref.CreatedAt, &ref.UpdatedAt)
	if err != nil {
		return LessonReflection{}, fmt.Errorf("courses: upsert reflection: %w", err)
	}
	return ref, nil
}

// GetMyReflection returns the authenticated user's existing reflection for a
// module, if any — used to prefill the textarea so revisiting a lesson shows
// what was already submitted instead of a blank box.
func (r *Repo) GetMyReflection(ctx context.Context, userID, moduleID string) (LessonReflection, error) {
	var ref LessonReflection
	var metaRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, source_id, text, meta, created_at, created_at
		 FROM learning_annotations WHERE user_id = $1 AND source_id = $2 AND source_type='module' AND annotation_type='reflection'`, userID, moduleID,
	).Scan(&ref.ID, &ref.ModuleID, &ref.Response, &metaRaw, &ref.CreatedAt, &ref.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LessonReflection{}, ErrNotFound
		}
		return LessonReflection{}, fmt.Errorf("courses: get my reflection: %w", err)
	}
	var meta map[string]interface{}
	if err := json.Unmarshal(metaRaw, &meta); err == nil {
		if src, ok := meta["source"].(string); ok {
			ref.Source = src
		}
	}
	return ref, nil
}

// UpsertLessonNote creates or updates the student's personal note overlay for
// a lesson module. One row per (user, module) — saving replaces the previous
// note, same rationale as UpsertReflection.
func (r *Repo) UpsertLessonNote(ctx context.Context, note LessonNote) (LessonNote, error) {
	if note.Source == "" {
		note.Source = "manual"
	}
	err := r.pool.QueryRow(ctx,
		`WITH deleted AS (
		   DELETE FROM learning_annotations
		   WHERE user_id=$2 AND source_type='module' AND source_id=$3 AND annotation_type='note'
		   RETURNING id
		 )
		 INSERT INTO learning_annotations (org_id, user_id, source_type, source_id, annotation_type, text, meta)
		 VALUES ($1,$2,'module',$3,'note',$4,jsonb_build_object('source', $5))
		 RETURNING id, created_at, created_at`,
		note.OrgID, note.UserID, note.ModuleID, note.Content, note.Source,
	).Scan(&note.ID, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return LessonNote{}, fmt.Errorf("courses: upsert lesson note: %w", err)
	}
	return note, nil
}

// GetMyLessonNote returns the authenticated user's existing note for a
// module, if any — used to prefill the notes panel.
func (r *Repo) GetMyLessonNote(ctx context.Context, userID, moduleID string) (LessonNote, error) {
	var note LessonNote
	var metaRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, source_id, text, meta, created_at, created_at
		 FROM learning_annotations WHERE user_id = $1 AND source_id = $2 AND source_type='module' AND annotation_type='note'`, userID, moduleID,
	).Scan(&note.ID, &note.ModuleID, &note.Content, &metaRaw, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LessonNote{}, ErrNotFound
		}
		return LessonNote{}, fmt.Errorf("courses: get my lesson note: %w", err)
	}
	var meta map[string]interface{}
	if err := json.Unmarshal(metaRaw, &meta); err == nil {
		if src, ok := meta["source"].(string); ok {
			note.Source = src
		}
	}
	return note, nil
}

// DeleteReflection removes the student's reflection for a module, if any —
// used to revert an MCP log_understanding call that created one where none
// existed before.
func (r *Repo) DeleteReflection(ctx context.Context, orgID, userID, moduleID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM learning_annotations WHERE org_id=$1 AND user_id=$2 AND source_id=$3 AND source_type='module' AND annotation_type='reflection'`,
		orgID, userID, moduleID)
	if err != nil {
		return fmt.Errorf("courses: delete reflection: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteLessonNote removes the student's note for a module, if any — used to
// revert an MCP save_my_lesson_note call that created one where none existed
// before.
func (r *Repo) DeleteLessonNote(ctx context.Context, orgID, userID, moduleID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM learning_annotations WHERE org_id=$1 AND user_id=$2 AND source_id=$3 AND source_type='module' AND annotation_type='note'`,
		orgID, userID, moduleID)
	if err != nil {
		return fmt.Errorf("courses: delete lesson note: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetMyEnrollments returns all courses a student is enrolled in within an
// org, with course data and per-course progress joined in a single query
// (via a LATERAL subquery over course_modules/module_progress) — callers
// that need progress alongside enrollments (e.g. the dashboard) get it in
// one round trip instead of one GetCourseProgress call per enrollment.
// Newest enrollment first, one keyset page at a time (AllMyEnrollments for the whole set).
func (r *Repo) GetMyEnrollments(ctx context.Context, userID, orgID string, archived bool, p pagination.Params) (pagination.Page[Enrollment], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[Enrollment]{
		Select: `SELECT e.id, e.user_id, e.course_id, e.group_id, e.enrolled_by, e.enrolled_at, e.completed_at, e.archived_at,
		        c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url,
		        c.difficulty, c.tags, c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public,
		        c.estimated_hours, c.duration_days, u.name, cr.avg_rating, COALESCE(cr.review_count, 0),
		        c.certificate_threshold_percent, c.created_at, c.updated_at,
		        COALESCE(mp.completed, 0), COALESCE(mp.total, 0), COALESCE(mp.pct, 0), mp.last_activity_at
		 FROM enrollments e
		 JOIN courses c ON c.id = e.course_id
		 JOIN users u ON u.id = c.creator_id` + courseRatingJoin + `
		 LEFT JOIN LATERAL (
		   SELECT
		     COUNT(*) FILTER (WHERE cmp.status = 'completed') AS completed,
		     COUNT(*) AS total,
		     ROUND(100.0 * COUNT(*) FILTER (WHERE cmp.status = 'completed') / NULLIF(COUNT(*), 0), 1) AS pct,
		     MAX(cmp.updated_at) AS last_activity_at
		   FROM course_modules cm
		   LEFT JOIN module_progress cmp ON cmp.module_id = cm.id AND cmp.user_id = e.user_id
		   WHERE cm.course_id = c.id AND cm.deleted_at IS NULL AND ` + pinnedModuleFilter + `
		 ) mp ON true
		 WHERE e.user_id = $1 AND c.org_id = $2 AND (e.archived_at IS NOT NULL) = $3`,
		Args:    []any{userID, orgID, archived},
		TimeCol: "e.enrolled_at",
		IDCol:   "e.id",
		Scan: func(row pgx.Rows) (Enrollment, error) {
			var e Enrollment
			err := row.Scan(
				&e.ID, &e.UserID, &e.CourseID, &e.GroupID, &e.EnrolledBy, &e.EnrolledAt, &e.CompletedAt, &e.ArchivedAt,
				&e.Course.ID, &e.Course.OrgID, &e.Course.CreatorID, &e.Course.Title, &e.Course.Slug,
				&e.Course.Description, &e.Course.CoverURL, &e.Course.Difficulty, &e.Course.Tags,
				&e.Course.Status, &e.Course.ForkedFromID, &e.Course.PriceCents, &e.Course.IsFree, &e.Course.IsPublic,
				&e.Course.EstimatedHours, &e.Course.DurationDays, &e.Course.InstructorName, &e.Course.AvgRating, &e.Course.ReviewCount,
				&e.Course.CertificateThresholdPercent, &e.Course.CreatedAt, &e.Course.UpdatedAt,
				&e.Progress.Completed, &e.Progress.Total, &e.Progress.Pct, &e.Progress.LastActivityAt,
			)
			return e, err
		},
		Key: func(e Enrollment) (time.Time, string) { return e.EnrolledAt, e.ID },
	})
	if err != nil {
		return pagination.Page[Enrollment]{}, fmt.Errorf("courses: my enrollments: %w", err)
	}
	ptrs := make([]*Course, len(page.Items))
	for i := range page.Items {
		ptrs[i] = &page.Items[i].Course
	}
	if err := r.attachInstructors(ctx, orgID, ptrs); err != nil {
		return pagination.Page[Enrollment]{}, err
	}
	return page, nil
}

// AllMyEnrollments walks every page of GetMyEnrollments, for callers that rank or
// dedupe against the learner's whole set.
func (r *Repo) AllMyEnrollments(ctx context.Context, userID, orgID string, archived bool) ([]Enrollment, error) {
	p := pagination.Params{Limit: pagination.MaxLimit}
	var all []Enrollment
	for {
		page, err := r.GetMyEnrollments(ctx, userID, orgID, archived, p)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextCursor == "" {
			return all, nil
		}
		last := page.Items[len(page.Items)-1]
		p.After, p.AfterID = &last.EnrolledAt, last.ID
	}
}

// SetEnrollmentArchived hides (or restores) an enrolled course in the learner's My Courses.
// Access and progress are untouched. ErrNotFound when the learner is not enrolled in the course.
func (r *Repo) SetEnrollmentArchived(ctx context.Context, orgID, userID, courseID string, archived bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE enrollments e
		 SET archived_at = CASE WHEN $4 THEN COALESCE(e.archived_at, now()) ELSE NULL END
		 FROM courses c
		 WHERE c.id = e.course_id AND c.org_id = $1 AND e.user_id = $2 AND e.course_id = $3`,
		orgID, userID, courseID, archived)
	if err != nil {
		return fmt.Errorf("courses: set enrollment archived: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Unenroll removes a learner's own enrollment in a free course and deletes their module
// progress, in one transaction. ErrNotFound when not enrolled; ErrConflict for a paid course
// (a refund is the only way out) or an enrollment assigned through a group.
func (r *Repo) Unenroll(ctx context.Context, orgID, userID, courseID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("courses: unenroll begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var isFree bool
	var groupID *string
	err = tx.QueryRow(ctx,
		`SELECT c.is_free, e.group_id
		 FROM enrollments e JOIN courses c ON c.id = e.course_id
		 WHERE c.org_id = $1 AND e.user_id = $2 AND e.course_id = $3
		 FOR UPDATE OF e`, orgID, userID, courseID).Scan(&isFree, &groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("courses: unenroll lookup: %w", err)
	}
	if !isFree || groupID != nil {
		return ErrConflict
	}
	if _, err := tx.Exec(ctx, `DELETE FROM module_progress WHERE user_id = $1 AND course_id = $2`, userID, courseID); err != nil {
		return fmt.Errorf("courses: unenroll progress: %w", err)
	}
	if err := r.RevokeEnrollmentTx(ctx, tx, userID, courseID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("courses: unenroll commit: %w", err)
	}
	return nil
}

// UpsertProgress creates or updates module progress.
func (r *Repo) UpsertProgress(ctx context.Context, p ModuleProgress) (ModuleProgress, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO module_progress (user_id, module_id, course_id, status, last_position_seconds, completed_at)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (user_id, module_id) DO UPDATE
		   SET status=EXCLUDED.status, last_position_seconds=EXCLUDED.last_position_seconds,
		       completed_at=EXCLUDED.completed_at, updated_at=now()
		 RETURNING id, updated_at`,
		p.UserID, p.ModuleID, p.CourseID, p.Status, p.LastPositionSeconds, p.CompletedAt,
	).Scan(&p.ID, &p.UpdatedAt)
	if err != nil {
		return ModuleProgress{}, fmt.Errorf("courses: upsert progress: %w", err)
	}
	return p, nil
}

// UpsertProgressCompleted marks a module completed and reports whether it was
// already completed beforehand (same pre-statement snapshot as the write, so
// concurrent-request races can't both see "not completed"). The caller uses
// wasAlreadyCompleted to skip re-awarding one-time completion XP when a
// student unmarks and remarks a module complete.
func (r *Repo) UpsertProgressCompleted(ctx context.Context, p ModuleProgress) (updated ModuleProgress, wasAlreadyCompleted bool, err error) {
	err = r.pool.QueryRow(ctx,
		`WITH previous AS (
		   SELECT status FROM module_progress WHERE user_id = $1 AND module_id = $2
		 )
		 INSERT INTO module_progress (user_id, module_id, course_id, status, last_position_seconds, completed_at)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (user_id, module_id) DO UPDATE
		   SET status=EXCLUDED.status, last_position_seconds=EXCLUDED.last_position_seconds,
		       completed_at=EXCLUDED.completed_at, updated_at=now()
		 RETURNING id, updated_at, COALESCE((SELECT status FROM previous), '') = $4`,
		p.UserID, p.ModuleID, p.CourseID, p.Status, p.LastPositionSeconds, p.CompletedAt,
	).Scan(&p.ID, &p.UpdatedAt, &wasAlreadyCompleted)
	if err != nil {
		return ModuleProgress{}, false, fmt.Errorf("courses: upsert progress completed: %w", err)
	}
	return p, wasAlreadyCompleted, nil
}

// pinnedModuleFilter limits course_modules cm to the module set of the
// enrollment's pinned release (manifest entities of kind module) when
// enrollment e has release_id; legacy enrollments (NULL) are unchanged. Used by
// every progress/completion query so the denominator is one definition.
const pinnedModuleFilter = `(e.release_id IS NULL OR cm.id IN (
		   SELECT (ent->>'id')::uuid FROM content_releases cr, jsonb_array_elements(cr.manifest->'entities') ent
		   WHERE cr.id = e.release_id AND ent->>'kind' = 'module'))`

// GetCourseProgress computes the completion percentage for a user in a course.
// An enrollment pinned to a release counts that release's modules, so a later
// release adding modules never lowers an existing learner's completion.
func (r *Repo) GetCourseProgress(ctx context.Context, userID, courseID string) (CourseProgress, error) {
	var cp CourseProgress
	err := r.pool.QueryRow(ctx,
		`SELECT
		   COUNT(*) FILTER (WHERE mp.status = 'completed') AS completed,
		   COUNT(*) AS total,
		   ROUND(100.0 * COUNT(*) FILTER (WHERE mp.status = 'completed') / NULLIF(COUNT(*), 0), 1)
		 FROM course_modules cm
		 LEFT JOIN enrollments e ON e.user_id = $1 AND e.course_id = cm.course_id
		 LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = $1
		 WHERE cm.course_id = $2 AND cm.deleted_at IS NULL AND `+pinnedModuleFilter,
		userID, courseID,
	).Scan(&cp.Completed, &cp.Total, &cp.Pct)
	if err != nil {
		return CourseProgress{}, fmt.Errorf("courses: get progress: %w", err)
	}
	return cp, nil
}

// InsertCheckAttempt records one lesson knowledge-check attempt (correct or
// wrong) — the append-only history the course analytics and revision plan
// read, and the source UpdateProgress checks before allowing a gated notes
// module to be marked complete. Lesson questions live in
// course_modules.knowledge_check, so the module's knowledge_check assessment
// and its question rows are created on first use (and re-versioned when the
// lesson's spec for a question changes). Every submit is its own evaluated
// attempt with one answer, which is what keeps the history append-only under
// attempt_answers' one-answer-per-question-per-attempt key.
func (r *Repo) InsertCheckAttempt(ctx context.Context, a LessonCheckAttempt, spec KnowledgeCheckQuestion) (LessonCheckAttempt, error) {
	specJSON, err := json.Marshal(storedKnowledgeCheck(spec))
	if err != nil {
		return LessonCheckAttempt{}, fmt.Errorf("courses.InsertCheckAttempt: encode spec: %w", err)
	}
	questionType := "mcq"
	if spec.Type == "sql" {
		questionType = "coding"
	}
	score := 0
	if a.IsCorrect {
		score = 1
	}
	err = r.tx(ctx, func(tx pgx.Tx) error {
		// Serialises first-use creation and attempt numbering for this module.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('knowledge_check:' || $1::text))`, a.ModuleID); err != nil {
			return fmt.Errorf("courses: insert check attempt: lock: %w", err)
		}

		// The course's creator authors the generated rows, as they authored the
		// lesson's questions.
		var moduleTitle, orgID, authorID string
		err := tx.QueryRow(ctx,
			`SELECT cm.title, c.org_id, c.creator_id
			   FROM course_modules cm JOIN courses c ON c.id = cm.course_id
			  WHERE cm.id = $1`, a.ModuleID,
		).Scan(&moduleTitle, &orgID, &authorID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("courses: insert check attempt: load module: %w", err)
		}

		var assessmentID string
		err = tx.QueryRow(ctx,
			`WITH existing AS (
			   SELECT id FROM assessments WHERE parent_type = 'module' AND parent_id = $1 AND type = 'knowledge_check'
			 ), created AS (
			   INSERT INTO assessments (org_id, title, slug, type, status, parent_type, parent_id, max_attempts, created_by, published_at)
			   SELECT $2, left($3 || ' · knowledge check', 200), 'knowledge-check-' || $1::text, 'knowledge_check', 'published', 'module', $1, 100, $4, now()
			   WHERE NOT EXISTS (SELECT 1 FROM existing)
			   RETURNING id
			 )
			 SELECT id FROM existing UNION ALL SELECT id FROM created`,
			a.ModuleID, orgID, moduleTitle, authorID,
		).Scan(&assessmentID)
		if err != nil {
			return fmt.Errorf("courses: insert check attempt: ensure assessment: %w", err)
		}

		var assessmentQuestionID, questionID string
		var specMatches bool
		err = tx.QueryRow(ctx,
			`SELECT aq.id, aq.question_id, qv.content = $3::jsonb
			   FROM assessment_questions aq
			   JOIN question_versions qv ON qv.id = aq.version_id
			  WHERE aq.assessment_id = $1 AND qv.content->>'id' = $2`,
			assessmentID, spec.ID, specJSON,
		).Scan(&assessmentQuestionID, &questionID, &specMatches)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			// Archived keeps these system-managed rows out of the org's question bank.
			err = tx.QueryRow(ctx,
				`WITH q AS (
				   INSERT INTO questions (org_id, type, title, status, created_by)
				   VALUES ($1, $2, left($3 || ' · ' || $4, 500), 'archived', $5)
				   RETURNING id
				 ), v AS (
				   INSERT INTO question_versions (question_id, version, content, created_by)
				   SELECT id, 1, $6::jsonb, $5 FROM q
				   RETURNING id, question_id
				 )
				 INSERT INTO assessment_questions (assessment_id, question_id, version_id, position)
				 SELECT $7, v.question_id, v.id, (SELECT count(*) FROM assessment_questions WHERE assessment_id = $7) FROM v
				 RETURNING id, question_id`,
				orgID, questionType, moduleTitle, spec.ID, authorID, specJSON, assessmentID,
			).Scan(&assessmentQuestionID, &questionID)
			if err != nil {
				return fmt.Errorf("courses: insert check attempt: create question: %w", err)
			}
		case err != nil:
			return fmt.Errorf("courses: insert check attempt: find question: %w", err)
		case !specMatches:
			if _, err := tx.Exec(ctx,
				`WITH q AS (
				   UPDATE questions SET current_version = current_version + 1, type = $2, updated_at = now()
				    WHERE id = $1 RETURNING id, current_version
				 ), v AS (
				   INSERT INTO question_versions (question_id, version, content, created_by)
				   SELECT id, current_version, $3::jsonb, $4 FROM q
				   RETURNING id
				 )
				 UPDATE assessment_questions SET version_id = (SELECT id FROM v) WHERE id = $5`,
				questionID, questionType, specJSON, authorID, assessmentQuestionID); err != nil {
				return fmt.Errorf("courses: insert check attempt: re-version question: %w", err)
			}
		}

		var attemptID string
		err = tx.QueryRow(ctx,
			`INSERT INTO assessment_attempts
			   (assessment_id, user_id, org_id, attempt_number, status, started_at, submitted_at, evaluated_at,
			    score, max_score, percentage, passed)
			 SELECT $1, $2, $3, COALESCE(MAX(attempt_number), 0) + 1, 'evaluated', now(), now(), now(), $4::numeric, 1, $4::numeric * 100, $5
			   FROM assessment_attempts WHERE assessment_id = $1 AND user_id = $2
			 RETURNING id`,
			assessmentID, a.UserID, a.OrgID, score, a.IsCorrect,
		).Scan(&attemptID)
		if err != nil {
			return fmt.Errorf("courses: insert check attempt: create attempt: %w", err)
		}

		err = tx.QueryRow(ctx,
			`INSERT INTO attempt_answers (attempt_id, assessment_question_id, question_id, answer, is_correct, points_awarded, max_points, evaluated_at)
			 VALUES ($1, $2, $3, $4, $5, $6, 1, now())
			 RETURNING id, evaluated_at`,
			attemptID, assessmentQuestionID, questionID, a.Answer, a.IsCorrect, score,
		).Scan(&a.ID, &a.CreatedAt)
		if err != nil {
			return fmt.Errorf("courses: insert check attempt: insert answer: %w", err)
		}
		return nil
	})
	if err != nil {
		return LessonCheckAttempt{}, fmt.Errorf("courses.InsertCheckAttempt: %w", err)
	}
	return a, nil
}

// GetPassedQuestionIDs returns the distinct knowledge-check question IDs the
// user has ever answered correctly for the given module.
func (r *Repo) GetPassedQuestionIDs(ctx context.Context, userID, moduleID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT qv.content->>'id'
		 FROM attempt_answers aa
		 JOIN assessment_attempts aat ON aat.id = aa.attempt_id
		 JOIN assessments a ON a.id = aat.assessment_id
		 LEFT JOIN question_versions qv ON qv.question_id = aa.question_id
		 WHERE a.parent_type='module' AND a.parent_id=$1 AND aat.user_id=$2 AND aa.is_correct`,
		moduleID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("courses: get passed question ids: %w", err)
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("courses: get passed question ids: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// GetModuleProgressForCourse returns the per-module progress rows for a user
// in a course, so callers can look up completion status by module_id.
func (r *Repo) GetModuleProgressForCourse(ctx context.Context, userID, courseID string) ([]ModuleProgress, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT mp.id, mp.user_id, mp.module_id, mp.course_id, mp.status,
		        mp.last_position_seconds, mp.completed_at, mp.updated_at
		 FROM module_progress mp
		 JOIN course_modules cm ON cm.id = mp.module_id
		 WHERE mp.user_id=$1 AND mp.course_id=$2 AND cm.deleted_at IS NULL`,
		userID, courseID,
	)
	if err != nil {
		return nil, fmt.Errorf("courses: get module progress: %w", err)
	}
	defer rows.Close()

	out := []ModuleProgress{}
	for rows.Next() {
		var p ModuleProgress
		if err := rows.Scan(&p.ID, &p.UserID, &p.ModuleID, &p.CourseID, &p.Status,
			&p.LastPositionSeconds, &p.CompletedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("courses: scan module progress: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetAllStudentProgress returns progress rows for all enrolled students (instructor view).
func (r *Repo) GetAllStudentProgress(ctx context.Context, orgID, courseID string) ([]StudentProgress, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.name, u.email,
		        COUNT(*) FILTER (WHERE mp.status = 'completed') AS completed,
		        COUNT(*) AS total,
		        ROUND(100.0 * COUNT(*) FILTER (WHERE mp.status = 'completed') / NULLIF(COUNT(*), 0), 1) AS pct
		 FROM enrollments e
		 JOIN users u ON u.id=e.user_id
		 JOIN courses c ON c.id=e.course_id
		 LEFT JOIN course_modules cm ON cm.course_id=e.course_id AND cm.deleted_at IS NULL AND `+pinnedModuleFilter+`
		 LEFT JOIN module_progress mp ON mp.module_id=cm.id AND mp.user_id=e.user_id
		 WHERE e.course_id=$1 AND c.org_id=$2
		 GROUP BY u.id, u.name, u.email`, courseID, orgID)
	if err != nil {
		return nil, fmt.Errorf("courses: all student progress: %w", err)
	}
	defer rows.Close()
	out := []StudentProgress{}
	for rows.Next() {
		var sp StudentProgress
		if err := rows.Scan(&sp.UserID, &sp.Name, &sp.Email, &sp.Completed, &sp.Total, &sp.Pct); err != nil {
			return nil, fmt.Errorf("courses: scan student progress: %w", err)
		}
		out = append(out, sp)
	}
	return out, rows.Err()
}

// ForkCourse copies a course (with sections and modules) under a new creator.
func (r *Repo) ForkCourse(ctx context.Context, orgID, originalID, creatorID, newTitle, newSlug string) (Course, error) {
	var newCourse Course
	err := r.tx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO courses (org_id, creator_id, title, slug, description, difficulty, tags, forked_from_id, price_cents, is_free)
			 SELECT $1,$2,$3,$4,description,difficulty,tags,$5,price_cents,is_free
			 FROM courses WHERE id=$5 AND org_id=$1
			 RETURNING id, org_id, creator_id, title, slug, description, difficulty, tags, status, forked_from_id, price_cents, is_free, created_at, updated_at`,
			orgID, creatorID, newTitle, newSlug, originalID,
		).Scan(&newCourse.ID, &newCourse.OrgID, &newCourse.CreatorID, &newCourse.Title, &newCourse.Slug,
			&newCourse.Description, &newCourse.Difficulty, &newCourse.Tags, &newCourse.Status,
			&newCourse.ForkedFromID, &newCourse.PriceCents, &newCourse.IsFree,
			&newCourse.CreatedAt, &newCourse.UpdatedAt)
		if err != nil {
			return fmt.Errorf("courses: fork course: %w", err)
		}
		return copySectionsAndModules(ctx, tx, originalID, newCourse.ID)
	})
	if err != nil {
		return Course{}, fmt.Errorf("courses.ForkCourse: %w", err)
	}
	return newCourse, nil
}

// copySectionsAndModules copies every section and (non-deleted) module from
// fromCourseID into toCourseID, preserving position order.
func copySectionsAndModules(ctx context.Context, tx pgx.Tx, fromCourseID, toCourseID string) error {
	origSecs, err := tx.Query(ctx, `SELECT id FROM course_sections WHERE course_id=$1 ORDER BY position`, fromCourseID)
	if err != nil {
		return fmt.Errorf("courses: copy sections: fetch orig: %w", err)
	}
	defer origSecs.Close()
	var origSecIDs []string
	for origSecs.Next() {
		var id string
		if err := origSecs.Scan(&id); err != nil {
			return fmt.Errorf("courses: copy sections: scan orig: %w", err)
		}
		origSecIDs = append(origSecIDs, id)
	}
	if err := origSecs.Err(); err != nil {
		return fmt.Errorf("courses: copy sections: orig rows: %w", err)
	}

	// group_title is copied too so a fork keeps the source course's nested section headings.
	secRows, err := tx.Query(ctx,
		`INSERT INTO course_sections (course_id, title, position, group_title)
		 SELECT $1, title, position, group_title FROM course_sections WHERE course_id=$2 ORDER BY position
		 RETURNING id`,
		toCourseID, fromCourseID)
	if err != nil {
		return fmt.Errorf("courses: copy sections: insert: %w", err)
	}
	defer secRows.Close()
	var newSecIDs []string
	for secRows.Next() {
		var id string
		if err := secRows.Scan(&id); err != nil {
			return fmt.Errorf("courses: copy sections: scan new: %w", err)
		}
		newSecIDs = append(newSecIDs, id)
	}
	if err := secRows.Err(); err != nil {
		return fmt.Errorf("courses: copy sections: new rows: %w", err)
	}

	for i, origSecID := range origSecIDs {
		if i >= len(newSecIDs) {
			break
		}
		// lab_id/lab_is_required are copied too — a forked lab module used to
		// reference nothing (lab_definitions was keyed by module_id, which a
		// fork always changes), leaving every forked lab dead. See L0 in
		// docs/debug-labs.md and 044_course_library.sql's relink backfill for
		// courses forked before this fix shipped.
		if _, err := tx.Exec(ctx,
			`INSERT INTO course_modules (course_id, section_id, title, type, position, is_free_preview, storage_key, duration_seconds, content_body, assessment_id, estimated_minutes, lab_id, lab_is_required)
			 SELECT $1,$2,title,type,position,is_free_preview,storage_key,duration_seconds,content_body,assessment_id,estimated_minutes,lab_id,lab_is_required
			 FROM course_modules WHERE section_id=$3 AND deleted_at IS NULL ORDER BY position`,
			toCourseID, newSecIDs[i], origSecID); err != nil {
			return fmt.Errorf("courses: copy modules for section %s: %w", origSecID, err)
		}
		// Practice problems hang off the module id, which a copy changes. The
		// copied module is the one at the same position in the new section.
		if _, err := tx.Exec(ctx,
			`INSERT INTO coding_problems (module_id, position, title, difficulty, content)
			 SELECT dst.id, p.position, p.title, p.difficulty, p.content
			 FROM course_modules src
			 JOIN course_modules dst ON dst.section_id = $1 AND dst.position = src.position AND dst.type = src.type AND dst.deleted_at IS NULL
			 JOIN coding_problems p ON p.module_id = src.id AND p.retired_at IS NULL
			 WHERE src.section_id = $2 AND src.type = $3 AND src.deleted_at IS NULL`,
			newSecIDs[i], origSecID, ModuleTypeCoding); err != nil {
			return fmt.Errorf("courses: copy coding problems for section %s: %w", origSecID, err)
		}
	}
	return nil
}

// GetRecentReflections returns a user's most recently updated
// lesson_reflections across every course, newest first, with the
// lesson/course title already joined in — the "what have I recently
// understood or struggled with" feed behind get_learning_context.
func (r *Repo) GetRecentReflections(ctx context.Context, orgID, userID string, limit int) ([]ReflectionSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.title, cm.title, cm.id, la.text, la.meta, la.created_at
		 FROM learning_annotations la
		 JOIN course_modules cm ON cm.id = la.source_id
		 JOIN courses c ON c.id = cm.course_id
		 WHERE la.user_id = $1 AND la.org_id = $2 AND la.source_type='module' AND la.annotation_type='reflection'
		 ORDER BY la.created_at DESC LIMIT $3`, userID, orgID, limit)
	if err != nil {
		return nil, fmt.Errorf("courses: get recent reflections: %w", err)
	}
	defer rows.Close()
	out := []ReflectionSummary{}
	for rows.Next() {
		var s ReflectionSummary
		var metaRaw []byte
		if err := rows.Scan(&s.CourseTitle, &s.ModuleTitle, &s.ModuleID, &s.Response, &metaRaw, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("courses: scan recent reflection: %w", err)
		}
		var meta map[string]interface{}
		if err := json.Unmarshal(metaRaw, &meta); err == nil {
			if src, ok := meta["source"].(string); ok {
				s.Source = src
			}
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ─── Next-topic discovery ─────────────────────────────────────────────────────

// maxNextTopicCandidates bounds the catalog slice ranked in Go per request.
// ponytail: newest 200 free courses; push scoring into SQL if a catalog outgrows it.
const maxNextTopicCandidates = 200

// ListNextTopicCandidates returns orgID's published, free courses (the same
// visibility rule ListCourses uses) minus excludeCourseIDs, newest first with
// id as tiebreak so the order is stable. Paid courses are excluded: a
// suggestion must never route an unpurchased course into a checkout flow.
func (r *Repo) ListNextTopicCandidates(ctx context.Context, orgID string, excludeCourseIDs []string) ([]Course, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT c.id, c.org_id, c.creator_id, c.title, c.slug, c.description, c.cover_url, c.difficulty, c.tags,
		        c.status, c.forked_from_id, c.price_cents, c.is_free, c.is_public, c.estimated_hours, c.duration_days,
		        u.name, cr.avg_rating, COALESCE(cr.review_count, 0), c.starts_at, c.ends_at,
		        c.certificate_threshold_percent, c.created_at, c.updated_at
		 FROM courses c
		 JOIN users u ON u.id = c.creator_id`+courseRatingJoin+`
		 WHERE c.org_id = $1 AND c.status = 'published' AND c.is_free = true
		   AND NOT (c.id = ANY($2::uuid[]))
		 ORDER BY c.created_at DESC, c.id
		 LIMIT $3`,
		orgID, excludeCourseIDs, maxNextTopicCandidates)
	if err != nil {
		return nil, fmt.Errorf("courses: list next-topic candidates: %w", err)
	}
	defer rows.Close()

	var out []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.OrgID, &c.CreatorID, &c.Title, &c.Slug, &c.Description, &c.CoverURL,
			&c.Difficulty, &c.Tags, &c.Status, &c.ForkedFromID, &c.PriceCents, &c.IsFree, &c.IsPublic,
			&c.EstimatedHours, &c.DurationDays, &c.InstructorName, &c.AvgRating, &c.ReviewCount, &c.StartsAt, &c.EndsAt,
			&c.CertificateThresholdPercent, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("courses: scan next-topic candidate: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetTopicsInterest returns the student's stated topic interests from
// onboarding (user_profiles.topics_interest) — empty if they never set any or
// have no profile row at all, never an error for that case, since "no stated
// interest" is a normal, common state, not a failure.
func (r *Repo) GetTopicsInterest(ctx context.Context, userID string) ([]string, error) {
	var tags []string
	err := r.pool.QueryRow(ctx,
		`SELECT topics_interest FROM user_profiles WHERE user_id = $1`, userID,
	).Scan(&tags)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("courses: get topics interest: %w", err)
	}
	return tags, nil
}

// AssessmentInOrg reports whether assessmentID belongs to orgID.
func (r *Repo) AssessmentInOrg(ctx context.Context, orgID, assessmentID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM assessments WHERE id=$1 AND org_id=$2)`, assessmentID, orgID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("courses.Repo.AssessmentInOrg: %w", err)
	}
	return ok, nil
}

// BlockingModuleID returns the first required module before moduleID, in
// section then module order, that userID has not completed ("" when none).
// Every module is required except a lab module whose placement is optional.
func (r *Repo) BlockingModuleID(ctx context.Context, userID string, m CourseModule) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`SELECT cm.id
		 FROM course_modules cm
		 JOIN course_sections s ON s.id = cm.section_id
		 LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = $1
		 WHERE cm.course_id = $2 AND cm.deleted_at IS NULL
		   AND (s.position, cm.position) < (SELECT s2.position, m2.position FROM course_modules m2
		                                    JOIN course_sections s2 ON s2.id = m2.section_id WHERE m2.id = $3)
		   AND (cm.type <> 'lab' OR cm.lab_is_required)
		   AND COALESCE(mp.status, '') <> 'completed'
		 ORDER BY s.position, cm.position
		 LIMIT 1`, userID, m.CourseID, m.ID,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("courses: blocking module: %w", err)
	}
	return id, nil
}

// IsSequential reports whether the course enforces module order.
func (r *Repo) IsSequential(ctx context.Context, courseID string) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx, `SELECT enforce_sequential FROM courses WHERE id = $1`, courseID).Scan(&ok); err != nil {
		return false, fmt.Errorf("courses: is sequential: %w", err)
	}
	return ok, nil
}
