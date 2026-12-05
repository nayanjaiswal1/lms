package dedupe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotMergeable   = errors.New("dedupe: not mergeable")
	ErrTooLong        = errors.New("dedupe: merged text too long")
	ErrBatchNotFound  = errors.New("dedupe: merge not found")
	ErrBadKeep        = errors.New("dedupe: keep must be a or b")
	ErrNothingToMerge = errors.New("dedupe: nothing to merge")
	ErrUndoLater      = errors.New("dedupe: a later merge used these; undo it first")
)

const maxEntryChars = 20000

const roadmapTagPrefix = "rm:"

type Service struct {
	pool *pgxpool.Pool
	M    *Matcher
}

func NewService(pool *pgxpool.Pool, m *Matcher) *Service { return &Service{pool: pool, M: m} }

type MergeResult struct {
	Batch  string `json:"batch"`
	Kind   string `json:"kind"`
	KeptID string `json:"kept_id"`
}

func (s *Service) Merge(ctx context.Context, userID, candidateID, keep string) (MergeResult, error) {
	if keep != "a" && keep != "b" {
		return MergeResult{}, ErrBadKeep
	}
	return s.inTx(ctx, func(tx pgx.Tx, batch string) (MergeResult, error) {
		p, err := lockCandidate(ctx, tx, userID, candidateID)
		if err != nil {
			return MergeResult{}, err
		}
		if p.Status != "pending" {
			return MergeResult{}, ErrCandidateNotFound
		}
		keepID, otherID := p.A, p.B
		if keep == "b" {
			keepID, otherID = p.B, p.A
		}
		switch p.Kind {
		case CandEntry:
			err = mergeEntries(ctx, tx, userID, batch, keepID, otherID)
		case CandPathItem:
			err = mergeItems(ctx, tx, userID, batch, keepID, otherID)
		case CandCategory:
			err = mergeCategories(ctx, tx, userID, batch, keepID, []string{otherID})
		}
		if err != nil {
			return MergeResult{}, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE duplicate_candidates SET status = 'merged', decided_at = now(), merge_batch = $3 WHERE id = $1 AND user_id = $2`,
			candidateID, userID, batch); err != nil {
			return MergeResult{}, fmt.Errorf("dedupe: mark merged: %w", err)
		}
		return MergeResult{Batch: batch, Kind: p.Kind, KeptID: keepID}, nil
	})
}

func (s *Service) MergeEntries(ctx context.Context, userID, keepID, otherID string) (MergeResult, error) {
	return s.inTx(ctx, func(tx pgx.Tx, batch string) (MergeResult, error) {
		if err := mergeEntries(ctx, tx, userID, batch, keepID, otherID); err != nil {
			return MergeResult{}, err
		}
		return MergeResult{Batch: batch, Kind: CandEntry, KeptID: keepID}, nil
	})
}

func (s *Service) inTx(ctx context.Context, fn func(tx pgx.Tx, batch string) (MergeResult, error)) (MergeResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MergeResult{}, fmt.Errorf("dedupe: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	res, err := fn(tx, uuid.NewString())
	if err != nil {
		return MergeResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MergeResult{}, fmt.Errorf("dedupe: commit: %w", err)
	}
	return res, nil
}

func MergeText(keep, other, title, date string) string {
	o := strings.TrimSpace(other)
	if o == "" || strings.Contains(keep, o) {
		return keep
	}
	if strings.TrimSpace(keep) == "" {
		return o
	}
	from := "*Merged from “" + title + "”"
	if date != "" {
		from += " (" + date + ")"
	}
	return strings.TrimRight(keep, "\n") + "\n\n---\n\n" + from + "*\n\n" + o
}

type entryRow struct {
	id, title, content, date string
}

func lockEntry(ctx context.Context, tx pgx.Tx, userID, id string) (entryRow, error) {
	if _, err := uuid.Parse(id); err != nil {
		return entryRow{}, ErrCandidateNotFound
	}
	var e entryRow
	err := tx.QueryRow(ctx,
		`SELECT id::text, title, content, entry_date::text FROM entries
		  WHERE id = $1 AND user_id = $2 AND entry_type = 'journal' FOR UPDATE`, id, userID).
		Scan(&e.id, &e.title, &e.content, &e.date)
	if errors.Is(err, pgx.ErrNoRows) {
		return entryRow{}, ErrCandidateNotFound
	}
	if err != nil {
		return entryRow{}, fmt.Errorf("dedupe: lock entry: %w", err)
	}
	return e, nil
}

func mergeEntries(ctx context.Context, tx pgx.Tx, userID, batch, keepID, otherID string) error {
	if keepID == otherID {
		return ErrNothingToMerge
	}
	keep, err := lockEntry(ctx, tx, userID, keepID)
	if err != nil {
		return err
	}
	other, err := lockEntry(ctx, tx, userID, otherID)
	if err != nil {
		return err
	}
	merged := MergeText(keep.content, other.content, other.title, other.date)
	if utf8.RuneCountInString(merged) > maxEntryChars {
		return ErrTooLong
	}
	for _, x := range []struct{ id, role string }{{keep.id, "kept"}, {other.id, "removed"}} {
		if _, err := tx.Exec(ctx,
			`INSERT INTO knowledge_versions (user_id, ref_type, ref_id, action, batch_id, snapshot, source)
			 SELECT $1, 'entry', e.id::text, 'merge', $2::uuid,
			        jsonb_build_object('role', $3::text, 'row', to_jsonb(e) - 'body_fp',
			          'tasks', coalesce((SELECT jsonb_agg(t.id) FROM tasks t WHERE t.source_entry_id = e.id), '[]'::jsonb)),
			        $5
			   FROM entries e WHERE e.id = $4::uuid`,
			userID, batch, x.role, x.id, SourceOf(ctx)); err != nil {
			return fmt.Errorf("dedupe: snapshot entry: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE entries SET content = $2, updated_at = now() WHERE id = $1`, keep.id, merged); err != nil {
		return fmt.Errorf("dedupe: merge entry: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE tasks SET source_entry_id = $1 WHERE source_entry_id = $2`, keep.id, other.id); err != nil {
		return fmt.Errorf("dedupe: repoint tasks: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM entries WHERE id = $1`, other.id); err != nil {
		return fmt.Errorf("dedupe: delete merged entry: %w", err)
	}
	return nil
}

type entrySnap struct {
	Role  string          `json:"role"`
	Row   json.RawMessage `json:"row"`
	Tasks []string        `json:"tasks"`
}

const entryCols = `id, user_id, entry_type, entry_date, category, subcategory, title, content, path_id, ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at`

func undoEntries(ctx context.Context, tx pgx.Tx, userID string, snaps []entrySnap) error {
	for _, want := range []string{"kept", "removed"} {
		for _, s := range snaps {
			if s.Role != want {
				continue
			}
			var err error
			if want == "kept" {
				_, err = tx.Exec(ctx,
					`UPDATE entries e SET title = r.title, content = r.content, category = r.category, subcategory = r.subcategory,
					        entry_date = r.entry_date, path_id = r.path_id, updated_at = now()
					   FROM jsonb_populate_record(NULL::entries, $1) r WHERE e.id = r.id AND e.user_id = $2`, s.Row, userID)
			} else {
				_, err = tx.Exec(ctx,
					`INSERT INTO entries (`+entryCols+`)
					 SELECT `+prefixCols("r.", entryCols)+` FROM jsonb_populate_record(NULL::entries, $1) r WHERE r.user_id = $2
					 ON CONFLICT (id) DO NOTHING`, s.Row, userID)
				if err == nil && len(s.Tasks) > 0 {
					_, err = tx.Exec(ctx,
						`UPDATE tasks SET source_entry_id = (SELECT (jsonb_populate_record(NULL::entries, $1)).id) WHERE id::text = ANY($2)`,
						s.Row, s.Tasks)
				}
			}
			if err != nil {
				return fmt.Errorf("dedupe: undo entry merge: %w", err)
			}
		}
	}
	return nil
}

func prefixCols(prefix, cols string) string {
	parts := strings.Split(cols, ",")
	for i, p := range parts {
		parts[i] = prefix + strings.TrimSpace(p)
	}
	return strings.Join(parts, ", ")
}

type itemRow struct {
	id, pathID, tag, title, desc string
}

func lockOwnedItem(ctx context.Context, tx pgx.Tx, userID, id string) (itemRow, error) {
	if _, err := uuid.Parse(id); err != nil {
		return itemRow{}, ErrCandidateNotFound
	}
	var it itemRow
	err := tx.QueryRow(ctx,
		`SELECT si.id::text, si.path_id::text, si.topic_tag, si.title, coalesce(si.description, '')
		   FROM path_items si
		   JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $2 AND up.role = 'owner'
		  WHERE si.id = $1 FOR UPDATE OF si`, id, userID).Scan(&it.id, &it.pathID, &it.tag, &it.title, &it.desc)
	if errors.Is(err, pgx.ErrNoRows) {
		return itemRow{}, ErrCandidateNotFound
	}
	if err != nil {
		return itemRow{}, fmt.Errorf("dedupe: lock item: %w", err)
	}
	return it, nil
}

func localTag(ctx context.Context, tx pgx.Tx, userID, tag string) (bool, error) {
	var ok bool
	err := tx.QueryRow(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM path_items si
		   WHERE si.topic_tag = $2
		     AND NOT EXISTS (SELECT 1 FROM user_paths up WHERE up.path_id = si.path_id AND up.user_id = $1 AND up.role = 'owner'))`,
		userID, tag).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("dedupe: local tag: %w", err)
	}
	return ok, nil
}

func tagCount(ctx context.Context, tx pgx.Tx, tag string) (int, error) {
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM path_items WHERE topic_tag = $1`, tag).Scan(&n); err != nil {
		return 0, fmt.Errorf("dedupe: tag count: %w", err)
	}
	return n, nil
}

func pickSurvivor(ctx context.Context, tx pgx.Tx, userID string, keep, other itemRow, sameRow bool) (survivor, retired string, err error) {
	deleted := 0
	if sameRow {
		deleted = 1
	}
	for _, o := range [][2]string{{keep.tag, other.tag}, {other.tag, keep.tag}} {
		t, x := o[0], o[1]
		local, err := localTag(ctx, tx, userID, x)
		if err != nil {
			return "", "", err
		}
		if !local {
			continue
		}
		if strings.HasPrefix(t, roadmapTagPrefix) {
			nt, err := tagCount(ctx, tx, t)
			if err != nil {
				return "", "", err
			}
			nx, err := tagCount(ctx, tx, x)
			if err != nil {
				return "", "", err
			}
			if nt+nx-deleted > 1 {
				continue
			}
		}
		return t, x, nil
	}
	return "", "", ErrNotMergeable
}

func mergeItems(ctx context.Context, tx pgx.Tx, userID, batch, keepID, otherID string) error {
	if keepID == otherID {
		return ErrNothingToMerge
	}
	keep, err := lockOwnedItem(ctx, tx, userID, keepID)
	if err != nil {
		return err
	}
	other, err := lockOwnedItem(ctx, tx, userID, otherID)
	if err != nil {
		return err
	}
	sameRow := keep.pathID == other.pathID
	survivor, retired := keep.tag, ""
	if keep.tag != other.tag {
		if survivor, retired, err = pickSurvivor(ctx, tx, userID, keep, other, sameRow); err != nil {
			return err
		}
	} else if !sameRow {
		return ErrNothingToMerge
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO knowledge_versions (user_id, ref_type, ref_id, action, batch_id, snapshot, source)
		 SELECT $1, 'path_item', $3::text, 'merge', $2::uuid, jsonb_build_object(
		   'kept', (SELECT to_jsonb(si) FROM path_items si WHERE si.id = $3::uuid),
		   'removed', (SELECT to_jsonb(si) FROM path_items si WHERE si.id = $4::uuid),
		   'removed_deleted', $5::bool, 'survivor', $6::text, 'retired', $7::text,
		   'retired_items', coalesce((SELECT jsonb_agg(si.id::text) FROM path_items si WHERE si.topic_tag = $7 AND $7 <> ''), '[]'::jsonb),
		   'progress', coalesce((SELECT jsonb_agg(to_jsonb(p)) FROM user_problem_progress p WHERE p.topic_tag IN ($6, $7)), '[]'::jsonb),
		   'srs', coalesce((SELECT jsonb_agg(jsonb_build_object('user_id', i.user_id, 'subject_id', i.subject_id, 'due_at', i.due_at))
		                     FROM srs_items i WHERE i.subject_type = 'problem' AND i.subject_id IN ($6, $7)), '[]'::jsonb),
		   'acks', coalesce((SELECT jsonb_agg(to_jsonb(a)) FROM path_item_acks a WHERE a.topic_tag IN ($6, $7)), '[]'::jsonb),
		   'links', coalesce((SELECT jsonb_agg(to_jsonb(l)) FROM concept_links l WHERE l.ref_type = 'path_item' AND l.ref_id IN ($3::uuid, $4::uuid)), '[]'::jsonb),
		   'annotations', coalesce((SELECT jsonb_agg(a.id::text) FROM learning_annotations a
		                             WHERE $7 <> '' AND a.meta->>'topic_tag' = $7
		                               AND a.user_id IN (SELECT p.user_id FROM user_problem_progress p WHERE p.topic_tag = $7 UNION SELECT $1::uuid)), '[]'::jsonb)
		 ), $8`,
		userID, batch, keep.id, other.id, sameRow, survivor, retired, SourceOf(ctx)); err != nil {
		return fmt.Errorf("dedupe: snapshot items: %w", err)
	}

	desc := MergeText(keep.desc, other.desc, other.title, "")
	if _, err := tx.Exec(ctx, `UPDATE path_items SET description = NULLIF($2, '') WHERE id = $1`, keep.id, desc); err != nil {
		return fmt.Errorf("dedupe: merge description: %w", err)
	}
	if !sameRow {
		if _, err := tx.Exec(ctx, `UPDATE path_items SET description = NULLIF($2, '') WHERE id = $1`, other.id, desc); err != nil {
			return fmt.Errorf("dedupe: merge description: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx,
			`INSERT INTO concept_links (user_id, concept_key, ref_type, ref_id, source, created_at)
			 SELECT user_id, concept_key, ref_type, $1, source, created_at FROM concept_links WHERE ref_type = 'path_item' AND ref_id = $2
			 ON CONFLICT DO NOTHING`, keep.id, other.id); err != nil {
			return fmt.Errorf("dedupe: repoint concept links: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM concept_links WHERE ref_type = 'path_item' AND ref_id = $1`, other.id); err != nil {
			return fmt.Errorf("dedupe: drop concept links: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM path_items WHERE id = $1`, other.id); err != nil {
			return fmt.Errorf("dedupe: delete merged item: %w", err)
		}
	}
	if retired == "" {
		return nil
	}
	return mergeTopics(ctx, tx, batch, other.title, survivor, retired)
}

func mergeTopics(ctx context.Context, tx pgx.Tx, batch, otherTitle, survivor, retired string) error {
	steps := []struct {
		what string
		sql  string
		args []any
	}{
		{"merge progress", `UPDATE user_problem_progress t SET
			status = CASE WHEN 'revisit' IN (t.status, x.status) THEN 'revisit'
			              WHEN 'done' IN (t.status, x.status) THEN 'done' ELSE 'todo' END,
			solved_at = LEAST(t.solved_at, x.solved_at),
			is_starred = t.is_starred OR x.is_starred,
			no_revision = t.no_revision AND x.no_revision,
			notes = CASE
			  WHEN coalesce(jsonb_array_length(CASE jsonb_typeof(x.notes->'content') WHEN 'array' THEN x.notes->'content' END), 0) = 0 THEN t.notes
			  WHEN coalesce(jsonb_array_length(CASE jsonb_typeof(t.notes->'content') WHEN 'array' THEN t.notes->'content' END), 0) = 0 THEN x.notes
			  ELSE jsonb_build_object('type', 'doc', 'content',
			         (t.notes->'content')
			         || jsonb_build_array(jsonb_build_object('type', 'horizontalRule'),
			              jsonb_build_object('type', 'paragraph', 'content', jsonb_build_array(jsonb_build_object(
			                'type', 'text', 'text', 'Merged from “' || $3::text || '”', 'marks', jsonb_build_array(jsonb_build_object('type', 'italic'))))))
			         || (x.notes->'content'))
			END
		  FROM user_problem_progress x
		 WHERE t.topic_tag = $1 AND x.topic_tag = $2 AND x.user_id = t.user_id`, []any{survivor, retired, otherTitle}},
		{"move reviews", `UPDATE completions SET subject_id = $1, seq = -(seq + 1000000),
			metadata = metadata || jsonb_build_object('merge_batch', $3::text, 'merged_from', $2::text)
		  WHERE subject_type = 'problem' AND subject_id = $2`, []any{survivor, retired, batch}},
		{"merge due dates", `UPDATE srs_items t SET due_at = LEAST(t.due_at, x.due_at) FROM srs_items x
		  WHERE t.subject_type = 'problem' AND x.subject_type = 'problem' AND t.subject_id = $1 AND x.subject_id = $2 AND x.user_id = t.user_id`,
			[]any{survivor, retired}},
		{"drop merged due dates", `DELETE FROM srs_items x USING srs_items t
		  WHERE x.subject_type = 'problem' AND t.subject_type = 'problem' AND x.subject_id = $2 AND t.subject_id = $1 AND x.user_id = t.user_id`,
			[]any{survivor, retired}},
		{"move due dates", `UPDATE srs_items SET subject_id = $1 WHERE subject_type = 'problem' AND subject_id = $2`, []any{survivor, retired}},
		{"move progress", `UPDATE user_problem_progress x SET topic_tag = $1 WHERE x.topic_tag = $2
		  AND NOT EXISTS (SELECT 1 FROM user_problem_progress t WHERE t.topic_tag = $1 AND t.user_id = x.user_id)`, []any{survivor, retired}},
		{"drop merged progress", `DELETE FROM user_problem_progress WHERE topic_tag = $1`, []any{retired}},
		{"move confirmations", `INSERT INTO path_item_acks (user_id, path_id, topic_tag, acked_at)
		  SELECT user_id, path_id, $1, acked_at FROM path_item_acks WHERE topic_tag = $2 ON CONFLICT DO NOTHING`, []any{survivor, retired}},
		{"drop merged confirmations", `DELETE FROM path_item_acks WHERE topic_tag = $1`, []any{retired}},
		{"retag items", `UPDATE path_items SET topic_tag = $1 WHERE topic_tag = $2`, []any{survivor, retired}},
		{"retag mistakes", `UPDATE learning_annotations SET meta = jsonb_set(meta, '{topic_tag}', to_jsonb($1::text))
		  WHERE id::text IN (SELECT jsonb_array_elements_text(snapshot->'annotations') FROM knowledge_versions WHERE batch_id = $2::uuid AND ref_type = 'path_item')`,
			[]any{survivor, batch}},
	}
	for _, s := range steps {
		if _, err := tx.Exec(ctx, s.sql, s.args...); err != nil {
			return fmt.Errorf("dedupe: %s: %w", s.what, err)
		}
	}
	return renumberReviews(ctx, tx, nil, survivor)
}

func renumberReviews(ctx context.Context, tx pgx.Tx, users []string, tag string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE completions c SET seq = -r.rn FROM (
		   SELECT id, row_number() OVER (PARTITION BY user_id ORDER BY completed_at, id) AS rn FROM completions
		    WHERE subject_type = 'problem' AND subject_id = $1 AND ($2::text[] IS NULL OR user_id::text = ANY($2))) r
		  WHERE c.id = r.id`, tag, users); err != nil {
		return fmt.Errorf("dedupe: renumber reviews: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE completions SET seq = -seq WHERE subject_type = 'problem' AND subject_id = $1 AND seq < 0`, tag); err != nil {
		return fmt.Errorf("dedupe: renumber reviews: %w", err)
	}
	return nil
}

type progressSnap struct {
	UserID     string          `json:"user_id"`
	TopicTag   string          `json:"topic_tag"`
	Status     string          `json:"status"`
	SolvedAt   *string         `json:"solved_at"`
	Notes      json.RawMessage `json:"notes"`
	IsStarred  bool            `json:"is_starred"`
	NoRevision bool            `json:"no_revision"`
}

type srsSnap struct {
	UserID    string `json:"user_id"`
	SubjectID string `json:"subject_id"`
	DueAt     string `json:"due_at"`
}

type ackSnap struct {
	UserID   string `json:"user_id"`
	PathID   string `json:"path_id"`
	TopicTag string `json:"topic_tag"`
	AckedAt  string `json:"acked_at"`
}

type itemSnap struct {
	Kept           json.RawMessage   `json:"kept"`
	Removed        json.RawMessage   `json:"removed"`
	RemovedDeleted bool              `json:"removed_deleted"`
	Survivor       string            `json:"survivor"`
	Retired        string            `json:"retired"`
	RetiredItems   []string          `json:"retired_items"`
	Progress       []progressSnap    `json:"progress"`
	Srs            []srsSnap         `json:"srs"`
	Acks           []ackSnap         `json:"acks"`
	Links          []json.RawMessage `json:"links"`
	Annotations    []string          `json:"annotations"`
}

const itemCols = `id, path_id, title, topic_tag, category, difficulty, external_url, order_index, created_at, metadata, group_path,
	description, item_type, resource_type, resource_id, estimated_minutes, day_offset, cue_text`

func undoItems(ctx context.Context, tx pgx.Tx, batch string, s itemSnap) error {
	exec := func(what, sql string, args ...any) error {
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			return fmt.Errorf("dedupe: undo items: %s: %w", what, err)
		}
		return nil
	}
	if s.Retired != "" {
		if err := exec("retag", `UPDATE path_items SET topic_tag = $1 WHERE id::text = ANY($2)`, s.Retired, s.RetiredItems); err != nil {
			return err
		}
	}
	if s.RemovedDeleted {
		if err := exec("restore item", `INSERT INTO path_items (`+itemCols+`)
			SELECT `+prefixCols("r.", itemCols)+` FROM jsonb_populate_record(NULL::path_items, $1) r ON CONFLICT (id) DO NOTHING`, s.Removed); err != nil {
			return err
		}
		if err := exec("restore links", `INSERT INTO concept_links (user_id, concept_key, ref_type, ref_id, source, created_at)
			SELECT r.user_id, r.concept_key, r.ref_type, r.ref_id, r.source, r.created_at
			  FROM jsonb_populate_recordset(NULL::concept_links, $1) r ON CONFLICT DO NOTHING`, mustJSON(s.Links)); err != nil {
			return err
		}
		if err := exec("drop moved links", `DELETE FROM concept_links l
			 USING jsonb_populate_recordset(NULL::concept_links, $1) r, jsonb_populate_record(NULL::path_items, $2) k
			 WHERE l.ref_type = 'path_item' AND l.ref_id = k.id AND l.concept_key = r.concept_key AND r.ref_id <> k.id
			   AND NOT EXISTS (SELECT 1 FROM jsonb_populate_recordset(NULL::concept_links, $1) o WHERE o.ref_id = k.id AND o.concept_key = l.concept_key)`,
			mustJSON(s.Links), s.Kept); err != nil {
			return err
		}
	}
	if err := exec("restore descriptions", `UPDATE path_items si SET description = r.description
		  FROM jsonb_populate_record(NULL::path_items, $1) r WHERE si.id = r.id`, s.Kept); err != nil {
		return err
	}
	if !s.RemovedDeleted {
		if err := exec("restore descriptions", `UPDATE path_items si SET description = r.description
			  FROM jsonb_populate_record(NULL::path_items, $1) r WHERE si.id = r.id`, s.Removed); err != nil {
			return err
		}
	}
	if s.Retired == "" {
		return nil
	}

	hadSurvivor := map[string]progressSnap{}
	for _, p := range s.Progress {
		if p.TopicTag == s.Survivor {
			hadSurvivor[p.UserID] = p
		}
	}
	srsOf := map[[2]string]srsSnap{}
	for _, x := range s.Srs {
		srsOf[[2]string{x.UserID, x.SubjectID}] = x
	}
	for _, p := range s.Progress {
		if p.TopicTag != s.Retired {
			continue
		}
		u := p.UserID
		if _, both := hadSurvivor[u]; !both {
			if err := exec("move progress back", `UPDATE user_problem_progress SET topic_tag = $3 WHERE user_id = $1 AND topic_tag = $2`, u, s.Survivor, s.Retired); err != nil {
				return err
			}
			if err := exec("move reviews back", `UPDATE completions SET subject_id = $3, metadata = metadata - 'merge_batch' - 'merged_from'
				WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, u, s.Survivor, s.Retired); err != nil {
				return err
			}
			if err := exec("move due back", `UPDATE srs_items SET subject_id = $3 WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, u, s.Survivor, s.Retired); err != nil {
				return err
			}
			continue
		}
		t := hadSurvivor[u]
		if err := exec("restore survivor progress", `UPDATE user_problem_progress SET status = $3, solved_at = $4::timestamptz, notes = $5, is_starred = $6, no_revision = $7
			WHERE user_id = $1 AND topic_tag = $2`, u, s.Survivor, t.Status, t.SolvedAt, jsonOrEmpty(t.Notes), t.IsStarred, t.NoRevision); err != nil {
			return err
		}
		if err := exec("restore retired progress", `INSERT INTO user_problem_progress (user_id, topic_tag, status, solved_at, notes, is_starred, no_revision)
			VALUES ($1, $2, $3, $4::timestamptz, $5, $6, $7) ON CONFLICT (user_id, topic_tag) DO NOTHING`,
			u, s.Retired, p.Status, p.SolvedAt, jsonOrEmpty(p.Notes), p.IsStarred, p.NoRevision); err != nil {
			return err
		}
		if err := exec("move merged reviews back", `UPDATE completions SET subject_id = $3, metadata = metadata - 'merge_batch' - 'merged_from'
			WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2 AND metadata->>'merge_batch' = $4`, u, s.Survivor, s.Retired, batch); err != nil {
			return err
		}
		if err := renumberReviews(ctx, tx, []string{u}, s.Survivor); err != nil {
			return err
		}
		if err := renumberReviews(ctx, tx, []string{u}, s.Retired); err != nil {
			return err
		}
		for _, tag := range []string{s.Survivor, s.Retired} {
			var err error
			if due, ok := srsOf[[2]string{u, tag}]; ok {
				err = exec("restore due", `INSERT INTO srs_items (user_id, subject_type, subject_id, source_type, due_at)
					VALUES ($1, 'problem', $2, 'problem', $3::timestamptz)
					ON CONFLICT (user_id, subject_id) WHERE subject_type = 'problem' DO UPDATE SET due_at = EXCLUDED.due_at`, u, tag, due.DueAt)
			} else {
				err = exec("clear due", `DELETE FROM srs_items WHERE user_id = $1 AND subject_type = 'problem' AND subject_id = $2`, u, tag)
			}
			if err != nil {
				return err
			}
		}
	}

	survivorAcks := map[[2]string]bool{}
	for _, a := range s.Acks {
		if a.TopicTag == s.Survivor {
			survivorAcks[[2]string{a.UserID, a.PathID}] = true
		}
	}
	for _, a := range s.Acks {
		if a.TopicTag != s.Retired {
			continue
		}
		if !survivorAcks[[2]string{a.UserID, a.PathID}] {
			if err := exec("drop moved confirmation", `DELETE FROM path_item_acks WHERE user_id = $1 AND path_id = $2 AND topic_tag = $3`, a.UserID, a.PathID, s.Survivor); err != nil {
				return err
			}
		}
		if err := exec("restore confirmation", `INSERT INTO path_item_acks (user_id, path_id, topic_tag, acked_at) VALUES ($1, $2, $3, $4::timestamptz) ON CONFLICT DO NOTHING`,
			a.UserID, a.PathID, s.Retired, a.AckedAt); err != nil {
			return err
		}
	}
	return exec("retag mistakes back", `UPDATE learning_annotations SET meta = jsonb_set(meta, '{topic_tag}', to_jsonb($1::text)) WHERE id::text = ANY($2)`,
		s.Retired, s.Annotations)
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("[]")
	}
	return b
}

func jsonOrEmpty(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}

func (s *Service) Undo(ctx context.Context, userID, batch string) error {
	if _, err := uuid.Parse(batch); err != nil {
		return ErrBatchNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("dedupe: undo: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	rows, err := tx.Query(ctx,
		`SELECT ref_type, snapshot FROM knowledge_versions
		  WHERE batch_id = $1 AND user_id = $2 AND action = 'merge' ORDER BY created_at, id FOR UPDATE`, batch, userID)
	if err != nil {
		return fmt.Errorf("dedupe: undo: load: %w", err)
	}
	type snapRow struct {
		ref  string
		snap json.RawMessage
	}
	snaps, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (snapRow, error) {
		var x snapRow
		err := r.Scan(&x.ref, &x.snap)
		return x, err
	})
	if err != nil {
		return fmt.Errorf("dedupe: undo: load: %w", err)
	}
	if len(snaps) == 0 {
		return ErrBatchNotFound
	}
	if err := checkNoLaterMerge(ctx, tx, userID, batch); err != nil {
		return err
	}
	var entrySnaps []entrySnap
	for _, x := range snaps {
		switch x.ref {
		case RefEntry:
			var e entrySnap
			if err := json.Unmarshal(x.snap, &e); err != nil {
				return fmt.Errorf("dedupe: undo: decode: %w", err)
			}
			entrySnaps = append(entrySnaps, e)
		case RefPathItem:
			var it itemSnap
			if err := json.Unmarshal(x.snap, &it); err != nil {
				return fmt.Errorf("dedupe: undo: decode: %w", err)
			}
			if err := undoItems(ctx, tx, batch, it); err != nil {
				return err
			}
		case RefCategory:
			var c categorySnapshot
			if err := json.Unmarshal(x.snap, &c); err != nil {
				return fmt.Errorf("dedupe: undo: decode: %w", err)
			}
			if err := undoCategories(ctx, tx, userID, c); err != nil {
				return err
			}
		}
	}
	if err := undoEntries(ctx, tx, userID, entrySnaps); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM knowledge_versions WHERE batch_id = $1 AND user_id = $2 AND action = 'merge'`, batch, userID); err != nil {
		return fmt.Errorf("dedupe: undo: clear: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE duplicate_candidates SET status = 'pending', decided_at = NULL, merge_batch = NULL WHERE merge_batch = $1 AND user_id = $2`,
		batch, userID); err != nil {
		return fmt.Errorf("dedupe: undo: reopen: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("dedupe: undo: commit: %w", err)
	}
	return nil
}

func checkNoLaterMerge(ctx context.Context, tx pgx.Tx, userID, batch string) error {
	var later bool
	err := tx.QueryRow(ctx,
		`WITH mine AS (
		   SELECT ref_id, snapshot->>'survivor' AS survivor, snapshot->>'retired' AS retired, snapshot->'from' AS cats, created_at
		     FROM knowledge_versions WHERE batch_id = $2 AND user_id = $1 AND action = 'merge')
		 SELECT EXISTS (
		   SELECT 1 FROM knowledge_versions l, mine m
		    WHERE l.user_id = $1 AND l.action = 'merge' AND l.batch_id <> $2 AND l.created_at > m.created_at
		      AND (l.ref_id = m.ref_id
		        OR l.snapshot->>'survivor' IN (m.survivor, m.retired) OR l.snapshot->>'retired' IN (m.survivor, m.retired)
		        OR l.snapshot->'from' ? m.ref_id
		        OR (jsonb_typeof(m.cats) = 'array' AND m.cats ? l.ref_id)))`,
		userID, batch).Scan(&later)
	if err != nil {
		return fmt.Errorf("dedupe: undo: check later merges: %w", err)
	}
	if later {
		return ErrUndoLater
	}
	return nil
}
