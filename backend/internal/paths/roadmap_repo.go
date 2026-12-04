package paths

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/srs"
)

const roadmapTagPrefix = "rm:"

var ErrAlreadyGenerating = errors.New("paths: roadmap is already generating")

type newRoadmap struct {
	UserID         string
	OrgID          *string
	Name, Slug     string
	Description    *string
	Goal           string
	TargetRole     *string
	SkillLevel     *string
	TimeframeWeeks *int
	FocusAreas     []string
	Mode, Status   string
	SourcePathID   *string
}

type execQuerier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repo) CreateRoadmap(ctx context.Context, nr newRoadmap, tree *roadmapTree) (Path, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Path{}, fmt.Errorf("paths: create roadmap: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	s, err := createRoadmapTx(ctx, tx, nr, tree)
	if err != nil {
		return Path{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Path{}, fmt.Errorf("paths: create roadmap: commit: %w", err)
	}
	return s, nil
}

func createRoadmapTx(ctx context.Context, tx pgx.Tx, nr newRoadmap, tree *roadmapTree) (Path, error) {
	focus := nr.FocusAreas
	if focus == nil {
		focus = []string{}
	}
	var groupMeta map[string]GroupMeta
	if tree != nil {
		groupMeta = tree.GroupMeta
	}
	if groupMeta == nil {
		groupMeta = map[string]GroupMeta{}
	}
	var source []string
	if nr.SourcePathID != nil {
		source = []string{*nr.SourcePathID}
	}

	s, err := scanPath(tx.QueryRow(ctx,
		`INSERT INTO paths (name, slug, description, is_system, created_by, source_path_ids, org_id, mode, status,
		                     goal_description, target_role, skill_level, timeframe_weeks, focus_areas, group_meta, generated_at)
		 VALUES ($1, $2, $3, false, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
		         CASE WHEN $15 THEN now() END)
		 RETURNING `+pathColumns,
		nr.Name, nr.Slug, nr.Description, nr.UserID, source, nr.OrgID, nr.Mode, nr.Status,
		nr.Goal, nr.TargetRole, nr.SkillLevel, nr.TimeframeWeeks, focus, groupMeta, tree != nil))
	if err != nil {
		return Path{}, fmt.Errorf("paths: insert roadmap: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner')`, nr.UserID, s.ID); err != nil {
		return Path{}, fmt.Errorf("paths: insert roadmap owner row: %w", err)
	}
	if tree != nil {
		if err := insertItems(ctx, tx, s.ID, tree.Items); err != nil {
			return Path{}, err
		}
		s.ItemCount = len(tree.Items)
	}
	return s, nil
}

func insertItems(ctx context.Context, tx pgx.Tx, pathID string, items []itemDraft) error {
	batch := &pgx.Batch{}
	for i, it := range items {
		id := uuid.NewString()
		path := it.GroupPath
		if path == nil {
			path = []string{}
		}
		batch.Queue(
			`INSERT INTO path_items (id, path_id, title, topic_tag, order_index, group_path, description, item_type,
			                         resource_type, resource_id, estimated_minutes, day_offset)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			id, pathID, it.Title, roadmapTagPrefix+id, i, path, it.Description, nullIfEmpty(it.ItemType),
			it.ResourceType, it.ResourceID, it.EstimatedMinutes, it.DayOffset)
	}
	res := tx.SendBatch(ctx, batch)
	defer res.Close()
	for range items {
		if _, err := res.Exec(); err != nil {
			return fmt.Errorf("paths: insert roadmap item: %w", err)
		}
	}
	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

const liveGenerationJobSQL = `EXISTS (SELECT 1 FROM jobs j
	WHERE j.payload->>'task' = '` + generateTask + `' AND j.payload->>'entity_id' = p.id::text
	  AND j.status IN ('pending', 'queued', 'running') AND j.deleted_at IS NULL)`

func CountRecentGenerations(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID string) (int, error) {
	var n int
	err := q.QueryRow(ctx,
		`SELECT (SELECT COUNT(*) FROM jobs
		          WHERE created_by = $1 AND payload->>'task' = $2 AND created_at > now() - interval '1 day')
		      + (SELECT COUNT(*) FROM paths p
		          WHERE p.created_by = $1 AND p.status = 'generating' AND p.deleted_at IS NULL
		            AND NOT `+liveGenerationJobSQL+`)`,
		userID, generateTask).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("paths: count recent generations: %w", err)
	}
	return n, nil
}

func (r *Repo) SetGenerating(ctx context.Context, id, userID string) (*string, error) {
	return setGenerating(ctx, r.pool, id, userID)
}

func setGenerating(ctx context.Context, q rowQuerier, id, userID string) (*string, error) {
	var orgID *string
	err := q.QueryRow(ctx,
		`UPDATE paths SET status = 'generating', updated_at = now()
		  WHERE id = $1 AND created_by = $2 AND goal_description IS NOT NULL AND deleted_at IS NULL AND status <> 'generating'
		  RETURNING org_id`,
		id, userID).Scan(&orgID)
	if err == nil {
		return orgID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("paths: set generating: %w", err)
	}
	var status string
	err = q.QueryRow(ctx,
		`SELECT status FROM paths WHERE id = $1 AND created_by = $2 AND goal_description IS NOT NULL AND deleted_at IS NULL`,
		id, userID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("paths: set generating: check status: %w", err)
	}
	return nil, ErrAlreadyGenerating
}

func (r *Repo) FailStaleGenerating(ctx context.Context, cutoff time.Time, reason string) (int64, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE paths p SET status = 'failed', generation_error = $2, updated_at = now()
		  WHERE status = 'generating' AND deleted_at IS NULL AND updated_at < $1
		    AND NOT `+liveGenerationJobSQL,
		cutoff, reason)
	if err != nil {
		return 0, fmt.Errorf("paths: fail stale generating: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *Repo) ReplaceTree(ctx context.Context, pathID string, t roadmapTree) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("paths: replace tree: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var name string
	var role, goal *string
	err = tx.QueryRow(ctx,
		`SELECT name, target_role, goal_description FROM paths
		  WHERE id = $1 AND status = 'generating' AND deleted_at IS NULL FOR UPDATE`, pathID).Scan(&name, &role, &goal)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("paths: replace tree: lock: %w", err)
	}
	var newName *string
	roleText := ""
	if role != nil {
		roleText = *role
	}
	if t.Title != "" && goal != nil && name == defaultTitle(roleText, *goal) {
		newName = &t.Title
	}
	tag, err := tx.Exec(ctx,
		`UPDATE paths SET group_meta = $2, status = 'active', mode = 'generated', generated_at = now(),
		                   generation_error = NULL, name = COALESCE($3, name), updated_at = now()
		  WHERE id = $1 AND status = 'generating' AND deleted_at IS NULL`,
		pathID, t.GroupMeta, newName)
	if err != nil {
		return false, fmt.Errorf("paths: replace tree: update roadmap: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	rows, err := tx.Query(ctx, `SELECT topic_tag FROM path_items WHERE path_id = $1 AND (topic_tag LIKE 'rm:%' OR topic_tag = id::text)`, pathID)
	if err != nil {
		return false, fmt.Errorf("paths: replace tree: old tags: %w", err)
	}
	oldTags, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return false, fmt.Errorf("paths: replace tree: collect old tags: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM path_item_acks WHERE path_id = $1 AND topic_tag = ANY($2)`, pathID, oldTags); err != nil {
		return false, fmt.Errorf("paths: replace tree: drop old acks: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_problem_progress WHERE topic_tag = ANY($1)`, oldTags); err != nil {
		return false, fmt.Errorf("paths: replace tree: drop old progress: %w", err)
	}
	if err := srs.DeleteTopics(ctx, tx, oldTags); err != nil {
		return false, fmt.Errorf("paths: replace tree: drop old progress: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM path_items WHERE path_id = $1`, pathID); err != nil {
		return false, fmt.Errorf("paths: replace tree: drop old items: %w", err)
	}
	if err := insertItems(ctx, tx, pathID, t.Items); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("paths: replace tree: commit: %w", err)
	}
	return true, nil
}

func (r *Repo) MarkFailed(ctx context.Context, pathID, reason string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE paths SET status = 'failed', generation_error = $2, updated_at = now()
		  WHERE id = $1 AND status = 'generating'`, pathID, reason)
	if err != nil {
		return fmt.Errorf("paths: mark failed: %w", err)
	}
	return nil
}

func (r *Repo) MarkFailedIfIdle(ctx context.Context, pathID, reason string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE paths p SET status = 'failed', generation_error = $2, updated_at = now()
		  WHERE id = $1 AND status = 'generating' AND NOT `+liveGenerationJobSQL, pathID, reason)
	if err != nil {
		return fmt.Errorf("paths: mark failed if idle: %w", err)
	}
	return nil
}

func (r *Repo) loadPublicRoadmap(ctx context.Context, id string) (Path, []itemDraft, error) {
	src, err := scanPath(r.pool.QueryRow(ctx,
		`SELECT `+pathColumnsS+` FROM paths s WHERE s.id = $1 AND s.goal_description IS NOT NULL AND `+publicPathSQL, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Path{}, nil, ErrNotFound
		}
		return Path{}, nil, fmt.Errorf("paths: load public roadmap: %w", err)
	}
	rows, err := r.pool.Query(ctx,
		`SELECT title, description, group_path, COALESCE(item_type, ''), estimated_minutes, day_offset
		   FROM path_items WHERE path_id = $1 ORDER BY order_index`, id)
	if err != nil {
		return Path{}, nil, fmt.Errorf("paths: load public roadmap items: %w", err)
	}
	defer rows.Close()
	var items []itemDraft
	for rows.Next() {
		var it itemDraft
		if err := rows.Scan(&it.Title, &it.Description, &it.GroupPath, &it.ItemType, &it.EstimatedMinutes, &it.DayOffset); err != nil {
			return Path{}, nil, fmt.Errorf("paths: scan public roadmap item: %w", err)
		}
		items = append(items, it)
	}
	return src, items, rows.Err()
}

func (r *Repo) ListDiscover(ctx context.Context, limit, offset int) ([]Path, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+pathColumnsS+`, (SELECT COUNT(*) FROM path_items si WHERE si.path_id = s.id)
		   FROM paths s WHERE NOT s.is_system AND `+publicPathSQL+`
		  ORDER BY s.created_at DESC, s.id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("paths: list discover: %w", err)
	}
	defer rows.Close()
	out := []Path{}
	for rows.Next() {
		var s Path
		if err := rows.Scan(append(s.dest(), &s.ItemCount)...); err != nil {
			return nil, fmt.Errorf("paths: scan discover row: %w", err)
		}
		s.normalize()
		s.redactForReader()
		out = append(out, s)
	}
	return out, rows.Err()
}

func (s *Path) redactForReader() {
	s.OrgID, s.GenerationError, s.CreatedBy = nil, nil, nil
}

func syncPathStatus(ctx context.Context, q execQuerier, ownerID, itemFilter string, arg any) error {
	_, err := q.Exec(ctx,
		`UPDATE paths s SET status = c.target, updated_at = now()
		   FROM (SELECT si.path_id,
		                CASE WHEN COUNT(*) > 0 AND COUNT(*) FILTER (WHERE upp.topic_tag IS NOT NULL AND pia.topic_tag IS NOT NULL) = COUNT(*)
		                     THEN 'completed' ELSE 'active' END AS target
		           FROM path_items si
		           LEFT JOIN user_problem_progress upp
		             ON upp.topic_tag = si.topic_tag AND upp.user_id = $1 AND upp.status = 'done'
		           `+ackJoinSQL("$1")+`
		          WHERE `+itemFilter+`
		          GROUP BY si.path_id) c
		  WHERE c.path_id = s.id AND s.created_by = $1
		    AND s.status IN ('active', 'completed') AND s.status <> c.target`,
		ownerID, arg)
	if err != nil {
		return fmt.Errorf("paths: sync path status: %w", err)
	}
	return nil
}

func syncPathTags(ctx context.Context, q dayQuerier, userID string, topicTags []string) error {
	if len(topicTags) == 0 {
		return nil
	}
	if err := syncPathStatus(ctx, q, userID,
		`si.path_id IN (SELECT path_id FROM path_items WHERE topic_tag = ANY($2))`, topicTags); err != nil {
		return err
	}
	return syncDayTags(ctx, q, userID, topicTags)
}

func (r *Repo) resolveResources(ctx context.Context, items []PathItem, pathID, userID string) error {
	ids := map[string][]string{}
	for _, it := range items {
		if it.ResourceType != nil && it.ResourceID != nil {
			ids[*it.ResourceType] = append(ids[*it.ResourceType], *it.ResourceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	owner := false
	if userID != "" {
		var err error
		if owner, err = r.IsOwner(ctx, userID, pathID); err != nil {
			return err
		}
	}
	publicOnly := !owner

	type resolved struct{ title, slug *string }
	found := map[string]resolved{}
	collect := func(kind, sql string, withSlug bool) error {
		if len(ids[kind]) == 0 {
			return nil
		}
		rows, err := r.pool.Query(ctx, sql, ids[kind], publicOnly)
		if err != nil {
			return fmt.Errorf("paths: resolve %s resources: %w", kind, err)
		}
		defer rows.Close()
		for rows.Next() {
			var id, title string
			var slug *string
			dest := []any{&id, &title}
			if withSlug {
				dest = append(dest, &slug)
			}
			if err := rows.Scan(dest...); err != nil {
				return fmt.Errorf("paths: scan %s resource: %w", kind, err)
			}
			t := title
			found[kind+":"+id] = resolved{title: &t, slug: slug}
		}
		return rows.Err()
	}
	if err := collect(ResourceTypeCourse,
		`SELECT id::text, title, slug FROM courses WHERE id = ANY($1::uuid[]) AND (NOT $2 OR (status = 'published' AND is_public))`, true); err != nil {
		return err
	}
	if err := collect(ResourceTypeLab,
		`SELECT id::text, title FROM lab_definitions WHERE id = ANY($1::uuid[]) AND (NOT $2 OR is_published)`, false); err != nil {
		return err
	}
	if err := collect(ResourceTypeQuestion,
		`SELECT id::text, title FROM questions WHERE id = ANY($1::uuid[]) AND (NOT $2 OR status = 'active')`, false); err != nil {
		return err
	}
	for i := range items {
		if items[i].ResourceType == nil || items[i].ResourceID == nil {
			continue
		}
		if res, ok := found[*items[i].ResourceType+":"+*items[i].ResourceID]; ok {
			items[i].ResourceTitle, items[i].ResourceSlug = res.title, res.slug
		}
	}
	return nil
}
