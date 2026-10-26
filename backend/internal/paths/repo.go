package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var (
	// ErrNotFound is returned when a path or item does not exist, or the
	// requesting user does not have the access needed to see or modify it.
	ErrNotFound = errors.New("paths: not found")
	// ErrPathOnly: the operation (subscribe, combine, add item...) is not available for roadmaps.
	ErrPathOnly = errors.New("paths: not available for roadmaps")
	// ErrRoadmapOnly: the operation (status, publish, regenerate, replan, fork) is only available for roadmaps.
	ErrRoadmapOnly = errors.New("paths: only available for roadmaps")
	// ErrNotReady: the roadmap is still generating or failed, so it can't be archived or reactivated.
	ErrNotReady = errors.New("paths: roadmap is not ready")
)

// pathColumnsTpl lists every paths column Path carries; {a} is the table alias prefix.
const pathColumnsTpl = `{a}id, {a}name, {a}slug, {a}description, {a}category, {a}is_system, {a}created_by, {a}created_at, {a}updated_at,
	COALESCE({a}source_path_ids, '{}'), {a}kind, {a}org_id, {a}is_public, {a}mode, {a}status, {a}goal_description,
	{a}target_role, {a}skill_level, {a}timeframe_weeks, {a}focus_areas, {a}generation_error, {a}generated_at, {a}group_meta, {a}icon,
	COALESCE({a}duration_days, {a}timeframe_weeks * 7)`

var (
	pathColumns  = strings.ReplaceAll(pathColumnsTpl, "{a}", "")
	pathColumnsS = strings.ReplaceAll(pathColumnsTpl, "{a}", "s.")
)

// dest is the scan target list matching pathColumnsTpl.
func (s *Path) dest() []any {
	return []any{&s.ID, &s.Name, &s.Slug, &s.Description, &s.Category, &s.IsSystem, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt,
		&s.SourcePathIDs, &s.Kind, &s.OrgID, &s.IsPublic, &s.Mode, &s.Status, &s.GoalDescription,
		&s.TargetRole, &s.SkillLevel, &s.TimeframeWeeks, &s.FocusAreas, &s.GenerationError, &s.GeneratedAt, &s.GroupMeta, &s.Icon, &s.DurationDays}
}

// normalize makes the JSON collections non-null.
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

// itemColumnsTpl lists the path_items columns every PathItem read carries (progress joins add their own).
const itemColumnsTpl = `{a}id, {a}path_id, {a}title, {a}topic_tag, {a}category, {a}difficulty, {a}external_url, {a}order_index, {a}created_at,
	{a}group_path, {a}description, {a}item_type, {a}resource_type, {a}resource_id::text, {a}estimated_minutes`

var (
	itemColumns  = strings.ReplaceAll(itemColumnsTpl, "{a}", "")
	itemColumnsS = strings.ReplaceAll(itemColumnsTpl, "{a}", "si.")
)

func (it *PathItem) dest() []any {
	return []any{&it.ID, &it.PathID, &it.Title, &it.TopicTag, &it.Category, &it.Difficulty, &it.ExternalURL, &it.OrderIndex, &it.CreatedAt,
		&it.GroupPath, &it.Description, &it.ItemType, &it.ResourceType, &it.ResourceID, &it.EstimatedMinutes}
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

// ListPublicPaths returns every system-seeded path, ordered by name — the
// catalogue a user can "start with".
func (r *Repo) ListPublicPaths(ctx context.Context) ([]Path, error) {
	return r.listSystemPaths(ctx, "s.is_system = true")
}

// ListAnonymousPaths returns the system lists anyone may open without signing in (publicPathSQL), for the
// signed-out /paths catalogue.
func (r *Repo) ListAnonymousPaths(ctx context.Context) ([]Path, error) {
	return r.listSystemPaths(ctx, "s.is_system = true AND "+publicPathSQL)
}

// listSystemPaths lists system lists matching where (a predicate on alias s, constant SQL), by name.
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

// GetPathBySlug returns a path (or roadmap) by slug; a soft-deleted roadmap is ErrNotFound. It does
// not check visibility — callers do.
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

// GetPath returns a path by id with the caller's item and solved counts and, for an active roadmap, its
// pace. It does not check visibility — callers do.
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

// fillProgress sets ItemCount and SolvedCount (userID's done items; "" = nobody's) and the roadmap pace.
func (r *Repo) fillProgress(ctx context.Context, s *Path, userID string) error {
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(si.id), COUNT(upp.topic_tag)
		   FROM path_items si
		   LEFT JOIN user_problem_progress upp
		     ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done'
		  WHERE si.path_id = $1`, s.ID, nullable(userID)).Scan(&s.ItemCount, &s.SolvedCount)
	if err != nil {
		return fmt.Errorf("paths: count progress: %w", err)
	}
	s.applyPace(time.Now())
	return nil
}

// nullable turns "" into SQL NULL, for an optional user id compared against a uuid column.
func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// roadmapPublicSQL is the predicate for a roadmap anyone may read: opted in and finished generating.
const roadmapPublicSQL = `(s.kind = 'roadmap' AND s.is_public AND s.status IN ('active', 'completed') AND s.deleted_at IS NULL)`

// publicPathSQL is the single "anyone may read this, signed in or not" rule for a path aliased s: a public
// roadmap, or a system list opted in with is_public. Presence (stats, guest pings, public MCP), the anonymous
// items read and canViewSQL all use it; user-made lists never match.
const publicPathSQL = `(` + roadmapPublicSQL + ` OR (s.kind = 'list' AND s.is_system AND s.is_public AND s.deleted_at IS NULL))`

// canViewSQL is the single visibility rule for a path aliased s, with the
// viewer's user id at placeholder $%d: system paths are public; otherwise the
// viewer must already own/subscribe, or (plain paths only) share an active org
// with the path's creator (org-scoped sharing); a roadmap is private to its
// owner unless published to Discover. Everything else is treated as not found.
const canViewSQL = `(s.deleted_at IS NULL AND (s.is_system = true
		OR EXISTS(SELECT 1 FROM user_paths us WHERE us.user_id = $%[1]d AND us.path_id = s.id)
		OR ` + publicPathSQL + `
		OR (s.kind = 'list' AND EXISTS(SELECT 1 FROM org_members a JOIN org_members b ON b.org_id = a.org_id
		          WHERE a.user_id = $%[1]d AND a.status = 'active'
		            AND b.user_id = s.created_by AND b.status = 'active'))))`

// GetPathPreview returns a path's shareable metadata by slug, plus whether
// userID already has a user_paths row for it — visible regardless of
// ownership so a recipient of a share link can see what they're about to
// join before GetPathItems (which enforces real access) would let them in.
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

// UpdatePath applies a partial update: name and description for any path; Status (active | archived)
// and IsPublic for roadmaps only (ErrRoadmapOnly otherwise; ErrNotReady while a roadmap is generating or
// failed). Reactivating a roadmap whose items are all done re-derives it as completed. Caller must verify
// ownership first. Nil fields are left unchanged.
func (r *Repo) UpdatePath(ctx context.Context, pathID string, req UpdatePathRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: update path: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var kind string
	var status, ownerID *string
	var groupMeta map[string]GroupMeta
	err = tx.QueryRow(ctx,
		`SELECT kind, status, created_by::text, group_meta FROM paths WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, pathID,
	).Scan(&kind, &status, &ownerID, &groupMeta)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, ErrNotFound
		}
		return Path{}, fmt.Errorf("paths: update path: lock: %w", err)
	}
	if kind == KindList && (req.Status != nil || req.IsPublic != nil) {
		return Path{}, ErrRoadmapOnly
	}
	if req.Status != nil && (status == nil || (*status != StatusActive && *status != StatusCompleted && *status != StatusArchived)) {
		return Path{}, ErrNotReady
	}

	// "" clears the icon: NULLIF turns it back into NULL, COALESCE keeps it when the field is not sent.
	var newMeta map[string]GroupMeta
	if len(req.GroupIcons) > 0 {
		newMeta = mergeGroupIcons(groupMeta, req.GroupIcons)
	}

	// An un-archived roadmap is stored as active; syncRoadmapStatus then derives completed from its items.
	row := tx.QueryRow(ctx,
		`UPDATE paths
		 SET name        = COALESCE($2, name),
		     description = COALESCE($3, description),
		     is_public   = COALESCE($4, is_public),
		     status      = COALESCE($5, status),
		     icon        = CASE WHEN $6::text IS NULL THEN icon ELSE NULLIF($6, '') END,
		     duration_days = CASE WHEN $8::int IS NULL THEN duration_days ELSE NULLIF($8, 0) END,
		     group_meta  = COALESCE($7, group_meta),
		     updated_at  = now()
		 WHERE id = $1
		 RETURNING `+pathColumns,
		pathID, req.Name, req.Description, req.IsPublic, req.Status, req.Icon, newMeta, req.DurationDays,
	)
	s, err := scanPath(row)
	if err != nil {
		return Path{}, fmt.Errorf("paths: update path: %w", err)
	}
	if req.Status != nil && *req.Status == StatusActive && ownerID != nil {
		if err := syncRoadmapStatus(ctx, tx, *ownerID, `si.path_id = $2`, pathID); err != nil {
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

// DeletePath deletes a path the caller owns — a plain path permanently (cascades to
// path_items and every user's user_paths row via FK ON DELETE CASCADE), a roadmap
// softly (hidden everywhere, rows kept). The is_system guard is defense-in-depth: IsOwner
// should already have rejected system paths, since they have no owner row.
func (r *Repo) DeletePath(ctx context.Context, pathID string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE paths SET deleted_at = now(), updated_at = now(), is_public = false
		  WHERE id = $1 AND kind = 'roadmap' AND deleted_at IS NULL`, pathID)
	if err != nil {
		return fmt.Errorf("paths: soft delete roadmap: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	tag, err = r.pool.Exec(ctx, `DELETE FROM paths WHERE id = $1 AND is_system = false AND kind = 'list'`, pathID)
	if err != nil {
		return fmt.Errorf("paths: delete path: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// PathSnapshot is a path's own row plus every path_items and user_paths row under it, as jsonb —
// enough for RestorePath to put a deleted path back with its ids, so progress keyed by topic_tag
// and every subscriber's revision schedule line up again.
type PathSnapshot struct {
	Path      json.RawMessage `json:"path"`
	Items     json.RawMessage `json:"items"`
	UserPaths json.RawMessage `json:"user_paths"`
}

// SnapshotPath captures pathID for a later RestorePath. ErrNotFound for a missing or deleted path.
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

// RestorePath puts a SnapshotPath capture back in one transaction, replacing what DeletePath left
// (nothing for a plain path, the hidden row for a roadmap). user_paths rows of since-deleted users are skipped.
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

// IsSubscribed reports whether userID has a user_paths row (owner or subscriber) for pathID.
func (r *Repo) IsSubscribed(ctx context.Context, userID, pathID string) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_paths WHERE user_id = $1 AND path_id = $2)`, userID, pathID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("paths: is subscribed: %w", err)
	}
	return exists, nil
}

// UserHasAccess reports whether userID ("" = anonymous) may read a path's items: the path is
// system-seeded (public preview), the user owns/subscribes to it, or it is a
// roadmap published to Discover (read-only).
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

// IsOwner reports whether userID owns pathID (a deleted roadmap has no owner).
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

// ListItemsWithProgress returns every item in a path, joined with userID's
// progress for each item's topic_tag (defaulting to "todo" if never touched;
// userID "" = anonymous, all todo). Roadmap items carry their linked
// resource's current title/slug; a caller who doesn't own the path only sees
// published catalog titles.
func (r *Repo) ListItemsWithProgress(ctx context.Context, pathID, userID string) ([]PathItem, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+itemColumnsS+`,
		        COALESCE(upp.status, 'todo'), upp.solved_at, upp.revision_at,
		        COALESCE(upp.review_count, 0), COALESCE(upp.notes, '{}'::jsonb),
		        COALESCE(upp.is_starred, false), si.metadata, `+reviewsSubquery+`, COALESCE(upp.no_revision, false)
		 FROM path_items si
		 LEFT JOIN user_problem_progress upp
		   ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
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
			&it.Metadata, &it.Reviews, &it.NoRevision,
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
	return out, nil
}

// NextTasks returns, across every path userID tracks, the items worth
// surfacing in a revision digest: anything with a revision_at due within the
// next day (the existing SM-2-like growth scheme already maintained by
// the revision schedule in revision.go — see docs/paths.md), plus the next
// lowest-order_index 'todo' item per path (an active roadmap counts as a path) so a student
// always has a next concrete task even on a path with nothing due yet. No new
// spaced-repetition math — this is a filtered read over the same join
// ListItemsWithProgress already uses. Ordered soonest-due first, capped at
// limit total across all paths.
func (r *Repo) NextTasks(ctx context.Context, userID string, limit int) ([]PathItem, error) {
	rows, err := r.pool.Query(ctx,
		`WITH due AS (
			SELECT si.id, si.path_id, si.title, si.topic_tag, si.category, si.difficulty,
			       si.external_url, si.order_index, si.created_at,
			       upp.status, upp.solved_at, upp.revision_at, upp.review_count, upp.notes, upp.is_starred
			  FROM user_paths us
			  JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL
			  JOIN path_items si ON si.path_id = us.path_id
			  JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
			 WHERE us.user_id = $1 AND upp.revision_at IS NOT NULL
			   AND upp.revision_at::date <= CURRENT_DATE + 1
		),
		next_todo AS (
			SELECT DISTINCT ON (si.path_id)
			       si.id, si.path_id, si.title, si.topic_tag, si.category, si.difficulty,
			       si.external_url, si.order_index, si.created_at,
			       upp.status, upp.solved_at, upp.revision_at, upp.review_count, upp.notes, upp.is_starred
			  FROM user_paths us
			  JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL AND (s.kind = 'list' OR s.status = 'active')
			  JOIN path_items si ON si.path_id = us.path_id
			  LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
			 WHERE us.user_id = $1 AND COALESCE(upp.status, 'todo') = 'todo'
			 ORDER BY si.path_id, si.order_index
		)
		SELECT id, path_id, title, topic_tag, category, difficulty, external_url, order_index, created_at,
		       COALESCE(status, 'todo'), solved_at, revision_at, COALESCE(review_count, 0),
		       COALESCE(notes, '{}'::jsonb), COALESCE(is_starred, false)
		  FROM (SELECT * FROM due UNION SELECT * FROM next_todo) t
		 ORDER BY (revision_at IS NULL), revision_at, order_index
		 LIMIT $2`,
		userID, limit)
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

// CreatePath inserts a new path and registers the creator as its owner in a
// single transaction.
func (r *Repo) CreatePath(ctx context.Context, userID, slug string, req CreatePathRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: begin create path tx: %w", err)
	}
	defer tx.Rollback(ctx)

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
		`INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`,
		userID, s.ID,
	); err != nil {
		return Path{}, fmt.Errorf("paths: insert owner row: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: commit create path tx: %w", err)
	}
	return s, nil
}

// CombinePaths creates a new owned path whose items are the union of every
// source path's items, deduped by topic_tag (first occurrence — in PathIDs
// order, then by each source's own order_index — wins). Caller must verify
// access to every source path first. Roadmaps can't be combined (ErrPathOnly).
// See docs/paths.md "Combine".
func (r *Repo) CombinePaths(ctx context.Context, userID, slug string, req CombinePathsRequest) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: begin combine tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var roadmaps int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM paths WHERE id = ANY($1::uuid[]) AND kind <> 'list'`, req.PathIDs).Scan(&roadmaps); err != nil {
		return Path{}, fmt.Errorf("paths: check combine sources: %w", err)
	}
	if roadmaps > 0 {
		return Path{}, ErrPathOnly
	}

	rows, err := tx.Query(ctx,
		`SELECT title, topic_tag, category, difficulty, external_url, path_id, order_index
		 FROM path_items WHERE path_id = ANY($1::uuid[])`, req.PathIDs)
	if err != nil {
		return Path{}, fmt.Errorf("paths: query source items: %w", err)
	}
	type sourceItem struct {
		title, topicTag                   string
		category, difficulty, externalURL *string
		pathID                            string
		orderIndex                        int
	}
	var all []sourceItem
	for rows.Next() {
		var it sourceItem
		if err := rows.Scan(&it.title, &it.topicTag, &it.category, &it.difficulty, &it.externalURL, &it.pathID, &it.orderIndex); err != nil {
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
		`INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`,
		userID, s.ID,
	); err != nil {
		return Path{}, fmt.Errorf("paths: insert owner row: %w", err)
	}

	for i, it := range deduped {
		if _, err := tx.Exec(ctx,
			`INSERT INTO path_items (path_id, title, topic_tag, category, difficulty, external_url, order_index)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			s.ID, it.title, it.topicTag, it.category, it.difficulty, it.externalURL, i,
		); err != nil {
			return Path{}, fmt.Errorf("paths: insert combined item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: commit combine tx: %w", err)
	}
	return s, nil
}

// AddItem inserts a new item into a plain path (ErrPathOnly for a roadmap, whose items come from
// generation). Caller must verify ownership first.
func (r *Repo) AddItem(ctx context.Context, pathID, topicTag string, req AddItemRequest) (PathItem, error) {
	it, err := scanItem(r.pool.QueryRow(ctx,
		`INSERT INTO path_items (path_id, title, topic_tag, category, difficulty, external_url, order_index)
		 SELECT s.id, $2, $3, $4, $5, $6, COALESCE((SELECT MAX(order_index) + 1 FROM path_items WHERE path_id = s.id), 0)
		 FROM paths s WHERE s.id = $1 AND s.kind = 'list'
		 RETURNING `+itemColumns,
		pathID, req.Title, topicTag, req.Category, req.Difficulty, req.ExternalURL,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathItem{}, r.pathOrRoadmapErr(ctx, pathID)
		}
		return PathItem{}, fmt.Errorf("paths: add item: %w", err)
	}
	it.Status = "todo"
	return it, nil
}

// pathOrRoadmapErr explains why a plain-path-only statement matched nothing.
func (r *Repo) pathOrRoadmapErr(ctx context.Context, pathID string) error {
	var kind string
	err := r.pool.QueryRow(ctx, `SELECT kind FROM paths WHERE id = $1 AND deleted_at IS NULL`, pathID).Scan(&kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("paths: path kind: %w", err)
	}
	return ErrPathOnly
}

// markDefined flips a roadmap to mode 'defined' once its owner edits it by hand (a no-op for a plain path).
func markDefined(ctx context.Context, tx pgx.Tx, pathID string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE paths SET mode = 'defined', updated_at = now() WHERE id = $1 AND kind = 'roadmap' AND mode <> 'defined'`,
		pathID); err != nil {
		return fmt.Errorf("paths: mark roadmap defined: %w", err)
	}
	return nil
}

// UpdateItem applies a partial update to an item (Description is roadmap-only). Editing a roadmap item
// flips the roadmap to mode 'defined'. Caller must verify ownership first. Nil fields in req are left unchanged.
func (r *Repo) UpdateItem(ctx context.Context, pathID, itemID string, req UpdateItemRequest) (PathItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: update item: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	it, err := scanItem(tx.QueryRow(ctx,
		`UPDATE path_items
		 SET title        = COALESCE($3, title),
		     category     = COALESCE($4, category),
		     difficulty   = COALESCE($5, difficulty),
		     external_url = COALESCE($6, external_url),
		     description  = COALESCE($7, description)
		 WHERE id = $1 AND path_id = $2
		 RETURNING `+itemColumns,
		itemID, pathID, req.Title, req.Category, req.Difficulty, req.ExternalURL, req.Description,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PathItem{}, ErrNotFound
		}
		return PathItem{}, fmt.Errorf("paths: update item: %w", err)
	}
	if err := markDefined(ctx, tx, pathID); err != nil {
		return PathItem{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PathItem{}, fmt.Errorf("paths: update item: commit: %w", err)
	}
	return it, nil
}

// DeleteItem removes an item from a path. Deleting a roadmap item also drops its progress, flips the
// roadmap to mode 'defined' and re-derives its completion. Caller must verify ownership first.
func (r *Repo) DeleteItem(ctx context.Context, pathID, itemID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("paths: delete item: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var topicTag string
	var kind string
	var ownerID *string
	err = tx.QueryRow(ctx,
		`DELETE FROM path_items si USING paths s
		  WHERE si.id = $1 AND si.path_id = $2 AND s.id = si.path_id
		  RETURNING si.topic_tag, s.kind, s.created_by::text`, itemID, pathID).Scan(&topicTag, &kind, &ownerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("paths: delete item: %w", err)
	}
	if kind == KindRoadmap {
		// the topic_tag is unique to this item, so its progress (and revisions, by cascade) goes with it
		if _, err := tx.Exec(ctx, `DELETE FROM user_problem_progress WHERE topic_tag = $1`, topicTag); err != nil {
			return fmt.Errorf("paths: delete item progress: %w", err)
		}
		if err := markDefined(ctx, tx, pathID); err != nil {
			return err
		}
		if ownerID != nil {
			if err := syncRoadmapStatus(ctx, tx, *ownerID, `si.path_id = $2`, pathID); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("paths: delete item: commit: %w", err)
	}
	return nil
}

// ListUserPaths returns every path or roadmap the user owns or subscribes to, in the order they were
// added — this backs the tab bar. kind ("list" | "roadmap") narrows the list; "" returns both.
func (r *Repo) ListUserPaths(ctx context.Context, userID, kind string) ([]UserPathSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+pathColumnsS+`, us.role,
		        COUNT(si.id),
		        COALESCE(array_agg(DISTINCT si.category) FILTER (WHERE si.category IS NOT NULL), '{}'),
		        COUNT(si.id) FILTER (WHERE upp.status = 'done')
		 FROM user_paths us
		 JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL
		 LEFT JOIN path_items si ON si.path_id = s.id
		 LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = us.user_id
		 WHERE us.user_id = $1 AND ($2 = '' OR s.kind = $2)
		 GROUP BY s.id, us.role, us.added_at
		 ORDER BY us.added_at`, userID, kind)
	if err != nil {
		return nil, fmt.Errorf("paths: list user paths: %w", err)
	}
	defer rows.Close()

	now := time.Now()
	out := []UserPathSummary{}
	for rows.Next() {
		var u UserPathSummary
		if err := rows.Scan(append(u.dest(), &u.Role, &u.ItemCount, &u.Topics, &u.SolvedCount)...); err != nil {
			return nil, fmt.Errorf("paths: scan user path: %w", err)
		}
		u.normalize()
		u.applyPace(now)
		out = append(out, u)
	}
	return out, rows.Err()
}

// Subscribe pins a path (typically a system path) as one the user tracks.
// Returns ErrNotFound when the path does not exist or is not visible to the
// user (see canViewSQL), so a leaked id/slug grants nothing across orgs, and
// ErrPathOnly for a roadmap (roadmaps are private to their owner).
func (r *Repo) Subscribe(ctx context.Context, userID, pathID string) error {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO user_paths (user_id, path_id, role)
		 SELECT $1, s.id, 'subscriber' FROM paths s
		 WHERE s.id = $2 AND s.kind = 'list' AND `+fmt.Sprintf(canViewSQL, 1)+`
		 ON CONFLICT (user_id, path_id) DO NOTHING`, userID, pathID)
	if err != nil {
		return fmt.Errorf("paths: subscribe: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var kind string
		err := r.pool.QueryRow(ctx, `SELECT kind FROM paths WHERE id = $1 AND deleted_at IS NULL`, pathID).Scan(&kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("paths: subscribe recheck: %w", err)
		}
		if kind == KindRoadmap {
			return ErrPathOnly
		}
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

// Unsubscribe stops tracking a path the user subscribes to (does not affect
// paths the user owns). ErrPathOnly for a roadmap, which has no subscribers.
func (r *Repo) Unsubscribe(ctx context.Context, userID, pathID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_paths us USING paths s
		  WHERE us.user_id = $1 AND us.path_id = $2 AND us.role = 'subscriber' AND s.id = us.path_id AND s.kind = 'list'`,
		userID, pathID)
	if err != nil {
		return fmt.Errorf("paths: unsubscribe: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var kind string
		if err := r.pool.QueryRow(ctx, `SELECT kind FROM paths WHERE id = $1`, pathID).Scan(&kind); err == nil && kind == KindRoadmap {
			return ErrPathOnly
		}
		return ErrNotFound
	}
	return nil
}

// UpsertNotes sets the free-form note for a topic_tag, independent of status —
// autosaved from the path tracker's note editor without disturbing solved
// state. Creates a "todo" progress row if the user has never touched status.
func (r *Repo) UpsertNotes(ctx context.Context, userID, topicTag string, notes json.RawMessage) (PathItem, error) {
	return upsertNotes(ctx, r.pool, userID, topicTag, notes)
}

func upsertNotes(ctx context.Context, q rowQuerier, userID, topicTag string, notes json.RawMessage) (PathItem, error) {
	var it PathItem
	err := q.QueryRow(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, notes)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET notes = EXCLUDED.notes
		 RETURNING topic_tag, status, solved_at, revision_at, review_count, notes, is_starred`,
		userID, topicTag, notes,
	).Scan(&it.TopicTag, &it.Status, &it.SolvedAt, &it.RevisionAt, &it.ReviewCount, &it.Notes, &it.IsStarred)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: upsert notes: %w", err)
	}
	return it, nil
}

// SetStarred sets the per-user bookmark flag for a topic_tag, independent of
// status — same shape as UpsertNotes. Creates a "todo" progress row if the
// user has never touched status.
func (r *Repo) SetStarred(ctx context.Context, userID, topicTag string, starred bool) (PathItem, error) {
	return setStarred(ctx, r.pool, userID, topicTag, starred)
}

func setStarred(ctx context.Context, q rowQuerier, userID, topicTag string, starred bool) (PathItem, error) {
	var it PathItem
	err := q.QueryRow(ctx,
		`INSERT INTO user_problem_progress (user_id, topic_tag, is_starred)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, topic_tag) DO UPDATE SET is_starred = EXCLUDED.is_starred
		 RETURNING topic_tag, status, solved_at, revision_at, review_count, is_starred`,
		userID, topicTag, starred,
	).Scan(&it.TopicTag, &it.Status, &it.SolvedAt, &it.RevisionAt, &it.ReviewCount, &it.IsStarred)
	if err != nil {
		return PathItem{}, fmt.Errorf("paths: set starred: %w", err)
	}
	return it, nil
}

// rowQuerier is satisfied by both *pgxpool.Pool and pgx.Tx.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// GetPathPreferences returns the user's saved path view preferences; both fields nil when never saved.
func (r *Repo) GetPathPreferences(ctx context.Context, userID string) (UserPathPreferences, error) {
	var p UserPathPreferences
	err := r.pool.QueryRow(ctx,
		`SELECT view, group_by, index_view, dismissed_notices FROM user_path_preferences WHERE user_id = $1`, userID,
	).Scan(&p.View, &p.GroupBy, &p.IndexView, &p.DismissedNotices)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return UserPathPreferences{}, fmt.Errorf("paths: get preferences: %w", err)
	}
	if p.DismissedNotices == nil {
		p.DismissedNotices = []string{}
	}
	return p, nil
}

// UpsertPathPreferences saves the fields that are non-nil and leaves the others as they were;
// dismissNotice, when set, is added to the closed notices.
func (r *Repo) UpsertPathPreferences(ctx context.Context, userID string, view, groupBy, indexView, dismissNotice *string) (UserPathPreferences, error) {
	var p UserPathPreferences
	err := r.pool.QueryRow(ctx,
		`INSERT INTO user_path_preferences (user_id, view, group_by, index_view, dismissed_notices)
		 VALUES ($1, $2, $3, $4, CASE WHEN $5::text IS NULL THEN '{}'::text[] ELSE ARRAY[$5::text] END)
		 ON CONFLICT (user_id) DO UPDATE SET
		   view = COALESCE(EXCLUDED.view, user_path_preferences.view),
		   group_by = COALESCE(EXCLUDED.group_by, user_path_preferences.group_by),
		   index_view = COALESCE(EXCLUDED.index_view, user_path_preferences.index_view),
		   dismissed_notices = CASE
		     WHEN $5::text IS NULL OR $5::text = ANY(user_path_preferences.dismissed_notices) THEN user_path_preferences.dismissed_notices
		     ELSE array_append(user_path_preferences.dismissed_notices, $5::text) END,
		   updated_at = now()
		 RETURNING view, group_by, index_view, dismissed_notices`,
		userID, view, groupBy, indexView, dismissNotice,
	).Scan(&p.View, &p.GroupBy, &p.IndexView, &p.DismissedNotices)
	if err != nil {
		return UserPathPreferences{}, fmt.Errorf("paths: upsert preferences: %w", err)
	}
	return p, nil
}

// mergeGroupIcons returns meta with each group's icon set from icons ("" clears it); other fields and groups stay.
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
