package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/rewards"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/usertz"
)

type Repo struct {
	pool    *pgxpool.Pool
	rewards *rewards.Service
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) WithRewards(svc *rewards.Service) *Repo {
	r.rewards = svc
	return r
}

func (r *Repo) awardSolves(ctx context.Context, userID string, topicTags []string) {
	if r.rewards == nil {
		return
	}
	// Only curated (system path) topics earn XP: a user-made topic or notebook concept would let one farm it.
	var curated []string
	if err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(array_agg(DISTINCT pi.topic_tag), '{}') FROM path_items pi
		   JOIN paths p ON p.id = pi.path_id AND p.is_system AND p.deleted_at IS NULL
		  WHERE pi.topic_tag = ANY($1)`, topicTags).Scan(&curated); err != nil {
		slog.Error("paths: filter curated solves for XP", "error", err)
		return
	}
	refType := "path_problem"
	for _, tag := range curated {
		r.rewards.AwardXP(ctx, rewards.AwardXPRequest{
			UserID:    userID,
			Reason:    "problem_solved",
			RefType:   &refType,
			XP:        rewards.XPProblemSolved,
			DedupeKey: "path:" + tag,
		})
	}
}

var (
	ErrNotFound = errors.New("paths: not found")

	ErrGeneratedPath = errors.New("paths: not available for generated paths")

	ErrNotReady = errors.New("paths: path is not ready")
)

const pathColumnsTpl = `{a}id, {a}name, {a}slug, {a}description, {a}category, {a}is_system, {a}created_by, {a}created_at, {a}updated_at,
	COALESCE({a}source_path_ids, '{}'), {a}org_id, {a}is_public, {a}mode, {a}status, {a}goal_description,
	{a}target_role, {a}skill_level, {a}timeframe_weeks, {a}focus_areas, {a}generation_error, {a}generated_at, {a}group_meta, {a}icon,
	COALESCE({a}duration_days, {a}timeframe_weeks * 7)`

var (
	pathColumns  = strings.ReplaceAll(pathColumnsTpl, "{a}", "")
	pathColumnsS = strings.ReplaceAll(pathColumnsTpl, "{a}", "s.")
)

func (s *Path) dest() []any {
	return []any{&s.ID, &s.Name, &s.Slug, &s.Description, &s.Category, &s.IsSystem, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
		&s.SourcePathIDs, &s.OrgID, &s.IsPublic, &s.Mode, &s.Status, &s.GoalDescription,
		&s.TargetRole, &s.SkillLevel, &s.TimeframeWeeks, &s.FocusAreas, &s.GenerationError, &s.GeneratedAt, &s.GroupMeta, &s.Icon, &s.DurationDays}
}

func (s *Path) normalize() {
	if s.FocusAreas == nil {
		s.FocusAreas = []string{}
	}
	if s.GroupMeta == nil {
		s.GroupMeta = map[string]GroupMeta{}
	}
}

func scanPath(row pgx.Row) (Path, error) {
	var s Path
	if err := row.Scan(s.dest()...); err != nil {
		return s, err
	}
	s.normalize()
	return s, nil
}

const itemColumnsTpl = `{a}id, {a}path_id, {a}title, {a}topic_tag, {a}category, {a}difficulty, {a}external_url, {a}order_index, {a}created_at,
	{a}group_path, {a}description, {a}item_type, {a}resource_type, {a}resource_id::text, {a}estimated_minutes,
	{a}day_offset, {a}cue_text`

var (
	itemColumns  = strings.ReplaceAll(itemColumnsTpl, "{a}", "")
	itemColumnsS = strings.ReplaceAll(itemColumnsTpl, "{a}", "si.")
)

func (it *PathItem) dest() []any {
	return []any{&it.ID, &it.PathID, &it.Title, &it.TopicTag, &it.Category, &it.Difficulty, &it.ExternalURL, &it.OrderIndex, &it.CreatedAt,
		&it.GroupPath, &it.Description, &it.ItemType, &it.ResourceType, &it.ResourceID, &it.EstimatedMinutes,
		&it.DayOffset, &it.CueText}
}

func (it *PathItem) normalize() {
	if it.GroupPath == nil {
		it.GroupPath = []string{}
	}
}

func scanItem(row pgx.Row) (PathItem, error) {
	var it PathItem
	if err := row.Scan(it.dest()...); err != nil {
		return it, err
	}
	it.normalize()
	return it, nil
}

func (r *Repo) ListPublicPaths(ctx context.Context) ([]Path, error) {
	return r.listSystemPaths(ctx, "s.is_system = true")
}

func (r *Repo) ListAnonymousPaths(ctx context.Context) ([]Path, error) {
	return r.listSystemPaths(ctx, "s.is_system = true AND "+publicPathSQL)
}

func (r *Repo) listSystemPaths(ctx context.Context, where string) ([]Path, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+pathColumnsS+`,
		        COUNT(si.id),
		        COALESCE(array_agg(DISTINCT si.category) FILTER (WHERE si.category IS NOT NULL), '{}')
		 FROM paths s
		 LEFT JOIN path_items si ON si.path_id = s.id
		 WHERE `+where+`
		 GROUP BY s.id
		 ORDER BY s.name`)
	if err != nil {
		return nil, fmt.Errorf("paths: list public paths: %w", err)
	}
	defer rows.Close()

	out := []Path{}
	for rows.Next() {
		var s Path
		if err := rows.Scan(append(s.dest(), &s.ItemCount, &s.Topics)...); err != nil {
			return nil, fmt.Errorf("paths: scan public path: %w", err)
		}
		s.normalize()
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) GetPathBySlug(ctx context.Context, slug string) (Path, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+pathColumns+` FROM paths WHERE slug = $1 AND deleted_at IS NULL`, slug)
	s, err := scanPath(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, ErrNotFound
		}
		return Path{}, fmt.Errorf("paths: get path by slug: %w", err)
	}
	return s, nil
}

func (r *Repo) GetPath(ctx context.Context, id, userID string) (Path, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+pathColumns+` FROM paths WHERE id = $1 AND deleted_at IS NULL`, id)
	s, err := scanPath(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, ErrNotFound
		}
		return Path{}, fmt.Errorf("paths: get path: %w", err)
	}
	if err := r.fillProgress(ctx, &s, userID); err != nil {
		return Path{}, err
	}
	return s, nil
}

const (
	doneOnSheetSQL = `(COALESCE(upp.status IN ('done', 'revisit'), false) AND pia.topic_tag IS NOT NULL)`

	solvedElsewhereSQL = `(COALESCE(upp.status IN ('done', 'revisit'), false) AND pia.topic_tag IS NULL)`
)

func ackJoinSQL(userArg string) string {
	return `LEFT JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = ` + userArg
}

func (r *Repo) fillProgress(ctx context.Context, s *Path, userID string) error {
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(si.id), COUNT(*) FILTER (WHERE upp.status = 'done' AND `+doneOnSheetSQL+`)
		   FROM path_items si
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		   `+ackJoinSQL("$2")+`
		  WHERE si.path_id = $1`, s.ID, nullable(userID)).Scan(&s.ItemCount, &s.SolvedCount)
	if err != nil {
		return fmt.Errorf("paths: count progress: %w", err)
	}
	if userID != "" {
		if s.RemindTime, err = r.RemindTime(ctx, userID, s.ID); err != nil {
			return err
		}
		if err = r.fillDay(ctx, s, userID); err != nil {
			return err
		}
	}
	s.applyPace(time.Now())
	return nil
}

func (r *Repo) SetStartedOn(ctx context.Context, userID, pathID, date string) error {
	now, err := userNow(ctx, r.pool, userID)
	if err != nil {
		return err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: set start date: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := restartTx(ctx, tx, userID, pathID, now, date); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: set start date: commit: %w", err)
	}
	return nil
}

func localToday(ctx context.Context, q usertz.Querier, userID string) (string, error) {
	loc, err := usertz.Location(ctx, q, userID)
	if err != nil {
		return "", fmt.Errorf("paths: local date: %w", err)
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

const publicPathSQL = `(s.is_public AND s.status IN ('active', 'completed') AND s.deleted_at IS NULL)`

const canViewSQL = `(s.deleted_at IS NULL AND (s.is_system = true
		OR EXISTS(SELECT 1 FROM user_paths us WHERE us.user_id = $%[1]d AND us.path_id = s.id)
		OR ` + publicPathSQL + `
		OR EXISTS(SELECT 1 FROM org_members a JOIN org_members b ON b.org_id = a.org_id
		          WHERE a.user_id = $%[1]d AND a.status = 'active'
		            AND b.user_id = s.created_by AND b.status = 'active')))`

func (r *Repo) GetPathPreview(ctx context.Context, userID, slug string) (PathPreview, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+pathColumnsS+`,
		        COUNT(si.id),
		        EXISTS(SELECT 1 FROM user_paths WHERE user_id = $2 AND path_id = s.id)
		 FROM paths s
		 LEFT JOIN path_items si ON si.path_id = s.id
		 WHERE s.slug = $1 AND `+fmt.Sprintf(canViewSQL, 2)+`
		 GROUP BY s.id`, slug, userID)

	var p PathPreview
	err := row.Scan(append(p.dest(), &p.ItemCount, &p.IsSubscribed)...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathPreview{}, ErrNotFound
		}
		return PathPreview{}, fmt.Errorf("paths: get path preview: %w", err)
	}
	p.normalize()
	return p, nil
}

func (r *Repo) UpdatePath(ctx context.Context, pathID string, req UpdatePathRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: update path: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var status string
	var ownerID *string
	var groupMeta map[string]GroupMeta
	err = tx.QueryRow(ctx,
		`SELECT status, created_by::text, group_meta FROM paths WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, pathID,
	).Scan(&status, &ownerID, &groupMeta)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, ErrNotFound
		}
		return Path{}, fmt.Errorf("paths: update path: lock: %w", err)
	}
	if req.Status != nil && status != StatusActive && status != StatusCompleted && status != StatusArchived {
		return Path{}, ErrNotReady
	}

	var newMeta map[string]GroupMeta
	if len(req.GroupIcons) > 0 {
		newMeta = mergeGroupIcons(groupMeta, req.GroupIcons)
	}

	row := tx.QueryRow(ctx,
		`UPDATE paths
		 SET name        = COALESCE($2, name),
		     description = COALESCE($3, description),
		     is_public   = COALESCE($4, is_public),
		     status      = COALESCE($5, status),
		     icon        = CASE WHEN $6::text IS NULL THEN icon ELSE NULLIF($6, '') END,
		     duration_days = CASE WHEN $8::int IS NULL THEN duration_days ELSE NULLIF($8, 0) END,
		     group_meta  = COALESCE($7, group_meta),
		     target_role = CASE WHEN $9::text IS NULL THEN target_role ELSE NULLIF($9, '') END,
		     skill_level = CASE WHEN $10::text IS NULL THEN skill_level ELSE NULLIF($10, '') END,
		     updated_at  = now()
		 WHERE id = $1
		 RETURNING `+pathColumns,
		pathID, req.Name, req.Description, req.IsPublic, req.Status, req.Icon, newMeta, req.DurationDays, req.TargetRole, req.SkillLevel,
	)
	s, err := scanPath(row)
	if err != nil {
		return Path{}, fmt.Errorf("paths: update path: %w", err)
	}
	if req.Status != nil && *req.Status == StatusActive && ownerID != nil {
		if err := syncPathStatus(ctx, tx, *ownerID, `si.path_id = $2`, pathID); err != nil {
			return Path{}, err
		}
		if err := tx.QueryRow(ctx, `SELECT status FROM paths WHERE id = $1`, pathID).Scan(&s.Status); err != nil {
			return Path{}, fmt.Errorf("paths: update path: reload status: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: update path: commit: %w", err)
	}
	return s, nil
}

func (r *Repo) DeletePath(ctx context.Context, pathID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE paths SET deleted_at = now(), updated_at = now(), is_public = false
		  WHERE id = $1 AND is_system = false AND deleted_at IS NULL`, pathID)
	if err != nil {
		return fmt.Errorf("paths: delete path: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type PathSnapshot struct {
	Path      json.RawMessage `json:"path"`
	Items     json.RawMessage `json:"items"`
	UserPaths json.RawMessage `json:"user_paths"`
}

func (r *Repo) SnapshotPath(ctx context.Context, pathID string) (PathSnapshot, error) {
	var s PathSnapshot
	err := r.pool.QueryRow(ctx,
		`SELECT to_jsonb(p),
		        COALESCE((SELECT jsonb_agg(to_jsonb(pi)) FROM path_items pi WHERE pi.path_id = p.id), '[]'),
		        COALESCE((SELECT jsonb_agg(to_jsonb(up)) FROM user_paths up WHERE up.path_id = p.id), '[]')
		   FROM paths p WHERE p.id = $1 AND p.deleted_at IS NULL`, pathID,
	).Scan(&s.Path, &s.Items, &s.UserPaths)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathSnapshot{}, ErrNotFound
		}
		return PathSnapshot{}, fmt.Errorf("paths: snapshot path: %w", err)
	}
	return s, nil
}

func (r *Repo) RestorePath(ctx context.Context, s PathSnapshot) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: restore path: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `DELETE FROM paths WHERE id = (($1::jsonb)->>'id')::uuid`, s.Path); err != nil {
		return fmt.Errorf("paths: restore path: clear: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO paths SELECT * FROM jsonb_populate_record(NULL::paths, $1::jsonb)`, s.Path); err != nil {
		return fmt.Errorf("paths: restore path: path: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO path_items SELECT * FROM jsonb_populate_recordset(NULL::path_items, $1::jsonb)`, s.Items); err != nil {
		return fmt.Errorf("paths: restore path: items: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_paths SELECT up.* FROM jsonb_populate_recordset(NULL::user_paths, $1::jsonb) up
		  WHERE EXISTS (SELECT 1 FROM users u WHERE u.id = up.user_id)`, s.UserPaths); err != nil {
		return fmt.Errorf("paths: restore path: user paths: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: restore path: commit: %w", err)
	}
	return nil
}

func (r *Repo) IsSubscribed(ctx context.Context, userID, pathID string) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_paths WHERE user_id = $1 AND path_id = $2)`, userID, pathID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("paths: is subscribed: %w", err)
	}
	return exists, nil
}

func (r *Repo) UserHasAccess(ctx context.Context, userID, pathID string) (bool, error) {
	var hasAccess bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM paths s
		   WHERE s.id = $1 AND s.deleted_at IS NULL AND (
		     s.is_system = true
		     OR EXISTS(SELECT 1 FROM user_paths WHERE user_id = $2 AND path_id = $1)
		     OR `+publicPathSQL+`
		   )
		 )`, pathID, nullable(userID),
	).Scan(&hasAccess)
	if err != nil {
		return false, fmt.Errorf("paths: check access: %w", err)
	}
	return hasAccess, nil
}

func (r *Repo) IsOwner(ctx context.Context, userID, pathID string) (bool, error) {
	var isOwner bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM user_paths us JOIN paths s ON s.id = us.path_id
		    WHERE us.user_id = $1 AND us.path_id = $2 AND us.role = 'owner' AND s.deleted_at IS NULL
		 )`, userID, pathID,
	).Scan(&isOwner)
	if err != nil {
		return false, fmt.Errorf("paths: check owner: %w", err)
	}
	return isOwner, nil
}

func (r *Repo) ListItemsWithProgress(ctx context.Context, pathID, userID string) ([]PathItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+itemColumnsS+`,
		        CASE WHEN `+solvedElsewhereSQL+` THEN 'todo' ELSE COALESCE(upp.status, 'todo') END,
		        CASE WHEN `+solvedElsewhereSQL+` THEN NULL ELSE upp.solved_at END,
		        CASE WHEN `+solvedElsewhereSQL+` THEN NULL ELSE `+srs.ProblemDueSQL+` END,
		        CASE WHEN `+solvedElsewhereSQL+` THEN 0 ELSE `+srs.ProblemReviewCountSQL+` END, COALESCE(upp.notes, '{}'::jsonb),
		        COALESCE(upp.is_starred, false), si.metadata,
		        CASE WHEN `+solvedElsewhereSQL+` THEN '{}' ELSE `+srs.ProblemReviewsSQL+` END,
		        COALESCE(upp.no_revision, false) AND NOT `+solvedElsewhereSQL+`,
		        `+solvedElsewhereSQL+`
		 FROM path_items si
		 LEFT JOIN user_problem_progress upp
		   ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		 `+ackJoinSQL("$2")+`
		 WHERE si.path_id = $1
		 ORDER BY si.order_index`, pathID, nullable(userID))
	if err != nil {
		return nil, fmt.Errorf("paths: list items: %w", err)
	}
	defer rows.Close()

	out := []PathItem{}
	for rows.Next() {
		var it PathItem
		if err := rows.Scan(append(it.dest(),
			&it.Status, &it.SolvedAt, &it.RevisionAt, &it.ReviewCount, &it.Notes, &it.IsStarred,
			&it.Metadata, &it.Reviews, &it.NoRevision, &it.SolvedElsewhere,
		)...); err != nil {
			return nil, fmt.Errorf("paths: scan item: %w", err)
		}
		it.normalize()
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: list items: %w", err)
	}
	if err := r.resolveResources(ctx, out, pathID, userID); err != nil {
		return nil, err
	}
	if userID == "" {
		return out, nil
	}
	now, err := userNow(ctx, r.pool, userID)
	if err != nil {
		return nil, err
	}
	days, err := loadDays(ctx, r.pool, "", userID, []string{pathID}, now, false)
	if err != nil {
		return nil, err
	}
	if len(days) == 0 {
		return out, nil
	}
	for i := range out {
		if out[i].DayOffset != nil {
			out[i].DueOn = days[0].State.dueOn(dateOf(now), *out[i].DayOffset)
		}
	}
	return out, nil
}

func (r *Repo) NextTasks(ctx context.Context, userID string, limit int) ([]PathItem, error) {
	today, err := localToday(ctx, r.pool, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: next tasks: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`WITH due AS (
			SELECT si.id, si.path_id, si.title, si.topic_tag, si.category, si.difficulty,
			       si.external_url, si.order_index, si.created_at,
			       upp.status, upp.solved_at, d.due_at AS revision_at, `+srs.ProblemReviewCountSQL+` AS review_count, upp.notes, upp.is_starred
			  FROM user_paths us
			  JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL
			  JOIN path_items si ON si.path_id = us.path_id
			  JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
			  `+ackJoinSQL("us.user_id")+`
			  JOIN srs_items d ON d.user_id = upp.user_id AND d.subject_type = 'problem' AND d.subject_id = upp.topic_tag
			 WHERE us.user_id = $1 AND d.due_at::date <= $3::date + 1 AND `+doneOnSheetSQL+`
		),
		next_todo AS (
			SELECT DISTINCT ON (si.path_id)
			       si.id, si.path_id, si.title, si.topic_tag, si.category, si.difficulty,
			       si.external_url, si.order_index, si.created_at,
			       'todo'::text, NULL::timestamptz, NULL::timestamptz AS revision_at, 0 AS review_count, upp.notes, upp.is_starred
			  FROM user_paths us
			  JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL AND s.status = 'active'
			  JOIN path_items si ON si.path_id = us.path_id
			  LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
			  `+ackJoinSQL("us.user_id")+`
			 WHERE us.user_id = $1 AND NOT `+doneOnSheetSQL+`
			 ORDER BY si.path_id, si.order_index
		)
		SELECT id, path_id, title, topic_tag, category, difficulty, external_url, order_index, created_at,
		       COALESCE(status, 'todo'), solved_at, revision_at, COALESCE(review_count, 0),
		       COALESCE(notes, '{}'::jsonb), COALESCE(is_starred, false)
		  FROM (SELECT * FROM due UNION SELECT * FROM next_todo) t
		 ORDER BY (revision_at IS NULL), revision_at, order_index
		 LIMIT $2`,
		userID, limit, today)
	if err != nil {
		return nil, fmt.Errorf("paths: next tasks: %w", err)
	}
	defer rows.Close()

	out := []PathItem{}
	for rows.Next() {
		var it PathItem
		if err := rows.Scan(
			&it.ID, &it.PathID, &it.Title, &it.TopicTag, &it.Category, &it.Difficulty,
			&it.ExternalURL, &it.OrderIndex, &it.CreatedAt,
			&it.Status, &it.SolvedAt, &it.RevisionAt, &it.ReviewCount, &it.Notes, &it.IsStarred,
		); err != nil {
			return nil, fmt.Errorf("paths: scan next task: %w", err)
		}
		it.normalize()
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *Repo) CreatePath(ctx context.Context, userID, slug string, req CreatePathRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: begin create path tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	today, err := localToday(ctx, tx, userID)
	if err != nil {
		return Path{}, err
	}
	row := tx.QueryRow(ctx,
		`INSERT INTO paths (name, slug, description, category, is_system, created_by, icon, duration_days)
		 VALUES ($1, $2, $3, $4, false, $5, NULLIF($6, ''), NULLIF($7::int, 0))
		 RETURNING `+pathColumns,
		req.Name, slug, req.Description, req.Category, userID, req.Icon, req.DurationDays,
	)
	s, err := scanPath(row)
	if err != nil {
		return Path{}, fmt.Errorf("paths: insert path: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_paths (user_id, path_id, role, started_on) VALUES ($1, $2, 'owner', $3::date)`,
		userID, s.ID, today,
	); err != nil {
		return Path{}, fmt.Errorf("paths: insert owner row: %w", err)
	}
	s.StartedOn = &today

	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: commit create path tx: %w", err)
	}
	return s, nil
}

func (r *Repo) CombinePaths(ctx context.Context, userID, slug string, req CombinePathsRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: begin combine tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var generated int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM paths WHERE id = ANY($1::uuid[]) AND goal_description IS NOT NULL`, req.PathIDs).Scan(&generated); err != nil {
		return Path{}, fmt.Errorf("paths: check combine sources: %w", err)
	}
	if generated > 0 {
		return Path{}, ErrGeneratedPath
	}

	rows, err := tx.Query(ctx,
		`SELECT title, topic_tag, category, difficulty, external_url, path_id, order_index, day_offset, cue_text, estimated_minutes
		 FROM path_items WHERE path_id = ANY($1::uuid[])`, req.PathIDs)
	if err != nil {
		return Path{}, fmt.Errorf("paths: query source items: %w", err)
	}
	type sourceItem struct {
		title, topicTag                   string
		category, difficulty, externalURL *string
		pathID                            string
		orderIndex                        int
		dayOffset, estimatedMinutes       *int
		cueText                           *string
	}
	var all []sourceItem
	for rows.Next() {
		var it sourceItem
		if err := rows.Scan(&it.title, &it.topicTag, &it.category, &it.difficulty, &it.externalURL, &it.pathID, &it.orderIndex, &it.dayOffset, &it.cueText, &it.estimatedMinutes); err != nil {
			rows.Close()
			return Path{}, fmt.Errorf("paths: scan source item: %w", err)
		}
		all = append(all, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Path{}, fmt.Errorf("paths: read source items: %w", err)
	}

	rank := make(map[string]int, len(req.PathIDs))
	for i, id := range req.PathIDs {
		rank[id] = i
	}
	sort.SliceStable(all, func(i, j int) bool {
		if ri, rj := rank[all[i].pathID], rank[all[j].pathID]; ri != rj {
			return ri < rj
		}
		return all[i].orderIndex < all[j].orderIndex
	})

	excluded := make(map[string]bool, len(req.ExcludeTopicTags))
	for _, t := range req.ExcludeTopicTags {
		excluded[t] = true
	}

	seen := make(map[string]bool, len(all))
	deduped := make([]sourceItem, 0, len(all))
	for _, it := range all {
		if seen[it.topicTag] || excluded[it.topicTag] {
			continue
		}
		seen[it.topicTag] = true
		deduped = append(deduped, it)
	}

	today, err := localToday(ctx, tx, userID)
	if err != nil {
		return Path{}, err
	}
	row := tx.QueryRow(ctx,
		`INSERT INTO paths (name, slug, is_system, created_by, source_path_ids)
		 VALUES ($1, $2, false, $3, $4)
		 RETURNING `+pathColumns,
		req.Name, slug, userID, req.PathIDs,
	)
	s, err := scanPath(row)
	if err != nil {
		return Path{}, fmt.Errorf("paths: insert combined path: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO user_paths (user_id, path_id, role, started_on) VALUES ($1, $2, 'owner', $3::date)`,
		userID, s.ID, today,
	); err != nil {
		return Path{}, fmt.Errorf("paths: insert owner row: %w", err)
	}
	s.StartedOn = &today

	for i, it := range deduped {
		if _, err := tx.Exec(ctx,
			`INSERT INTO path_items (path_id, title, topic_tag, category, difficulty, external_url, order_index,
			                         day_offset, cue_text, estimated_minutes)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			s.ID, it.title, it.topicTag, it.category, it.difficulty, it.externalURL, i,
			it.dayOffset, it.cueText, it.estimatedMinutes,
		); err != nil {
			return Path{}, fmt.Errorf("paths: insert combined item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: commit combine tx: %w", err)
	}
	return s, nil
}

func (r *Repo) ForkList(ctx context.Context, sourceID, userID string) (p Path, created bool, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, false, fmt.Errorf("paths: fork list: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1::text || $2::text))`, userID, sourceID); err != nil {
		return Path{}, false, fmt.Errorf("paths: fork list: lock: %w", err)
	}

	var existing string
	err = tx.QueryRow(ctx,
		`SELECT p.id::text FROM paths p JOIN paths s ON s.id = p.forked_from
		  WHERE p.created_by = $2 AND p.forked_from = $1 AND p.goal_description IS NULL AND p.deleted_at IS NULL
		    AND s.goal_description IS NULL AND `+fmt.Sprintf(canViewSQL, 2)+`
		  ORDER BY p.created_at LIMIT 1`, sourceID, userID).Scan(&existing)
	if err == nil {
		tx.Rollback(ctx) //nolint:errcheck // read-only; release the connection before GetPath takes another
		p, err = r.GetPath(ctx, existing, userID)
		return p, false, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Path{}, false, fmt.Errorf("paths: fork list: find existing copy: %w", err)
	}

	today, err := localToday(ctx, tx, userID)
	if err != nil {
		return Path{}, false, err
	}
	s, err := scanPath(tx.QueryRow(ctx,
		`INSERT INTO paths (name, slug, description, category, is_system, created_by, source_path_ids, forked_from, icon, duration_days)
		 SELECT s.name, COALESCE(NULLIF(trim(both '-' from lower(regexp_replace(left(s.name, 60), '[^a-zA-Z0-9]+', '-', 'g'))), ''), 'list') || '-' || $2::text, s.description, s.category, false, $3, ARRAY[s.id], s.id, s.icon, s.duration_days
		   FROM paths s WHERE s.id = $1 AND s.goal_description IS NULL AND `+fmt.Sprintf(canViewSQL, 3)+`
		 RETURNING `+pathColumns, sourceID, authtoken.RandomHex(4), userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, false, ErrNotFound
		}
		return Path{}, false, fmt.Errorf("paths: fork list: insert path: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_paths (user_id, path_id, role, started_on) VALUES ($1, $2, 'owner', $3::date)`,
		userID, s.ID, today); err != nil {
		return Path{}, false, fmt.Errorf("paths: fork list: insert owner row: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO path_items (id, path_id, title, topic_tag, category, difficulty, external_url, description,
		                         order_index, estimated_minutes, day_offset, cue_text)
		 SELECT n.nid, $2, n.title, n.nid::text, n.category, n.difficulty, n.external_url, n.description,
		        n.order_index, n.estimated_minutes, n.day_offset, n.cue_text
		   FROM (SELECT gen_random_uuid() AS nid, title, category, difficulty, external_url, description, order_index,
		                estimated_minutes, day_offset, cue_text FROM path_items WHERE path_id = $1) n`,
		sourceID, s.ID); err != nil {
		return Path{}, false, fmt.Errorf("paths: fork list: copy items: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Path{}, false, fmt.Errorf("paths: fork list: commit: %w", err)
	}
	s.StartedOn = &today
	return s, true, nil
}

func (r *Repo) AddItem(ctx context.Context, pathID, topicTag string, req AddItemRequest) (PathItem, error) {
	var out PathItem
	err := r.inItemTx(ctx, "add item", pathID, func(tx pgx.Tx) error {
		var err error
		out, err = addItemTx(ctx, tx, pathID, topicTag, req)
		return err
	})
	return out, err
}

func (r *Repo) AddItems(ctx context.Context, pathID string, reqs []AddItemRequest) ([]PathItem, error) {
	out := make([]PathItem, 0, len(reqs))
	err := r.inItemTx(ctx, "add items", pathID, func(tx pgx.Tx) error {
		for _, req := range reqs {
			it, err := addItemTx(ctx, tx, pathID, "", req)
			if err != nil {
				return err
			}
			out = append(out, it)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) RestoreItems(ctx context.Context, pathID string, items []PathItem) error {
	return r.inItemTx(ctx, "restore items", pathID, func(tx pgx.Tx) error {
		for _, it := range items {
			gp := it.GroupPath
			if _, err := addItemTx(ctx, tx, pathID, it.TopicTag, AddItemRequest{
				Title: it.Title, Category: it.Category, Difficulty: it.Difficulty, ExternalURL: it.ExternalURL,
				DayOffset: it.DayOffset, CueText: it.CueText, EstimatedMinutes: it.EstimatedMinutes,
				Description: it.Description, ItemType: it.ItemType, GroupPath: &gp,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repo) inItemTx(ctx context.Context, what, pathID string, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: %s: begin: %w", what, err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := fn(tx); err != nil {
		return err
	}
	if err := markDefined(ctx, tx, pathID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: %s: commit: %w", what, err)
	}
	return nil
}

func addItemTx(ctx context.Context, tx pgx.Tx, pathID, topicTag string, req AddItemRequest) (PathItem, error) {
	id := uuid.NewString()
	if topicTag == "" {
		topicTag = id
	}
	it, err := scanItem(tx.QueryRow(ctx,
		`INSERT INTO path_items (id, path_id, title, topic_tag, category, difficulty, external_url, order_index,
		                         day_offset, cue_text, estimated_minutes, metadata, description, item_type, group_path)
		 SELECT $7::uuid, s.id, $2, $3, $4, $5, NULLIF($6::text, ''), COALESCE((SELECT MAX(order_index) + 1 FROM path_items WHERE path_id = s.id), 0),
		        $8, NULLIF($9::text, ''), $10,
		        CASE WHEN NULLIF($11::text, '') IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('skill', $11::text) END,
		        NULLIF($12::text, ''), $13, COALESCE($14::text[], '{}')
		 FROM paths s WHERE s.id = $1 AND s.deleted_at IS NULL
		 RETURNING `+itemColumns,
		pathID, req.Title, topicTag, req.Category, req.Difficulty, req.ExternalURL, id,
		req.DayOffset, req.CueText, req.EstimatedMinutes, req.Skill, req.Description, req.ItemType, req.GroupPath,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathItem{}, ErrNotFound
		}
		return PathItem{}, fmt.Errorf("paths: add item: %w", err)
	}
	it.Status = "todo"
	return it, nil
}

func markDefined(ctx context.Context, tx pgx.Tx, pathID string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE paths SET mode = 'defined', updated_at = now() WHERE id = $1 AND mode = 'generated'`,
		pathID); err != nil {
		return fmt.Errorf("paths: mark path defined: %w", err)
	}
	return nil
}

func (r *Repo) UpdateItem(ctx context.Context, pathID, itemID string, req UpdateItemRequest) (PathItem, error) {
	var out PathItem
	err := r.inItemTx(ctx, "update item", pathID, func(tx pgx.Tx) error {
		var err error
		out, err = updateItemTx(ctx, tx, pathID, itemID, req)
		return err
	})
	return out, err
}

func (r *Repo) UpdateItems(ctx context.Context, pathID string, updates []ItemUpdate) ([]PathItem, error) {
	out := make([]PathItem, 0, len(updates))
	err := r.inItemTx(ctx, "update items", pathID, func(tx pgx.Tx) error {
		for _, u := range updates {
			it, err := updateItemTx(ctx, tx, pathID, u.ItemID, u.UpdateItemRequest)
			if err != nil {
				return err
			}
			out = append(out, it)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func updateItemTx(ctx context.Context, tx pgx.Tx, pathID, itemID string, req UpdateItemRequest) (PathItem, error) {
	it, err := scanItem(tx.QueryRow(ctx,
		`UPDATE path_items
		 SET title        = COALESCE($3, title),
		     category     = COALESCE($4, category),
		     difficulty   = COALESCE($5, difficulty),
		     external_url = CASE WHEN $6::bool THEN NULLIF($7::text, '') ELSE external_url END,
		     description  = COALESCE($8, description),
		     day_offset   = CASE WHEN $9::bool THEN $10::int ELSE day_offset END,
		     cue_text     = CASE WHEN $11::bool THEN NULLIF($12::text, '') ELSE cue_text END,
		     estimated_minutes = CASE WHEN $13::bool THEN $14::int ELSE estimated_minutes END,
		     item_type    = COALESCE($15, item_type),
		     group_path   = COALESCE($16::text[], group_path)
		 WHERE id = $1 AND path_id = $2
		 RETURNING `+itemColumns,
		itemID, pathID, req.Title, req.Category, req.Difficulty, req.ExternalURL.Set, req.ExternalURL.Value, req.Description,
		req.DayOffset.Set, req.DayOffset.Value, req.CueText.Set, req.CueText.Value,
		req.EstimatedMinutes.Set, req.EstimatedMinutes.Value, req.ItemType, req.GroupPath,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathItem{}, ErrNotFound
		}
		return PathItem{}, fmt.Errorf("paths: update item: %w", err)
	}
	return it, nil
}

func (r *Repo) DeleteItem(ctx context.Context, pathID, itemID string) error {
	return r.DeleteItems(ctx, pathID, []string{itemID})
}

func (r *Repo) DeleteItems(ctx context.Context, pathID string, itemIDs []string) error {
	return r.inItemTx(ctx, "delete items", pathID, func(tx pgx.Tx) error {
		var ownerID *string
		for _, itemID := range itemIDs {
			o, err := deleteItemTx(ctx, tx, pathID, itemID)
			if err != nil {
				return err
			}
			ownerID = o
		}
		if ownerID == nil {
			return nil
		}
		return syncPathStatus(ctx, tx, *ownerID, `si.path_id = $2`, pathID)
	})
}

func deleteItemTx(ctx context.Context, tx pgx.Tx, pathID, itemID string) (*string, error) {
	if _, err := uuid.Parse(itemID); err != nil {
		return nil, ErrNotFound
	}
	var topicTag string
	var ownerID *string
	var ownTag bool
	err := tx.QueryRow(ctx,
		`DELETE FROM path_items si USING paths s
		  WHERE si.id = $1 AND si.path_id = $2 AND s.id = si.path_id
		  RETURNING si.topic_tag, s.created_by::text, si.topic_tag = si.id::text`, itemID, pathID).Scan(&topicTag, &ownerID, &ownTag)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("paths: delete item: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM path_item_acks WHERE path_id = $1 AND topic_tag = $2`, pathID, topicTag); err != nil {
		return nil, fmt.Errorf("paths: delete item confirmations: %w", err)
	}

	if ownTag || strings.HasPrefix(topicTag, roadmapTagPrefix) {
		if _, err := tx.Exec(ctx, `DELETE FROM user_problem_progress WHERE topic_tag = $1`, topicTag); err != nil {
			return nil, fmt.Errorf("paths: delete item progress: %w", err)
		}
		if err := srs.DeleteTopics(ctx, tx, []string{topicTag}); err != nil {
			return nil, fmt.Errorf("paths: delete item progress: %w", err)
		}
	}
	return ownerID, nil
}

func (r *Repo) ListUserPaths(ctx context.Context, userID string) ([]UserPathSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+pathColumnsS+`, us.role, us.started_on::text, to_char(us.remind_time, 'HH24:MI'),
		        COUNT(si.id),
		        COALESCE(array_agg(DISTINCT si.category) FILTER (WHERE si.category IS NOT NULL), '{}'),
		        COUNT(si.id) FILTER (WHERE upp.status = 'done' AND `+doneOnSheetSQL+`)
		 FROM user_paths us
		 JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL
		 LEFT JOIN path_items si ON si.path_id = s.id
		 LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
		 `+ackJoinSQL("us.user_id")+`
		 WHERE us.user_id = $1
		 GROUP BY s.id, us.role, us.added_at, us.started_on, us.remind_time
		 ORDER BY us.added_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("paths: list user paths: %w", err)
	}
	defer rows.Close()

	now := time.Now()
	out := []UserPathSummary{}
	for rows.Next() {
		var u UserPathSummary
		if err := rows.Scan(append(u.dest(), &u.Role, &u.StartedOn, &u.RemindTime, &u.ItemCount, &u.Topics, &u.SolvedCount)...); err != nil {
			return nil, fmt.Errorf("paths: scan user path: %w", err)
		}
		u.normalize()
		u.applyPace(now)
		out = append(out, u)
	}
	return out, rows.Err()
}

var subscribeSQL = `INSERT INTO user_paths (user_id, path_id, role, started_on)
		 SELECT $1, s.id, 'subscriber', $3::date FROM paths s
		 WHERE s.id = $2 AND ` + fmt.Sprintf(canViewSQL, 1) + `
		 ON CONFLICT (user_id, path_id) DO NOTHING`

func (r *Repo) Subscribe(ctx context.Context, userID, pathID string) error {
	today, err := localToday(ctx, r.pool, userID)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, subscribeSQL, userID, pathID, today)
	if err != nil {
		return fmt.Errorf("paths: subscribe: %w", err)
	}
	if tag.RowsAffected() == 0 {
		exists, err := r.IsSubscribed(ctx, userID, pathID)
		if err != nil {
			return fmt.Errorf("paths: subscribe recheck: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

func (r *Repo) Unsubscribe(ctx context.Context, userID, pathID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_paths us USING paths s
		  WHERE us.user_id = $1 AND us.path_id = $2 AND us.role = 'subscriber' AND s.id = us.path_id`,
		userID, pathID)
	if err != nil {
		return fmt.Errorf("paths: unsubscribe: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) UpsertNotes(ctx context.Context, userID, topicTag string, notes json.RawMessage) (PathItem, error) {
	return upsertNotes(ctx, r.pool, userID, topicTag, notes)
}

func upsertNotes(ctx context.Context, q rowQuerier, userID, topicTag string, notes json.RawMessage) (PathItem, error) {
	var it PathItem
	err := q.QueryRow(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, notes)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET notes = EXCLUDED.notes
		 RETURNING topic_tag`,
		userID, topicTag, notes,
	).Scan(&it.TopicTag)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: upsert notes: %w", err)
	}
	return loadProgress(ctx, q, userID, topicTag)
}

func (r *Repo) SetStarred(ctx context.Context, userID, topicTag string, starred bool) (PathItem, error) {
	return setStarred(ctx, r.pool, userID, topicTag, starred)
}

func setStarred(ctx context.Context, q rowQuerier, userID, topicTag string, starred bool) (PathItem, error) {
	var it PathItem
	err := q.QueryRow(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, is_starred)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET is_starred = EXCLUDED.is_starred
		 RETURNING topic_tag`,
		userID, topicTag, starred,
	).Scan(&it.TopicTag)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: set starred: %w", err)
	}
	return loadProgress(ctx, q, userID, topicTag)
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) GetPathPreferences(ctx context.Context, userID string) (UserPathPreferences, error) {
	var p UserPathPreferences
	err := r.pool.QueryRow(ctx,
		`SELECT view, group_by, index_view, dismissed_notices, show_buddies FROM user_path_preferences WHERE user_id = $1`, userID,
	).Scan(&p.View, &p.GroupBy, &p.IndexView, &p.DismissedNotices, &p.ShowBuddies)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return UserPathPreferences{}, fmt.Errorf("paths: get preferences: %w", err)
	}
	if p.DismissedNotices == nil {
		p.DismissedNotices = []string{}
	}
	return p, nil
}

func (r *Repo) UpsertPathPreferences(ctx context.Context, userID string, view, groupBy, indexView, dismissNotice *string, showBuddies *bool) (UserPathPreferences, error) {
	var p UserPathPreferences
	err := r.pool.QueryRow(ctx,
		`INSERT INTO user_path_preferences (user_id, view, group_by, index_view, dismissed_notices, show_buddies)
		 VALUES ($1, $2, $3, $4, CASE WHEN $5::text IS NULL THEN '{}'::text[] ELSE ARRAY[$5::text] END, $6)
		 ON CONFLICT (user_id) DO UPDATE SET
		   view = COALESCE(EXCLUDED.view, user_path_preferences.view),
		   group_by = COALESCE(EXCLUDED.group_by, user_path_preferences.group_by),
		   index_view = COALESCE(EXCLUDED.index_view, user_path_preferences.index_view),
		   show_buddies = COALESCE(EXCLUDED.show_buddies, user_path_preferences.show_buddies),
		   dismissed_notices = CASE
		     WHEN $5::text IS NULL OR $5::text = ANY(user_path_preferences.dismissed_notices) THEN user_path_preferences.dismissed_notices
		     ELSE array_append(user_path_preferences.dismissed_notices, $5::text) END,
		   updated_at = now()
		 RETURNING view, group_by, index_view, dismissed_notices, show_buddies`,
		userID, view, groupBy, indexView, dismissNotice, showBuddies,
	).Scan(&p.View, &p.GroupBy, &p.IndexView, &p.DismissedNotices, &p.ShowBuddies)
	if err != nil {
		return UserPathPreferences{}, fmt.Errorf("paths: upsert preferences: %w", err)
	}
	return p, nil
}

func mergeGroupIcons(meta map[string]GroupMeta, icons map[string]string) map[string]GroupMeta {
	out := make(map[string]GroupMeta, len(meta)+len(icons))
	for k, v := range meta {
		out[k] = v
	}
	for key, name := range icons {
		m := out[key]
		if name == "" {
			m.Icon = nil
		} else {
			m.Icon = &name
		}
		out[key] = m
	}
	return out
}
