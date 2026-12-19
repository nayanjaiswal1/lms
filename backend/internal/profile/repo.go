package profile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/topics"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/nayanjaiswal1/kit/db"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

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

type skillJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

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

func (r *Repo) GetStats(ctx context.Context, userID string) (*Stats, error) {
	var s Stats

	err := r.pool.QueryRow(ctx, `
		SELECT courses_enrolled, courses_completed, current_streak_days
		FROM user_stats
		WHERE user_id = $1`, userID).Scan(&s.CoursesEnrolled, &s.CoursesCompleted, &s.CurrentStreakDays)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("profile: get stats: %w", err)
	}

	err = r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND status = 'evaluated'),
			(SELECT COUNT(*) FROM assessment_attempts WHERE user_id = $1 AND status = 'evaluated' AND passed = true),
			(SELECT COUNT(*) FROM user_topics ut WHERE ut.user_id = $1 AND `+topics.DoneSQL("ut")+` AND EXISTS (SELECT 1 FROM path_items si JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = ut.user_id WHERE si.topic_key = ut.topic_key)),
			(SELECT COUNT(*) FROM certificates WHERE user_id = $1 AND revoked_at IS NULL),
			(SELECT COUNT(*) FROM paths WHERE created_by = $1 AND goal_description IS NOT NULL AND status = 'completed' AND deleted_at IS NULL)`,
		userID).Scan(&s.TestsAttempted, &s.TestsPassed, &s.ProblemsSolved, &s.CertificatesEarned, &s.RoadmapsCompleted)
	if err != nil {
		return nil, fmt.Errorf("profile: get derived stats: %w", err)
	}

	return &s, nil
}

func decodeLearning(raw []byte) (knowledge.Prefs, error) {
	var p knowledge.Prefs
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return p, fmt.Errorf("profile: unmarshal learning: %w", err)
		}
	}
	return p.WithDefaults(), nil
}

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
			$2, $3, $4, $5, $6, NULLIF($7::text, ''), $8, $9, $10, $11, $12, $13, NULLIF($14::text, ''), NULLIF($15::text, ''),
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
			"current_role"           = CASE WHEN $7::text IS NULL THEN user_profiles.current_role ELSE NULLIF($7::text, '') END,
			years_of_experience      = COALESCE($8,  user_profiles.years_of_experience),
			language                 = COALESCE($9,  user_profiles.language),
			timezone                 = COALESCE($10, user_profiles.timezone),
			weekly_goal_hrs          = COALESCE($11, user_profiles.weekly_goal_hrs),
			default_landing_page     = COALESCE($12, user_profiles.default_landing_page),
			notifications            = COALESCE($13, user_profiles.notifications),
			display_name             = CASE WHEN $14::text IS NULL THEN user_profiles.display_name ELSE NULLIF($14::text, '') END,
			bio                      = CASE WHEN $15::text IS NULL THEN user_profiles.bio ELSE NULLIF($15::text, '') END,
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

func (r *Repo) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	const q = `UPDATE users SET avatar_url = $1, updated_at = now() WHERE id = $2`
	_, err := r.pool.Exec(ctx, q, avatarURL, userID)
	if err != nil {
		return fmt.Errorf("profile: update avatar: %w", err)
	}
	return nil
}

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

func (r *Repo) UpsertSocialLinks(ctx context.Context, tx pgx.Tx, userID string, linkedin, github, portfolio *string) error {
	const q = `
		INSERT INTO user_profiles (user_id, linkedin_url, github_url, portfolio_url, updated_at)
		VALUES ($1, NULLIF($2::text, ''), NULLIF($3::text, ''), NULLIF($4::text, ''), now())
		ON CONFLICT (user_id) DO UPDATE SET
			linkedin_url  = CASE WHEN $2::text IS NULL THEN user_profiles.linkedin_url ELSE EXCLUDED.linkedin_url END,
			github_url    = CASE WHEN $3::text IS NULL THEN user_profiles.github_url ELSE EXCLUDED.github_url END,
			portfolio_url = CASE WHEN $4::text IS NULL THEN user_profiles.portfolio_url ELSE EXCLUDED.portfolio_url END,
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

func (r *Repo) SlugExists(ctx context.Context, slug string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM user_profiles WHERE profile_slug = $1)`
	var exists bool
	if err := r.pool.QueryRow(ctx, q, slug).Scan(&exists); err != nil {
		return false, fmt.Errorf("profile: slug exists: %w", err)
	}
	return exists, nil
}

func nilOrSlice(p *[]string) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

func nilOrBytes(b []byte) interface{} {
	if len(b) == 0 {
		return nil
	}
	return b
}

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
