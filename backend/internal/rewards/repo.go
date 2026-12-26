package rewards

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/usertz"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/groups"
)

const userProfileTTL = 10 * time.Minute

type Repo struct {
	pool *pgxpool.Pool
	rdb  *redis.Client
}

func NewRepo(pool *pgxpool.Pool, rdb *redis.Client) *Repo {
	return &Repo{pool: pool, rdb: rdb}
}

func (r *Repo) AddXPAndGetTotal(ctx context.Context, req AwardXPRequest) (newTotal int, currentLevel int, awarded bool, err error) {
	tx, txErr := r.pool.Begin(ctx)
	if txErr != nil {
		return 0, 0, false, fmt.Errorf("rewards: begin tx: %w", txErr)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var courseID, refID, refType *string
	if req.CourseID != nil && *req.CourseID != "" {
		courseID = req.CourseID
	}
	if req.RefID != nil && *req.RefID != "" {
		refID = req.RefID
	}
	if req.RefType != nil && *req.RefType != "" {
		refType = req.RefType
	}
	var orgID *string
	if req.OrgID != "" {
		orgID = &req.OrgID
	}

	var refKey *string
	if req.DedupeKey != "" {
		refKey = &req.DedupeKey
	}

	tag, execErr := tx.Exec(ctx, `
		INSERT INTO xp_events
		  (user_id, org_id, course_id, xp_amount, reason, reference_id, reference_type, ref_key)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id, ref_key) WHERE ref_key IS NOT NULL DO NOTHING`,
		req.UserID, orgID, courseID, req.XP, req.Reason, refID, refType, refKey,
	)
	if execErr != nil {
		return 0, 0, false, fmt.Errorf("rewards: insert xp_event: %w", execErr)
	}
	if tag.RowsAffected() == 0 {
		return 0, 0, false, nil
	}

	if scanErr := tx.QueryRow(ctx, `
		INSERT INTO user_stats (user_id, total_xp, xp_level, xp_level_name)
		VALUES ($1, $2, 1, 'Apprentice')
		ON CONFLICT (user_id) DO UPDATE
		  SET total_xp   = user_stats.total_xp + EXCLUDED.total_xp,
		      updated_at = now()
		RETURNING total_xp, xp_level`,
		req.UserID, req.XP,
	).Scan(&newTotal, &currentLevel); scanErr != nil {
		return 0, 0, false, fmt.Errorf("rewards: upsert user_stats: %w", scanErr)
	}

	if commitErr := tx.Commit(ctx); commitErr != nil {
		return 0, 0, false, fmt.Errorf("rewards: commit: %w", commitErr)
	}
	return newTotal, currentLevel, true, nil
}

func (r *Repo) UpdateUserLevel(ctx context.Context, userID string, level UserLevel) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE user_stats SET xp_level = $2, xp_level_name = $3, updated_at = now()
		WHERE user_id = $1`,
		userID, level.Level, level.Name)
	if err != nil {
		return fmt.Errorf("rewards: update user level: %w", err)
	}
	return nil
}

func (r *Repo) UpdateDailyStreak(ctx context.Context, userID string) (int, error) {
	today, err := usertz.Today(ctx, r.pool, userID)
	if err != nil {
		return 0, fmt.Errorf("rewards: update daily streak: %w", err)
	}
	var newStreak int

	if err := r.pool.QueryRow(ctx, `
		UPDATE user_stats
		SET current_streak_days = CASE
			WHEN last_active_date >= $2::date    THEN current_streak_days
			WHEN last_active_date = $2::date - 1 THEN current_streak_days + 1
			ELSE 1
		END,
		last_active_date = GREATEST(last_active_date, $2::date),
		updated_at = now()
		WHERE user_id = $1
		RETURNING current_streak_days`,
		userID, today,
	).Scan(&newStreak); err != nil {
		return 0, fmt.Errorf("rewards: update daily streak: %w", err)
	}
	return newStreak, nil
}

func (r *Repo) GetAllDefinitions(ctx context.Context) ([]RewardDefinition, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, slug, name, description, icon, badge_tier, xp_value,
		       trigger_event, trigger_threshold, created_at
		FROM reward_definitions ORDER BY badge_tier, trigger_threshold`)
	if err != nil {
		return nil, fmt.Errorf("rewards: list definitions: %w", err)
	}
	defer rows.Close()
	return scanDefinitions(rows)
}

func (r *Repo) GetDefinitionsByEvent(ctx context.Context, event string) ([]RewardDefinition, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, slug, name, description, icon, badge_tier, xp_value,
		       trigger_event, trigger_threshold, created_at
		FROM reward_definitions WHERE trigger_event = $1`, event)
	if err != nil {
		return nil, fmt.Errorf("rewards: definitions by event: %w", err)
	}
	defer rows.Close()
	return scanDefinitions(rows)
}

func scanDefinitions(rows pgx.Rows) ([]RewardDefinition, error) {
	var defs []RewardDefinition
	for rows.Next() {
		var d RewardDefinition
		if err := rows.Scan(&d.ID, &d.Slug, &d.Name, &d.Description, &d.Icon,
			&d.BadgeTier, &d.XPValue, &d.TriggerEvent, &d.TriggerThreshold, &d.CreatedAt); err != nil {
			return nil, err
		}
		defs = append(defs, d)
	}
	return defs, rows.Err()
}

func (r *Repo) GetEarnedSlugs(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rd.slug FROM user_achievements ua
		JOIN reward_definitions rd ON rd.id = ua.reward_definition_id
		WHERE ua.user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("rewards: earned slugs: %w", err)
	}
	defer rows.Close()
	var slugs []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		slugs = append(slugs, s)
	}
	return slugs, rows.Err()
}

func (r *Repo) GrantAchievement(ctx context.Context, userID, orgID, defID string) (UserAchievement, error) {
	var ua UserAchievement
	var storedOrgID *string
	if orgID != "" {
		storedOrgID = &orgID
	}
	ua.UserID = userID
	ua.OrgID = storedOrgID
	err := r.pool.QueryRow(ctx, `
		INSERT INTO user_achievements (user_id, reward_definition_id, org_id)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING
		RETURNING id, earned_at`,
		userID, defID, storedOrgID,
	).Scan(&ua.ID, &ua.EarnedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserAchievement{}, nil
		}
		return UserAchievement{}, fmt.Errorf("rewards: grant achievement: %w", err)
	}
	return ua, nil
}

func (r *Repo) GetCountForBadgeCheck(ctx context.Context, userID, event string) (int, error) {
	var q string
	switch event {
	case "problem_solved":
		q = `SELECT (SELECT COUNT(*) FROM user_topics ut WHERE ut.user_id = $1 AND ` + topics.DoneSQL("ut") + ` AND EXISTS (SELECT 1 FROM path_items si JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = ut.user_id WHERE si.topic_key = ut.topic_key))
		          + (SELECT COUNT(DISTINCT problem_id) FROM coding_problem_submissions WHERE user_id = $1 AND status = 'accepted')`
	case "certificate_earned":
		q = `SELECT COUNT(*) FROM certificates WHERE user_id = $1 AND revoked_at IS NULL`
	case "course_completed":
		q = `SELECT COALESCE(MAX(courses_completed), 0) FROM user_stats WHERE user_id = $1`
	case EventEarlyBird:
		q = `SELECT COUNT(*) FROM xp_events xe
		       LEFT JOIN user_profiles up ON up.user_id = xe.user_id
		      WHERE xe.user_id = $1 AND xe.reason = 'module_completed'
		        AND EXTRACT(HOUR FROM xe.created_at AT TIME ZONE COALESCE(
		              (SELECT name FROM pg_timezone_names WHERE name = up.timezone), 'UTC')) < 8`
	case "streak_milestone":
		q = `SELECT COALESCE(MAX(current_streak_days), 0) FROM user_stats WHERE user_id = $1`
	case "quiz_perfect", "quiz_passed":
		var count int
		err := r.pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM xp_events WHERE user_id = $1 AND reason = $2`,
			userID, event).Scan(&count)
		return count, err
	default:
		return 0, nil
	}
	var count int
	if err := r.pool.QueryRow(ctx, q, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("rewards: badge count %s: %w", event, err)
	}
	return count, nil
}

func (r *Repo) CheckAndGrantBadges(ctx context.Context, userID, orgID, event string) ([]UserAchievement, error) {
	defs, err := r.GetDefinitionsByEvent(ctx, event)
	if err != nil || len(defs) == 0 {
		return nil, err
	}
	count, err := r.GetCountForBadgeCheck(ctx, userID, event)
	if err != nil {
		return nil, err
	}
	return r.grantReached(ctx, userID, orgID, defs, count)
}

func (r *Repo) GrantEventBadges(ctx context.Context, userID, orgID, event string) ([]UserAchievement, error) {
	defs, err := r.GetDefinitionsByEvent(ctx, event)
	if err != nil || len(defs) == 0 {
		return nil, err
	}
	return r.grantReached(ctx, userID, orgID, defs, 1)
}

func (r *Repo) grantReached(ctx context.Context, userID, orgID string, defs []RewardDefinition, count int) ([]UserAchievement, error) {
	earned, err := r.GetEarnedSlugs(ctx, userID)
	if err != nil {
		return nil, err
	}
	earnedSet := make(map[string]bool, len(earned))
	for _, s := range earned {
		earnedSet[s] = true
	}

	var newBadges []UserAchievement
	for _, def := range defs {
		if earnedSet[def.Slug] || count < def.TriggerThreshold {
			continue
		}
		ua, grantErr := r.GrantAchievement(ctx, userID, orgID, def.ID)
		if grantErr != nil {
			slog.Error("rewards: grant badge", "slug", def.Slug, "user", userID, "err", grantErr)
			continue
		}
		if ua.ID == "" {
			continue
		}
		ua.Definition = def
		newBadges = append(newBadges, ua)
	}
	return newBadges, nil
}

func (r *Repo) CheckAndGrantLevelBadges(ctx context.Context, userID, orgID string, level int) ([]UserAchievement, error) {
	defs, err := r.GetDefinitionsByEvent(ctx, "level_reached")
	if err != nil || len(defs) == 0 {
		return nil, err
	}
	earned, err := r.GetEarnedSlugs(ctx, userID)
	if err != nil {
		return nil, err
	}
	earnedSet := make(map[string]bool, len(earned))
	for _, s := range earned {
		earnedSet[s] = true
	}

	var newBadges []UserAchievement
	for _, def := range defs {
		if earnedSet[def.Slug] || level < def.TriggerThreshold {
			continue
		}
		ua, grantErr := r.GrantAchievement(ctx, userID, orgID, def.ID)
		if grantErr != nil || ua.ID == "" {
			continue
		}
		ua.Definition = def
		newBadges = append(newBadges, ua)
	}
	return newBadges, nil
}

func (r *Repo) GetUserRewardProfile(ctx context.Context, userID string) (UserRewardProfile, error) {
	var profile UserRewardProfile
	var totalXP, level int
	var levelName string

	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(total_xp, 0), COALESCE(xp_level, 1), COALESCE(xp_level_name, 'Apprentice')
		FROM user_stats WHERE user_id = $1`, userID).Scan(&totalXP, &level, &levelName)
	if err != nil && err != pgx.ErrNoRows {
		return profile, fmt.Errorf("rewards: get user stats: %w", err)
	}
	profile.TotalXP = totalXP
	profile.Level = ComputeLevel(totalXP)

	rows, err := r.pool.Query(ctx, `
		SELECT ua.id, ua.user_id, ua.org_id, ua.earned_at,
		       rd.id, rd.slug, rd.name, rd.description, rd.icon,
		       rd.badge_tier, rd.xp_value, rd.trigger_event, rd.trigger_threshold, rd.created_at
		FROM user_achievements ua
		JOIN reward_definitions rd ON rd.id = ua.reward_definition_id
		WHERE ua.user_id = $1
		ORDER BY ua.earned_at DESC`, userID)
	if err != nil {
		return profile, fmt.Errorf("rewards: list achievements: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var ua UserAchievement
		if err := rows.Scan(
			&ua.ID, &ua.UserID, &ua.OrgID, &ua.EarnedAt,
			&ua.Definition.ID, &ua.Definition.Slug, &ua.Definition.Name, &ua.Definition.Description,
			&ua.Definition.Icon, &ua.Definition.BadgeTier, &ua.Definition.XPValue,
			&ua.Definition.TriggerEvent, &ua.Definition.TriggerThreshold, &ua.Definition.CreatedAt,
		); err != nil {
			return profile, err
		}
		profile.Achievements = append(profile.Achievements, ua)
	}
	if err := rows.Err(); err != nil {
		return profile, err
	}
	if profile.Achievements == nil {
		profile.Achievements = []UserAchievement{}
	}

	xpRows, err := r.pool.Query(ctx, `
		SELECT id, xp_amount, reason, reference_id::text, reference_type, created_at
		FROM xp_events WHERE user_id = $1
		ORDER BY created_at DESC LIMIT 20`, userID)
	if err != nil {
		return profile, fmt.Errorf("rewards: list xp events: %w", err)
	}
	defer xpRows.Close()
	for xpRows.Next() {
		var e XPEvent
		if err := xpRows.Scan(&e.ID, &e.XPAmount, &e.Reason, &e.ReferenceID, &e.ReferenceType, &e.CreatedAt); err != nil {
			return profile, err
		}
		profile.RecentXP = append(profile.RecentXP, e)
	}
	if profile.RecentXP == nil {
		profile.RecentXP = []XPEvent{}
	}

	return profile, xpRows.Err()
}

func (r *Repo) IncrementSortedSets(ctx context.Context, req AwardXPRequest, xp int) error {
	pipe := r.rdb.Pipeline()

	pipe.ZIncrBy(ctx, "leaderboard:global", float64(xp), req.UserID)

	if req.OrgID != "" {
		pipe.ZIncrBy(ctx, "leaderboard:org:"+req.OrgID, float64(xp), req.UserID)

		switch req.Reason {
		case "problem_solved":
			pipe.ZIncrBy(ctx, "leaderboard:feature:org:"+req.OrgID+":problems", float64(xp), req.UserID)
		case "quiz_passed", "quiz_perfect":
			pipe.ZIncrBy(ctx, "leaderboard:feature:org:"+req.OrgID+":quizzes", float64(xp), req.UserID)
		}
	}
	if req.CourseID != nil && *req.CourseID != "" {
		pipe.ZIncrBy(ctx, "leaderboard:course:"+*req.CourseID, float64(xp), req.UserID)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("rewards: increment sorted sets: %w", err)
	}
	return nil
}

func (r *Repo) GetLeaderboard(ctx context.Context, key string, limit, offset int) ([]LeaderboardEntry, error) {
	start := int64(offset)
	stop := int64(offset + limit - 1)

	zs, err := r.rdb.ZRevRangeWithScores(ctx, key, start, stop).Result()
	if err == redis.Nil || len(zs) == 0 {
		return r.leaderboardFromDB(ctx, key, limit, offset)
	}
	if err != nil {
		return nil, fmt.Errorf("rewards: zrevrange: %w", err)
	}

	entries := make([]LeaderboardEntry, 0, len(zs))
	for i, z := range zs {
		userID := z.Member.(string)
		entry := LeaderboardEntry{
			Rank:    offset + i + 1,
			UserID:  userID,
			TotalXP: int(z.Score),
		}

		profile, cacheErr := r.getUserProfileCache(ctx, userID)
		if cacheErr != nil || profile == nil {
			profile, cacheErr = r.fetchAndCacheUserProfile(ctx, userID)
			if cacheErr != nil {
				entry.Name = "Unknown"
			}
		}
		if profile != nil {
			entry.Name = profile.Name
			entry.AvatarURL = profile.AvatarURL
			entry.Level = profile.Level
			entry.LevelName = profile.LevelName
		}
		entries = append(entries, entry)
	}
	return shareTiedRanks(entries), nil
}

type cachedUserProfile struct {
	Name      string
	AvatarURL *string
	Level     int
	LevelName string
}

func (r *Repo) getUserProfileCache(ctx context.Context, userID string) (*cachedUserProfile, error) {
	m, err := r.rdb.HGetAll(ctx, "user_lb_profile:"+userID).Result()
	if err != nil || len(m) == 0 {
		return nil, nil
	}
	p := &cachedUserProfile{Name: m["name"], LevelName: m["level_name"]}
	if v, ok := m["avatar_url"]; ok && v != "" {
		p.AvatarURL = &v
	}
	if v, ok := m["level"]; ok {
		p.Level, _ = strconv.Atoi(v)
	}
	return p, nil
}

func (r *Repo) fetchAndCacheUserProfile(ctx context.Context, userID string) (*cachedUserProfile, error) {
	var name string
	var avatarURL *string
	var totalXP, level int
	var levelName string

	err := r.pool.QueryRow(ctx, `
		SELECT u.name, u.avatar_url,
		       COALESCE(us.total_xp, 0), COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
		FROM users u
		LEFT JOIN user_stats us ON us.user_id = u.id
		WHERE u.id = $1`, userID).Scan(&name, &avatarURL, &totalXP, &level, &levelName)
	if err != nil {
		return nil, fmt.Errorf("rewards: fetch user profile: %w", err)
	}

	p := &cachedUserProfile{Name: name, AvatarURL: avatarURL, Level: level, LevelName: levelName}
	r.SetUserProfileCache(ctx, userID, name, avatarURL, level, levelName)
	return p, nil
}

func (r *Repo) SetUserProfileCache(ctx context.Context, userID, name string, avatarURL *string, level int, levelName string) {
	key := "user_lb_profile:" + userID
	avatarStr := ""
	if avatarURL != nil {
		avatarStr = *avatarURL
	}
	pipe := r.rdb.Pipeline()
	pipe.HSet(ctx, key,
		"name", name,
		"avatar_url", avatarStr,
		"level", strconv.Itoa(level),
		"level_name", levelName,
	)
	pipe.Expire(ctx, key, userProfileTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		slog.Error("rewards: set user profile cache", "user", userID, "err", err)
	}
}

func (r *Repo) GetUserRank(ctx context.Context, key, userID string) (rank int64, xp float64, err error) {
	rank, err = r.rdb.ZRevRank(ctx, key, userID).Result()
	if err == redis.Nil {
		if scope, scopeID, _ := parseLBKey(key); scope == "group" {
			return r.groupUserRankFromDB(ctx, scopeID, userID)
		}
		return -1, 0, nil
	}
	if err != nil {
		return -1, 0, fmt.Errorf("rewards: zrevrank: %w", err)
	}
	xp, err = r.rdb.ZScore(ctx, key, userID).Result()
	if err != nil {
		xp = 0
	}
	above, err := r.rdb.ZCount(ctx, key, "("+strconv.FormatFloat(xp, 'f', -1, 64), "+inf").Result()
	if err != nil {
		return -1, 0, fmt.Errorf("rewards: zcount: %w", err)
	}
	return above, xp, nil
}

func shareTiedRanks(entries []LeaderboardEntry) []LeaderboardEntry {
	for i := 1; i < len(entries); i++ {
		if entries[i].TotalXP == entries[i-1].TotalXP {
			entries[i].Rank = entries[i-1].Rank
		}
	}
	return entries
}

func (r *Repo) groupUserRankFromDB(ctx context.Context, groupID, userID string) (rank int64, xp float64, err error) {
	var rnk int64
	var total int
	err = r.pool.QueryRow(ctx, `
		WITH RECURSIVE `+groups.SubtreeCTE("sub", "$1")+`,
		totals AS (
			SELECT u.id AS user_id, COALESCE(us.total_xp, 0) AS total_xp
			FROM users u
			LEFT JOIN user_stats us ON us.user_id = u.id
			WHERE u.id::text IN (`+groupStudentIDsSQL+`)
		),
		ranked AS (
			SELECT user_id, total_xp, RANK() OVER (ORDER BY total_xp DESC) - 1 AS rnk
			FROM totals
		)
		SELECT rnk, total_xp FROM ranked WHERE user_id = $2`,
		groupID, userID,
	).Scan(&rnk, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		return -1, 0, nil
	}
	if err != nil {
		return -1, 0, fmt.Errorf("rewards: group user rank: %w", err)
	}
	return rnk, float64(total), nil
}

const groupStudentIDsSQL = `SELECT gm.user_id::text FROM group_members gm
			JOIN sub ON gm.group_id = sub.id
			JOIN groups sg ON sg.id = sub.id AND sg.status = 'active'
			WHERE gm.role = 'student'`

func (r *Repo) leaderboardFromDB(ctx context.Context, key string, limit, offset int) ([]LeaderboardEntry, error) {
	scope, scopeID, featureType := parseLBKey(key)
	var query string
	var args []any

	switch scope {
	case "global":
		query = `
			SELECT u.id, u.name, u.avatar_url,
			       COALESCE(us.total_xp, 0), COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
			FROM users u
			LEFT JOIN user_stats us ON us.user_id = u.id
			WHERE COALESCE(us.total_xp, 0) > 0
			ORDER BY us.total_xp DESC NULLS LAST
			LIMIT $1 OFFSET $2`
		args = []any{limit, offset}
	case "org":
		query = `
			SELECT u.id, u.name, u.avatar_url,
			       COALESCE(us.total_xp, 0), COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
			FROM org_members om
			JOIN users u ON u.id = om.user_id
			LEFT JOIN user_stats us ON us.user_id = u.id
			WHERE om.org_id = $1 AND om.status = 'active'
			ORDER BY us.total_xp DESC NULLS LAST
			LIMIT $2 OFFSET $3`
		args = []any{scopeID, limit, offset}
	case "group":

		query = `
			WITH RECURSIVE ` + groups.SubtreeCTE("sub", "$1") + `
			SELECT u.id, u.name, u.avatar_url,
			       COALESCE(us.total_xp, 0),
			       COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
			FROM users u
			LEFT JOIN user_stats us ON us.user_id = u.id
			WHERE u.id::text IN (` + groupStudentIDsSQL + `)
			ORDER BY COALESCE(us.total_xp, 0) DESC, u.id
			LIMIT $2 OFFSET $3`
		args = []any{scopeID, limit, offset}
	case "course":
		query = `
			SELECT u.id, u.name, u.avatar_url,
			       COALESCE(SUM(xe.xp_amount), 0)::int AS total_xp,
			       COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
			FROM enrollments e
			JOIN users u ON u.id = e.user_id
			LEFT JOIN xp_events xe ON xe.user_id = u.id AND xe.course_id = e.course_id
			LEFT JOIN user_stats us ON us.user_id = u.id
			WHERE e.course_id = $1
			GROUP BY u.id, u.name, u.avatar_url, us.xp_level, us.xp_level_name
			ORDER BY total_xp DESC
			LIMIT $2 OFFSET $3`
		args = []any{scopeID, limit, offset}
	case "feature":
		switch featureType {
		case "problems":
			query = `
				SELECT u.id, u.name, u.avatar_url,
				       COALESCE(SUM(xe.xp_amount), 0)::int AS total_xp,
				       COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
				FROM xp_events xe
				JOIN users u ON u.id = xe.user_id
				LEFT JOIN user_stats us ON us.user_id = u.id
				WHERE xe.org_id = $1 AND xe.reason = 'problem_solved'
				GROUP BY u.id, u.name, u.avatar_url, us.xp_level, us.xp_level_name
				ORDER BY total_xp DESC
				LIMIT $2 OFFSET $3`
			args = []any{scopeID, limit, offset}
		case "quizzes":

			query = `
				SELECT u.id, u.name, u.avatar_url,
				       COALESCE(SUM(xe.xp_amount), 0)::int AS total_xp,
				       COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
				FROM xp_events xe
				JOIN users u ON u.id = xe.user_id
				LEFT JOIN user_stats us ON us.user_id = u.id
				WHERE xe.org_id = $1 AND xe.reason IN ('quiz_passed', 'quiz_perfect')
				GROUP BY u.id, u.name, u.avatar_url, us.xp_level, us.xp_level_name
				ORDER BY total_xp DESC
				LIMIT $2 OFFSET $3`
			args = []any{scopeID, limit, offset}
		default:
			return []LeaderboardEntry{}, nil
		}
	default:
		return []LeaderboardEntry{}, nil
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("rewards: leaderboard db fallback: %w", err)
	}
	defer rows.Close()

	var entries []LeaderboardEntry
	rank := offset + 1
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(&e.UserID, &e.Name, &e.AvatarURL, &e.TotalXP, &e.Level, &e.LevelName); err != nil {
			return nil, err
		}
		e.Rank = rank
		rank++
		entries = append(entries, e)
	}
	if entries == nil {
		entries = []LeaderboardEntry{}
	}
	return shareTiedRanks(entries), rows.Err()
}

const warmupPageSize = 500

func (r *Repo) WarmLeaderboards(ctx context.Context) {
	slog.Info("rewards: warming leaderboards")

	if err := r.rebuildGlobal(ctx); err != nil {
		slog.Error("rewards: warm global leaderboard", "err", err)
	}

	afterID := ""
	for {
		select {
		case <-ctx.Done():
			slog.Warn("rewards: warm-up cancelled", "err", ctx.Err())
			return
		default:
		}
		orgIDs, err := r.listActiveOrgIDs(ctx, afterID, warmupPageSize)
		if err != nil {
			slog.Error("rewards: warm org leaderboards: list orgs", "err", err)
			return
		}
		for _, id := range orgIDs {
			if err := r.rebuildScope(ctx, "leaderboard:org:"+id, "org", id, ""); err != nil {
				slog.Error("rewards: warm org leaderboard", "org", id, "err", err)
			}
			if err := r.rebuildFeatureBoard(ctx, id, "problems", "problem_solved"); err != nil {
				slog.Error("rewards: warm problems leaderboard", "org", id, "err", err)
			}
			if err := r.rebuildFeatureBoard(ctx, id, "quizzes", "quiz_passed", "quiz_perfect"); err != nil {
				slog.Error("rewards: warm quizzes leaderboard", "org", id, "err", err)
			}
		}
		if len(orgIDs) < warmupPageSize {
			break
		}
		afterID = orgIDs[len(orgIDs)-1]
	}

	slog.Info("rewards: leaderboard warm-up complete")
}

func (r *Repo) rebuildGlobal(ctx context.Context) error {
	rows, err := r.pool.Query(ctx, `SELECT user_id, total_xp FROM user_stats WHERE total_xp > 0`)
	if err != nil {
		return fmt.Errorf("rewards: rebuild global board: %w", err)
	}
	return r.replaceBoard(ctx, "leaderboard:global", rows)
}

func (r *Repo) rebuildScope(ctx context.Context, key, scope, scopeID, _ string) error {
	var col string
	switch scope {
	case "org":
		col = "org_id"
	case "course":
		col = "course_id"
	default:
		return nil
	}
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT user_id, SUM(xp_amount)::int FROM xp_events WHERE %s = $1 GROUP BY user_id`, col), scopeID)
	if err != nil {
		return fmt.Errorf("rewards: rebuild board %s: %w", key, err)
	}
	return r.replaceBoard(ctx, key, rows)
}

func (r *Repo) replaceBoard(ctx context.Context, key string, rows pgx.Rows) error {
	defer rows.Close()
	members := []redis.Z{}
	for rows.Next() {
		var userID string
		var xp int
		if err := rows.Scan(&userID, &xp); err != nil {
			return fmt.Errorf("rewards: scan board %s: %w", key, err)
		}
		members = append(members, redis.Z{Score: float64(xp), Member: userID})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("rewards: read board %s: %w", key, err)
	}
	if _, err := r.rdb.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Del(ctx, key)
		if len(members) > 0 {
			pipe.ZAdd(ctx, key, members...)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("rewards: replace board %s: %w", key, err)
	}
	return nil
}

func (r *Repo) listActiveOrgIDs(ctx context.Context, afterID string, limit int) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM organizations WHERE status = 'active' AND id::text > $1 ORDER BY id::text LIMIT $2`, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *Repo) rebuildFeatureBoard(ctx context.Context, orgID, featureType string, reasons ...string) error {
	key := "leaderboard:feature:org:" + orgID + ":" + featureType
	placeholders := make([]string, len(reasons))
	args := make([]any, len(reasons)+1)
	args[0] = orgID
	for i, reason := range reasons {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args[i+1] = reason
	}
	inClause := "(" + joinStrings(placeholders, ",") + ")"
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT user_id, SUM(xp_amount)::int FROM xp_events
		WHERE org_id = $1 AND reason IN %s
		GROUP BY user_id`, inClause), args...)
	if err != nil {
		return fmt.Errorf("rewards: rebuild feature board %s: %w", key, err)
	}
	return r.replaceBoard(ctx, key, rows)
}

func joinStrings(ss []string, sep string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

func parseLBKey(key string) (scope, scopeID, featureType string) {
	const (
		pfxGlobal  = "leaderboard:global"
		pfxOrg     = "leaderboard:org:"
		pfxGroup   = "leaderboard:group:"
		pfxCourse  = "leaderboard:course:"
		pfxFeature = "leaderboard:feature:org:"
	)
	switch {
	case key == pfxGlobal:
		return "global", "", ""
	case len(key) > len(pfxOrg) && key[:len(pfxOrg)] == pfxOrg:
		return "org", key[len(pfxOrg):], ""
	case len(key) > len(pfxGroup) && key[:len(pfxGroup)] == pfxGroup:
		return "group", key[len(pfxGroup):], ""
	case len(key) > len(pfxCourse) && key[:len(pfxCourse)] == pfxCourse:
		return "course", key[len(pfxCourse):], ""
	case len(key) > len(pfxFeature) && key[:len(pfxFeature)] == pfxFeature:
		rest := key[len(pfxFeature):]
		for i := len(rest) - 1; i >= 0; i-- {
			if rest[i] == ':' {
				return "feature", rest[:i], rest[i+1:]
			}
		}
	}
	return "", "", ""
}

var scopeOwnerSQL = map[string]string{
	"group":  "SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1::uuid AND org_id = $2::uuid AND status = 'active')",
	"course": "SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1::uuid AND org_id = $2::uuid)",
}

func (r *Repo) ScopeInOrg(ctx context.Context, scope, scopeID, orgID string) (bool, error) {
	q, ok := scopeOwnerSQL[scope]
	if !ok {
		return true, nil
	}
	var owned bool
	err := r.pool.QueryRow(ctx, q, scopeID, orgID).Scan(&owned)
	if err != nil {
		return false, fmt.Errorf("rewards: scope owner check: %w", err)
	}
	return owned, nil
}

const periodRankedSQL = `
	WITH totals AS (
		SELECT xe.user_id, SUM(xe.xp_amount)::int AS xp
		FROM xp_events xe
		WHERE xe.created_at >= $1 AND ($2 = '' OR xe.org_id::text = $2)
		GROUP BY xe.user_id
		HAVING SUM(xe.xp_amount) > 0
	)`

func (r *Repo) PeriodLeaderboard(ctx context.Context, orgID string, since time.Time, limit, offset int) ([]LeaderboardEntry, error) {
	rows, err := r.pool.Query(ctx, periodRankedSQL+`
		SELECT u.id, u.name, u.avatar_url, t.xp,
		       COALESCE(us.xp_level, 1), COALESCE(us.xp_level_name, 'Apprentice')
		FROM totals t
		JOIN users u ON u.id = t.user_id
		LEFT JOIN user_stats us ON us.user_id = u.id
		ORDER BY t.xp DESC, u.id
		LIMIT $3 OFFSET $4`, since, orgID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("rewards: period leaderboard: %w", err)
	}
	defer rows.Close()
	entries := []LeaderboardEntry{}
	for rank := offset + 1; rows.Next(); rank++ {
		var e LeaderboardEntry
		if err := rows.Scan(&e.UserID, &e.Name, &e.AvatarURL, &e.TotalXP, &e.Level, &e.LevelName); err != nil {
			return nil, fmt.Errorf("rewards: period leaderboard scan: %w", err)
		}
		e.Rank = rank
		entries = append(entries, e)
	}
	return shareTiedRanks(entries), rows.Err()
}

func (r *Repo) PeriodUserRank(ctx context.Context, orgID string, since time.Time, userID string) (rank int64, xp float64, err error) {
	var mine int
	err = r.pool.QueryRow(ctx, periodRankedSQL+`
		SELECT COALESCE((SELECT xp FROM totals WHERE user_id::text = $3), 0)`, since, orgID, userID).Scan(&mine)
	if err != nil {
		return -1, 0, fmt.Errorf("rewards: period rank xp: %w", err)
	}
	if mine == 0 {
		return -1, 0, nil
	}
	var ahead int64
	err = r.pool.QueryRow(ctx, periodRankedSQL+`
		SELECT COUNT(*) FROM totals WHERE xp > $3`, since, orgID, mine).Scan(&ahead)
	if err != nil {
		return -1, 0, fmt.Errorf("rewards: period rank: %w", err)
	}
	return ahead + 1, float64(mine), nil
}

func (r *Repo) namedLearners(ctx context.Context, userIDs []string) (map[string]namedLearner, error) {
	named := map[string]namedLearner{}
	if len(userIDs) == 0 {
		return named, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT u.id::text, COALESCE(NULLIF(p.display_name, ''), u.name),
		       CASE WHEN p.public_enabled THEN COALESCE(p.profile_slug, '') ELSE '' END
		FROM user_profiles p
		JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ANY($1::uuid[]) AND p.ui_prefs->>'leaderboard_name' = 'on'`, userIDs)
	if err != nil {
		return nil, fmt.Errorf("rewards: named learners: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n namedLearner
		if err := rows.Scan(&id, &n.Name, &n.Slug); err != nil {
			return nil, fmt.Errorf("rewards: named learners scan: %w", err)
		}
		named[id] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rewards: named learners rows: %w", err)
	}
	return named, nil
}
