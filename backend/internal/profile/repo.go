package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/knowledge"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/db"
)

// Repo is the data-access layer for the profile domain.
// All methods are scoped to the calling user — no org filtering needed here.
type Repo struct {
	pool *pgxpool.Pool
}

// NewRepo constructs a Repo over the shared connection pool.
func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// tx runs fn inside a transaction, rolling back on error and committing on success.
func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("profile: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("profile: commit tx: %w", err)
	}
	return nil
}

// GetLockedFields returns the union of locked_fields set by bulk-import
// admins across every group_member_details row for userID. A student who
// belongs to multiple groups gets the most restrictive combination.
func (r *Repo) GetLockedFields(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT unnest(locked_fields) FROM group_member_details WHERE user_id = $1`,
		userID)
	if err != nil {
		return nil, fmt.Errorf("profile: get locked fields: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			return nil, fmt.Errorf("profile: scan locked field: %w", err)
		}
		out = append(out, field)
	}
	return out, rows.Err()
}

// ─── GetProfile ───────────────────────────────────────────────────────────────

// GetProfile returns the full profile for userID by LEFT JOINing users and
// user_profiles. When no user_profiles row exists the profile columns are nil /
// zero-value. Skills, social links, and stats are NOT populated here; the
// service loads them in separate calls and sets them on the returned struct.
func (r *Repo) GetProfile(ctx context.Context, userID string) (*Profile, error) {
	const q = `
		SELECT
			u.id, u.name, u.avatar_url, u.email,
			p.display_name, p.bio, p.profile_slug,
			COALESCE(p.public_enabled,    false),
			COALESCE(p.show_skills,       true),
			COALESCE(p.show_achievements, true),
			COALESCE(p.show_certificates, true),
			COALESCE(p.show_activity,     true),
			p.experience_level, p.learning_goal, p.topics_interest,
			p.weekly_time_commitment, p.preferred_learning_style,
			p.current_role, p.years_of_experience,
			p.language, p.timezone, p.weekly_goal_hrs, p.default_landing_page,
			p.notifications, p.learning,
			COALESCE(p.created_at, u.created_at),
			COALESCE(p.updated_at, u.updated_at)
		FROM users u
		LEFT JOIN user_profiles p ON p.user_id = u.id
		WHERE u.id = $1`

	var (
		prof           Profile
		notifRaw       []byte
		learningRaw    []byte
		topicsInterest []string
	)

	err := r.pool.QueryRow(ctx, q, userID).Scan(
		&prof.UserID, &prof.Name, &prof.AvatarURL, &prof.Email,
		&prof.DisplayName, &prof.Bio, &prof.ProfileSlug,
		&prof.PublicEnabled, &prof.ShowSkills, &prof.ShowAchievements,
		&prof.ShowCertificates, &prof.ShowActivity,
		&prof.ExperienceLevel, &prof.LearningGoal, &topicsInterest,
		&prof.WeeklyTimeCommitment, &prof.PreferredLearningStyle,
		&prof.CurrentRole, &prof.YearsOfExperience,
		&prof.Language, &prof.Timezone, &prof.WeeklyGoalHrs, &prof.DefaultLandingPage,
		&notifRaw, &learningRaw,
		&prof.CreatedAt, &prof.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("profile: get profile: %w", err)
	}
	if prof.Learning, err = decodeLearning(learningRaw); err != nil {
		return nil, err
	}

	prof.TopicsInterest = topicsInterest
	if len(notifRaw) > 0 {
		if err := json.Unmarshal(notifRaw, &prof.Notifications); err != nil {
			return nil, fmt.Errorf("profile: unmarshal notifications: %w", err)
		}
	}

	return &prof, nil
}

// ─── GetSkills ────────────────────────────────────────────────────────────────

// skillJSON mirrors one element of user_profiles.skills (jsonb array).
type skillJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

// GetSkills returns all skills for userID (from user_profiles.skills),
// ordered by skill name ASC. Returns an empty slice when the user has no
// profile row or an empty skills array.
func (r *Repo) GetSkills(ctx context.Context, userID string) ([]Skill, error) {
	const q = `SELECT skills FROM user_profiles WHERE user_id = $1`

	var raw []byte
	err := r.pool.QueryRow(ctx, q, userID).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("profile: get skills: %w", err)
	}

	skills := []Skill{}
	if len(raw) > 0 {
		var parsed []skillJSON
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, fmt.Errorf("profile: unmarshal skills: %w", err)
		}
		for _, s := range parsed {
			skills = append(skills, Skill{ID: s.ID, SkillName: s.Name, SkillLevel: s.Level, CreatedAt: s.CreatedAt})
		}
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].SkillName < skills[j].SkillName })
	return skills, nil
}

// ─── GetSocialLinks ───────────────────────────────────────────────────────────

// GetSocialLinks returns social links for userID from user_profiles. Returns
// nil (not ErrNotFound) when no profile row exists, or when it exists but no
// link has ever been set, so the caller can treat it as "links not yet set".
func (r *Repo) GetSocialLinks(ctx context.Context, userID string) (*SocialLinks, error) {
	const q = `
		SELECT linkedin_url, github_url, portfolio_url, updated_at
		FROM user_profiles
		WHERE user_id = $1`

	var sl SocialLinks
	err := r.pool.QueryRow(ctx, q, userID).Scan(
		&sl.LinkedIn, &sl.GitHub, &sl.Portfolio, &sl.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("profile: get social links: %w", err)
	}
	if sl.LinkedIn == nil && sl.GitHub == nil && sl.Portfolio == nil {
		return nil, nil
	}
	return &sl, nil
}

// ─── GetStats ─────────────────────────────────────────────────────────────────

// GetStats returns aggregated stats for userID. Enrollment/completion/streak
// counters come from user_stats (zero when no row exists); every other count is
// derived from its source table so it can never drift.
func (r *Repo) GetStats(ctx context.Context, userID string) (*Stats, error) {
	var s Stats

	err := r.pool.QueryRow(ctx, `
		SELECT courses_enrolled, courses_completed, current_streak_days
		FROM user_stats
		WHERE user_id = $1`, userID).Scan(&s.CoursesEnrolled, &s.CoursesCompleted, &s.CurrentStreakDays)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("profile: get stats: %w", err)
	}

	// Completed roadmaps are the user's roadmap paths whose status was derived as completed.
	err = r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND status = 'evaluated'),
			(SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND status = 'evaluated' AND passed = true),
			(SELECT COUNT(*) FROM user_problem_progress WHERE user_id = $1 AND status = 'done'),
			(SELECT COUNT(*) FROM certificates WHERE user_id = $1 AND revoked_at IS NULL),
			(SELECT COUNT(*) FROM paths WHERE created_by = $1 AND goal_description IS NOT NULL AND status = 'completed' AND deleted_at IS NULL)`,
		userID).Scan(&s.TestsAttempted, &s.TestsPassed, &s.ProblemsSolved, &s.CertificatesEarned, &s.RoadmapsCompleted)
	if err != nil {
		return nil, fmt.Errorf("profile: get derived stats: %w", err)
	}

	return &s, nil
}

// ─── UpsertProfile ────────────────────────────────────────────────────────────

// decodeLearning reads the stored learning prefs; an empty object yields the defaults.
func decodeLearning(raw []byte) (knowledge.Prefs, error) {
	var p knowledge.Prefs
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return p, fmt.Errorf("profile: unmarshal learning: %w", err)
		}
	}
	return p.WithDefaults(), nil
}

// UpsertProfile upserts user_profiles for userID and optionally updates
// users.name. The tx parameter is non-nil when the call is part of a larger
// transaction (e.g. when social links are also being written). Only non-nil
// pointer fields are applied; existing values are preserved via COALESCE.
// Returns ErrConflict when display_name or profile_slug is taken.
func (r *Repo) UpsertProfile(ctx context.Context, tx pgx.Tx, userID string, input UpdateProfileInput) error {
	var notifRaw []byte
	if input.Notifications != nil {
		var err error
		notifRaw, err = json.Marshal(input.Notifications)
		if err != nil {
			return fmt.Errorf("profile: marshal notifications: %w", err)
		}
	}

	var learningRaw interface{}
	if input.Learning != nil {
		b, err := json.Marshal(input.Learning.WithDefaults())
		if err != nil {
			return fmt.Errorf("profile: marshal learning: %w", err)
		}
		learningRaw = b
	}

	exec := func(q string, args ...interface{}) error {
		var err error
		if tx != nil {
			_, err = tx.Exec(ctx, q, args...)
		} else {
			_, err = r.pool.Exec(ctx, q, args...)
		}
		return err
	}

	if input.Name != nil {
		const nameQ = `UPDATE users SET name = $1, updated_at = now() WHERE id = $2`
		if err := exec(nameQ, *input.Name, userID); err != nil {
			return fmt.Errorf("profile: update user name: %w", err)
		}
	}

	const upsertQ = `
		INSERT INTO user_profiles (
			user_id,
			experience_level, learning_goal, topics_interest,
			weekly_time_commitment, preferred_learning_style,
			"current_role", years_of_experience,
			language, timezone, weekly_goal_hrs, default_landing_page, notifications,
			display_name, bio,
			public_enabled, show_skills, show_achievements,
			show_certificates, show_activity, last_page, learning,
			updated_at
		) VALUES (
			$1,
			$2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			COALESCE($16, false),
			COALESCE($17, true),
			COALESCE($18, true),
			COALESCE($19, true),
			COALESCE($20, true),
			$21,
			COALESCE($22::jsonb, '{}'::jsonb),
			now()
		)
		ON CONFLICT (user_id) DO UPDATE SET
			experience_level         = COALESCE($2,  user_profiles.experience_level),
			learning_goal            = COALESCE($3,  user_profiles.learning_goal),
			topics_interest          = COALESCE($4,  user_profiles.topics_interest),
			weekly_time_commitment   = COALESCE($5,  user_profiles.weekly_time_commitment),
			preferred_learning_style = COALESCE($6,  user_profiles.preferred_learning_style),
			"current_role"           = COALESCE($7,  user_profiles.current_role),
			years_of_experience      = COALESCE($8,  user_profiles.years_of_experience),
			language                 = COALESCE($9,  user_profiles.language),
			timezone                 = COALESCE($10, user_profiles.timezone),
			weekly_goal_hrs          = COALESCE($11, user_profiles.weekly_goal_hrs),
			default_landing_page     = COALESCE($12, user_profiles.default_landing_page),
			notifications            = COALESCE($13, user_profiles.notifications),
			display_name             = COALESCE($14, user_profiles.display_name),
			bio                      = COALESCE($15, user_profiles.bio),
			public_enabled           = COALESCE($16, user_profiles.public_enabled),
			show_skills              = COALESCE($17, user_profiles.show_skills),
			show_achievements        = COALESCE($18, user_profiles.show_achievements),
			show_certificates        = COALESCE($19, user_profiles.show_certificates),
			show_activity            = COALESCE($20, user_profiles.show_activity),
			last_page                = COALESCE($21, user_profiles.last_page),
			learning                 = COALESCE($22::jsonb, user_profiles.learning),
			updated_at               = now()`

	err := exec(upsertQ,
		userID,
		input.ExperienceLevel,
		input.LearningGoal,
		nilOrSlice(input.TopicsInterest),
		input.WeeklyTimeCommitment,
		input.PreferredLearningStyle,
		input.CurrentRole,
		input.YearsOfExperience,
		input.Language,
		input.Timezone,
		input.WeeklyGoalHrs,
		input.DefaultLandingPage,
		nilOrBytes(notifRaw),
		input.DisplayName,
		input.Bio,
		input.PublicEnabled,
		input.ShowSkills,
		input.ShowAchievements,
		input.ShowCertificates,
		input.ShowActivity,
		input.LastPage,
		learningRaw,
	)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return ErrConflict
		}
		return fmt.Errorf("profile: upsert profile: %w", err)
	}
	return nil
}

// UpsertProfileSlug sets profile_slug for userID.
// Returns ErrConflict when the slug is taken by another user.
func (r *Repo) UpsertProfileSlug(ctx context.Context, userID, slug string) error {
	const q = `
		INSERT INTO user_profiles (user_id, profile_slug, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (user_id) DO UPDATE SET
			profile_slug = EXCLUDED.profile_slug,
			updated_at   = now()`
	_, err := r.pool.Exec(ctx, q, userID, slug)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return ErrConflict
		}
		return fmt.Errorf("profile: upsert slug: %w", err)
	}
	return nil
}

// ─── UpdateAvatar / DeleteAvatar ─────────────────────────────────────────────

// UpdateAvatar sets users.avatar_url for userID.
func (r *Repo) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	const q = `UPDATE users SET avatar_url = $1, updated_at = now() WHERE id = $2`
	_, err := r.pool.Exec(ctx, q, avatarURL, userID)
	if err != nil {
		return fmt.Errorf("profile: update avatar: %w", err)
	}
	return nil
}

// DeleteAvatar reads the current avatar_url, sets it to NULL, and returns the
// old URL so the caller can delete the storage object. Returns ("", nil) when
// no avatar was set.
func (r *Repo) DeleteAvatar(ctx context.Context, userID string) (string, error) {
	var oldURL *string
	const selectQ = `SELECT avatar_url FROM users WHERE id = $1`
	if err := r.pool.QueryRow(ctx, selectQ, userID).Scan(&oldURL); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("profile: read avatar url: %w", err)
	}

	const updateQ = `UPDATE users SET avatar_url = NULL, updated_at = now() WHERE id = $1`
	if _, err := r.pool.Exec(ctx, updateQ, userID); err != nil {
		return "", fmt.Errorf("profile: null avatar url: %w", err)
	}

	if oldURL == nil {
		return "", nil
	}
	return *oldURL, nil
}

// ─── Skills ───────────────────────────────────────────────────────────────────

// AddSkill appends a new skill into user_profiles.skills for userID,
// creating the profile row if none exists yet.
// Returns ErrConflict when a skill with the same name (case-insensitive)
// already exists.
func (r *Repo) AddSkill(ctx context.Context, userID string, input AddSkillInput) (*Skill, error) {
	existing, err := r.GetSkills(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, s := range existing {
		if strings.EqualFold(s.SkillName, input.SkillName) {
			return nil, ErrConflict
		}
	}

	s := Skill{ID: uuid.NewString(), SkillName: input.SkillName, SkillLevel: input.SkillLevel, CreatedAt: time.Now().UTC()}
	elem, err := json.Marshal(skillJSON{ID: s.ID, Name: s.SkillName, Level: s.SkillLevel, CreatedAt: s.CreatedAt})
	if err != nil {
		return nil, fmt.Errorf("profile: marshal skill: %w", err)
	}

	const q = `
		INSERT INTO user_profiles (user_id, skills, updated_at)
		VALUES ($1, jsonb_build_array($2::jsonb), now())
		ON CONFLICT (user_id) DO UPDATE SET
			skills     = COALESCE(user_profiles.skills, '[]'::jsonb) || $2::jsonb,
			updated_at = now()`
	if _, err := r.pool.Exec(ctx, q, userID, elem); err != nil {
		return nil, fmt.Errorf("profile: add skill: %w", err)
	}
	return &s, nil
}

// RemoveSkill deletes a skill by id from user_profiles.skills, scoped to
// userID. Returns ErrNotFound when the skill does not exist.
func (r *Repo) RemoveSkill(ctx context.Context, userID, skillID string) error {
	const q = `
		UPDATE user_profiles SET
			skills = COALESCE((
				SELECT jsonb_agg(elem) FROM jsonb_array_elements(skills) elem
				WHERE elem->>'id' != $2
			), '[]'::jsonb),
			updated_at = now()
		WHERE user_id = $1
		  AND EXISTS (
		    SELECT 1 FROM jsonb_array_elements(COALESCE(skills, '[]'::jsonb)) elem
		    WHERE elem->>'id' = $2
		  )`
	tag, err := r.pool.Exec(ctx, q, userID, skillID)
	if err != nil {
		return fmt.Errorf("profile: remove skill: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ─── Social Links ─────────────────────────────────────────────────────────────

// UpsertSocialLinks upserts all three social link columns for userID.
// All three columns are always written (caller passes nil for unset fields).
// The tx parameter is non-nil when operating inside a larger transaction.
func (r *Repo) UpsertSocialLinks(ctx context.Context, tx pgx.Tx, userID string, linkedin, github, portfolio *string) error {
	const q = `
		INSERT INTO user_profiles (user_id, linkedin_url, github_url, portfolio_url, updated_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (user_id) DO UPDATE SET
			linkedin_url  = EXCLUDED.linkedin_url,
			github_url    = EXCLUDED.github_url,
			portfolio_url = EXCLUDED.portfolio_url,
			updated_at    = now()`

	var execErr error
	if tx != nil {
		_, execErr = tx.Exec(ctx, q, userID, linkedin, github, portfolio)
	} else {
		_, execErr = r.pool.Exec(ctx, q, userID, linkedin, github, portfolio)
	}
	if execErr != nil {
		return fmt.Errorf("profile: upsert social links: %w", execErr)
	}
	return nil
}

// ─── GetBySlug / SlugExists ───────────────────────────────────────────────────

// GetBySlug returns the full profile for the given profile_slug.
// Returns ErrNotFound when the slug does not exist.
func (r *Repo) GetBySlug(ctx context.Context, slug string) (*Profile, error) {
	const q = `
		SELECT
			u.id, u.name, u.avatar_url, u.email,
			p.display_name, p.bio, p.profile_slug,
			COALESCE(p.public_enabled,    false),
			COALESCE(p.show_skills,       true),
			COALESCE(p.show_achievements, true),
			COALESCE(p.show_certificates, true),
			COALESCE(p.show_activity,     true),
			p.experience_level, p.learning_goal, p.topics_interest,
			p.weekly_time_commitment, p.preferred_learning_style,
			p.current_role, p.years_of_experience,
			p.language, p.timezone, p.weekly_goal_hrs,
			p.notifications,
			COALESCE(p.created_at, u.created_at),
			COALESCE(p.updated_at, u.updated_at)
		FROM user_profiles p
		JOIN users u ON u.id = p.user_id
		WHERE p.profile_slug = $1`

	var (
		prof           Profile
		notifRaw       []byte
		topicsInterest []string
	)

	err := r.pool.QueryRow(ctx, q, slug).Scan(
		&prof.UserID, &prof.Name, &prof.AvatarURL, &prof.Email,
		&prof.DisplayName, &prof.Bio, &prof.ProfileSlug,
		&prof.PublicEnabled, &prof.ShowSkills, &prof.ShowAchievements,
		&prof.ShowCertificates, &prof.ShowActivity,
		&prof.ExperienceLevel, &prof.LearningGoal, &topicsInterest,
		&prof.WeeklyTimeCommitment, &prof.PreferredLearningStyle,
		&prof.CurrentRole, &prof.YearsOfExperience,
		&prof.Language, &prof.Timezone, &prof.WeeklyGoalHrs,
		&notifRaw,
		&prof.CreatedAt, &prof.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("profile: get by slug: %w", err)
	}

	prof.TopicsInterest = topicsInterest
	if len(notifRaw) > 0 {
		if err := json.Unmarshal(notifRaw, &prof.Notifications); err != nil {
			return nil, fmt.Errorf("profile: unmarshal notifications: %w", err)
		}
	}

	return &prof, nil
}

// SlugExists returns true when the given slug is already taken by any user.
func (r *Repo) SlugExists(ctx context.Context, slug string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM user_profiles WHERE profile_slug = $1)`
	var exists bool
	if err := r.pool.QueryRow(ctx, q, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("profile: slug exists: %w", err)
	}
	return exists, nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// nilOrSlice dereferences p if non-nil so pgx sees a []string instead of a
// *[]string nil pointer (which it would encode as an empty array, not NULL).
func nilOrSlice(p *[]string) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

// nilOrBytes returns nil when the byte slice is empty so that COALESCE in the
// upsert preserves the existing JSONB value instead of overwriting with NULL.
func nilOrBytes(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	return b
}

// getOldAvatarURL returns the current avatar_url for userID without modifying it.
// Returns ("", nil) when the user has no avatar set.
func (r *Repo) getOldAvatarURL(ctx context.Context, userID string) (string, error) {
	var avatarURL *string
	const q = `SELECT avatar_url FROM users WHERE id = $1`
	if err := r.pool.QueryRow(ctx, q, userID).Scan(&avatarURL); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("profile: get avatar url: %w", err)
	}
	if avatarURL == nil {
		return "", nil
	}
	return *avatarURL, nil
}

// txUpdateWithLinks runs UpsertProfile and UpsertSocialLinks inside a single
// transaction and, if a slug was generated, sets it afterwards.
func (r *Repo) txUpdateWithLinks(ctx context.Context, userID string, input UpdateProfileInput, slug string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		if err := r.UpsertProfile(ctx, tx, userID, input); err != nil {
			return err
		}
		if input.LinkedIn != nil || input.GitHub != nil || input.Portfolio != nil {
			if err := r.UpsertSocialLinks(ctx, tx, userID, input.LinkedIn, input.GitHub, input.Portfolio); err != nil {
				return err
			}
		}
		if slug != "" {
			// Slug upsert happens outside the tx for simplicity (no foreign-key coupling).
			// The profile row already exists after UpsertProfile above, so this
			// update-only path is safe.
			const slugQ = `
				UPDATE user_profiles SET profile_slug = $1, updated_at = now()
				WHERE user_id = $2`
			if _, err := tx.Exec(ctx, slugQ, slug, userID); err != nil {
				if db.IsUniqueViolation(err) {
					return ErrConflict
				}
				return fmt.Errorf("profile: set slug in tx: %w", err)
			}
		}
		return nil
	})
}

// IsActiveOrgMember reports whether userID is an active member of orgID.
func (r *Repo) IsActiveOrgMember(ctx context.Context, orgID, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_members WHERE org_id = $1::uuid AND user_id = $2::uuid AND status = 'active')`,
		orgID, userID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("profile: org membership lookup: %w", err)
	}
	return ok, nil
}
