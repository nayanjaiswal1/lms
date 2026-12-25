package courses

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	maxPrerequisites = 10
	maxUnlockDays    = 1095
	maxMetaTitle     = 60
	maxMetaDesc      = 160
	maxMetaKeywords  = 10
)

type moduleLock struct {
	requires  string
	unlocksAt *time.Time
	reason    string
}

const guestUserID = "00000000-0000-0000-0000-000000000000"

func (s *Service) LockPublicTree(ctx context.Context, tree *CourseTree) error {
	locks, err := s.repo.moduleLocks(ctx, guestUserID, tree.ID)
	if err != nil {
		return err
	}
	for si := range tree.Sections {
		for mi := range tree.Sections[si].Modules {
			m := &tree.Sections[si].Modules[mi]
			if lock, gated := locks[m.ID]; gated && !m.IsFreePreview {
				m.lock(lock)
			}
		}
	}
	return nil
}

func (m *CourseModule) lock(l moduleLock) {
	m.Locked, m.LockReason, m.UnlocksAt = true, l.reason, l.unlocksAt
	m.ContentBody, m.StorageKey, m.AssessmentID, m.LabID, m.KnowledgeCheck = nil, nil, nil, nil, nil
}

type CourseRef struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type ModuleAccess struct {
	ModuleID         string  `json:"module_id"`
	UnlockAfterDays  *int    `json:"unlock_after_days"`
	RequiresModuleID *string `json:"requires_module_id"`
}

type AccessRules struct {
	Prerequisites []CourseRef    `json:"prerequisites"`
	Modules       []ModuleAccess `json:"modules"`
}

func (r *Repo) moduleLocks(ctx context.Context, userID, courseID string) (map[string]moduleLock, error) {
	var course string
	err := r.pool.QueryRow(ctx,
		`SELECT c.title FROM course_prerequisites p JOIN courses c ON c.id = p.requires_course_id
		 WHERE p.course_id = $1 AND NOT EXISTS (
		   SELECT 1 FROM enrollments e WHERE e.course_id = p.requires_course_id AND e.user_id = $2 AND e.completed_at IS NOT NULL)
		 ORDER BY c.title LIMIT 1`, courseID, userID).Scan(&course)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("courses: unmet course prerequisite: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`SELECT cm.id::text,
		        CASE WHEN mp.status IS DISTINCT FROM 'completed' THEN req.id::text END,
		        CASE WHEN mp.status IS DISTINCT FROM 'completed' THEN req.title END,
		        NULLIF(GREATEST(COALESCE(cm.starts_at, '-infinity'),
		          COALESCE(e.enrolled_at + make_interval(days => cm.unlock_after_days), '-infinity')), '-infinity'),
		        CASE WHEN e.id IS NULL THEN cm.unlock_after_days END
		 FROM course_modules cm
		 LEFT JOIN enrollments e ON e.course_id = cm.course_id AND e.user_id = $2
		 LEFT JOIN course_modules req ON req.id = cm.requires_module_id AND req.deleted_at IS NULL
		 LEFT JOIN module_progress mp ON mp.module_id = req.id AND mp.user_id = $2
		 WHERE cm.course_id = $1 AND cm.deleted_at IS NULL`, courseID, userID)
	if err != nil {
		return nil, fmt.Errorf("courses: module locks: %w", err)
	}
	defer rows.Close()
	now := time.Now()
	out := map[string]moduleLock{}
	for rows.Next() {
		var id string
		var requires, title *string
		var at *time.Time
		var days *int
		if err := rows.Scan(&id, &requires, &title, &at, &days); err != nil {
			return nil, fmt.Errorf("courses: scan module lock: %w", err)
		}
		switch {
		case course != "":
			out[id] = moduleLock{reason: fmt.Sprintf("Finish the course \"%s\" first.", course)}
		case at != nil && at.After(now):
			out[id] = moduleLock{unlocksAt: at, reason: "This lesson opens on " + at.UTC().Format("2 January 2006") + "."}
		case days != nil:
			out[id] = moduleLock{reason: fmt.Sprintf("This lesson opens %d days after you join the course.", *days)}
		case requires != nil && title != nil:
			out[id] = moduleLock{requires: *requires, reason: fmt.Sprintf("Complete the lesson \"%s\" to unlock this one.", *title)}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("courses: module lock rows: %w", err)
	}
	return out, nil
}

func (r *Repo) GetAccessRules(ctx context.Context, orgID, courseID string) (AccessRules, error) {
	if err := r.ownsCourse(ctx, orgID, courseID); err != nil {
		return AccessRules{}, err
	}
	out := AccessRules{}
	rows, err := r.pool.Query(ctx, `SELECT c.id::text, c.slug, c.title FROM course_prerequisites p JOIN courses c ON c.id = p.requires_course_id
		WHERE p.course_id = $1 ORDER BY c.title`, courseID)
	if err != nil {
		return AccessRules{}, fmt.Errorf("courses: prerequisites: %w", err)
	}
	if out.Prerequisites, err = pgx.CollectRows(rows, pgx.RowToStructByPos[CourseRef]); err != nil {
		return AccessRules{}, fmt.Errorf("courses: prerequisite rows: %w", err)
	}
	rows, err = r.pool.Query(ctx, `SELECT id::text, unlock_after_days, requires_module_id::text FROM course_modules
		WHERE course_id = $1 AND deleted_at IS NULL AND (unlock_after_days IS NOT NULL OR requires_module_id IS NOT NULL) ORDER BY id`, courseID)
	if err != nil {
		return AccessRules{}, fmt.Errorf("courses: module rules: %w", err)
	}
	if out.Modules, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ModuleAccess]); err != nil {
		return AccessRules{}, fmt.Errorf("courses: module rule rows: %w", err)
	}
	return out, nil
}

func (r *Repo) SetAccessRules(ctx context.Context, orgID, courseID string, prerequisites []string, modules []ModuleAccess) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('course_prerequisites:' || $1, 0))`, orgID); err != nil {
			return fmt.Errorf("courses: lock prerequisites: %w", err)
		}
		var one int
		err := tx.QueryRow(ctx, `SELECT 1 FROM courses WHERE id = $1 AND org_id = $2 FOR UPDATE`, courseID, orgID).Scan(&one)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("courses: lock course for access rules: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM course_prerequisites WHERE course_id = $1`, courseID); err != nil {
			return fmt.Errorf("courses: clear prerequisites: %w", err)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO course_prerequisites (course_id, requires_course_id)
			SELECT $1, id FROM courses WHERE org_id = $2 AND id = ANY ($3::uuid[]) AND id <> $1`, courseID, orgID, prerequisites)
		if err != nil {
			return fmt.Errorf("courses: insert prerequisites: %w", err)
		}
		if int(tag.RowsAffected()) != len(prerequisites) {
			return ValidationError{Field: "prerequisites", Message: "Pick other courses from this organization."}
		}
		var cycle bool
		if err := tx.QueryRow(ctx, `WITH RECURSIVE up AS (
				SELECT requires_course_id AS id FROM course_prerequisites WHERE course_id = $1
				UNION SELECT p.requires_course_id FROM course_prerequisites p JOIN up ON up.id = p.course_id)
			SELECT EXISTS (SELECT 1 FROM up WHERE id = $1)`, courseID).Scan(&cycle); err != nil {
			return fmt.Errorf("courses: check prerequisite cycle: %w", err)
		}
		if cycle {
			return ValidationError{Field: "prerequisites", Message: "One of these courses already needs this course first."}
		}
		if _, err := tx.Exec(ctx, `UPDATE course_modules SET unlock_after_days = NULL, requires_module_id = NULL
			WHERE course_id = $1 AND (unlock_after_days IS NOT NULL OR requires_module_id IS NOT NULL)`, courseID); err != nil {
			return fmt.Errorf("courses: clear module rules: %w", err)
		}
		for _, m := range modules {
			tag, err := tx.Exec(ctx,
				`UPDATE course_modules cm SET unlock_after_days = $3, requires_module_id = $4, updated_at = now()
				 FROM course_sections s
				 WHERE cm.id = $1 AND cm.course_id = $2 AND cm.deleted_at IS NULL AND s.id = cm.section_id
				   AND ($4::uuid IS NULL OR EXISTS (
				     SELECT 1 FROM course_modules r JOIN course_sections rs ON rs.id = r.section_id
				     WHERE r.id = $4::uuid AND r.course_id = $2 AND r.deleted_at IS NULL
				       AND (rs.position, r.position) < (s.position, cm.position)))`,
				m.ModuleID, courseID, m.UnlockAfterDays, m.RequiresModuleID)
			if err != nil {
				return fmt.Errorf("courses: save module rule: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return ValidationError{Field: "modules", Message: "A lesson can only depend on an earlier lesson of this course."}
			}
		}
		return nil
	})
}

func copyAccessRules(ctx context.Context, tx pgx.Tx, fromCourseID, toCourseID string) error {
	const placed = `SELECT cm.id, s.position AS sp, cm.position AS mp, cm.unlock_after_days, cm.requires_module_id
		FROM course_modules cm JOIN course_sections s ON s.id = cm.section_id WHERE cm.deleted_at IS NULL AND cm.course_id = `
	if _, err := tx.Exec(ctx, `WITH old AS (`+placed+`$1), new AS (`+placed+`$2)
		UPDATE course_modules t SET unlock_after_days = old.unlock_after_days, requires_module_id = nr.id
		FROM new JOIN old ON old.sp = new.sp AND old.mp = new.mp
		LEFT JOIN old ro ON ro.id = old.requires_module_id
		LEFT JOIN new nr ON nr.sp = ro.sp AND nr.mp = ro.mp
		WHERE t.id = new.id AND (old.unlock_after_days IS NOT NULL OR nr.id IS NOT NULL)`, fromCourseID, toCourseID); err != nil {
		return fmt.Errorf("courses: copy module rules: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO course_prerequisites (course_id, requires_course_id)
		SELECT $2, requires_course_id FROM course_prerequisites WHERE course_id = $1`, fromCourseID, toCourseID); err != nil {
		return fmt.Errorf("courses: copy prerequisites: %w", err)
	}
	return nil
}

func (h *Handler) GetAccessRules(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	rules, err := h.repo.GetAccessRules(r.Context(), claims.OrgID, httputil.URLParam(r, "courseID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rules)
}

func (h *Handler) PutAccessRules(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Prerequisites []string       `json:"prerequisites"`
		Modules       []ModuleAccess `json:"modules"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	seen := map[string]bool{}
	for _, id := range req.Prerequisites {
		if uuid.Validate(id) != nil || seen[id] {
			fields["prerequisites"] = "Pick each course once."
		}
		seen[id] = true
	}
	if len(req.Prerequisites) > maxPrerequisites {
		fields["prerequisites"] = "Use up to 10 courses."
	}
	for _, m := range req.Modules {
		if uuid.Validate(m.ModuleID) != nil || (m.RequiresModuleID != nil && uuid.Validate(*m.RequiresModuleID) != nil) {
			fields["modules"] = "Unknown lesson."
		}
		if m.UnlockAfterDays != nil && (*m.UnlockAfterDays < 1 || *m.UnlockAfterDays > maxUnlockDays) {
			fields["modules"] = "Use 1 to 1095 days."
		}
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if err := h.repo.SetAccessRules(r.Context(), claims.OrgID, courseID, req.Prerequisites, req.Modules); err != nil {
		writeDomainError(w, err)
		return
	}
	h.recordAudit(r, claims.OrgID, claims.UserID, "course.access_rules_updated", "course", courseID)
	h.GetAccessRules(w, r)
}

type SEO struct {
	Title       string   `json:"meta_title"`
	Description string   `json:"meta_description"`
	Keywords    []string `json:"meta_keywords"`
}

func (s *SEO) clean() map[string]string {
	fields := map[string]string{}
	s.Title, s.Description = strings.TrimSpace(s.Title), strings.TrimSpace(s.Description)
	if utf8.RuneCountInString(s.Title) > maxMetaTitle {
		fields["meta_title"] = "Use up to 60 characters."
	}
	if utf8.RuneCountInString(s.Description) > maxMetaDesc {
		fields["meta_description"] = "Use up to 160 characters."
	}
	keywords := []string{}
	for _, k := range s.Keywords {
		if k = strings.TrimSpace(k); k != "" {
			keywords = append(keywords, k)
		}
	}
	if len(keywords) > maxMetaKeywords {
		fields["meta_keywords"] = "Use up to 10 keywords."
	}
	s.Keywords = keywords
	return fields
}

const seoColumns = `COALESCE(meta_title, ''), COALESCE(meta_description, ''), meta_keywords`

func (r *Repo) seo(ctx context.Context, query string, args ...any) (SEO, error) {
	var s SEO
	err := r.pool.QueryRow(ctx, query, args...).Scan(&s.Title, &s.Description, &s.Keywords)
	if errors.Is(err, pgx.ErrNoRows) {
		return SEO{}, ErrNotFound
	}
	if err != nil {
		return SEO{}, fmt.Errorf("courses: seo: %w", err)
	}
	return s, nil
}

func (h *Handler) GetSEO(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	s, err := h.repo.seo(r.Context(), `SELECT `+seoColumns+` FROM courses WHERE id = $1 AND org_id = $2`,
		httputil.URLParam(r, "courseID"), claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) GetPublicSEO(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.seo(r.Context(), `SELECT `+seoColumns+` FROM courses WHERE slug = $1 AND is_public AND status = 'published'
		ORDER BY created_at LIMIT 1`, httputil.URLParam(r, "slug"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) PutSEO(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SEO
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := req.clean(); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	s, err := h.repo.seo(r.Context(),
		`UPDATE courses SET meta_title = NULLIF($3, ''), meta_description = NULLIF($4, ''), meta_keywords = $5, updated_at = now()
		 WHERE id = $1 AND org_id = $2 RETURNING `+seoColumns,
		httputil.URLParam(r, "courseID"), claims.OrgID, req.Title, req.Description, req.Keywords)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, s)
}
