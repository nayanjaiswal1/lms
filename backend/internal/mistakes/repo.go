package mistakes

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/knowledge"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

const createSQL = `INSERT INTO learning_annotations (user_id, source_type, source_id, annotation_type, text, meta)
	 VALUES ($1, 'module', $2, 'mistake', $3, $4::jsonb)
	 RETURNING id, user_id, text, created_at`

func (r *Repo) CreateManyTx(ctx context.Context, tx pgx.Tx, userID string, reqs []LogRequest) ([]Entry, error) {
	batch := &pgx.Batch{}
	for _, req := range reqs {
		meta := map[string]interface{}{
			"category":       req.Category,
			"corrected_text": req.CorrectedText,
			"sub_topic":      req.SubTopic,
		}
		if req.PathID != nil {
			meta["path_id"] = *req.PathID
		}
		if req.Subject != nil {
			meta["subject"] = *req.Subject
		}
		if req.TopicTag != nil {
			meta["topic_tag"] = *req.TopicTag
		}
		metaBytes, err := json.Marshal(meta)
		if err != nil {
			return nil, fmt.Errorf("mistakes: marshal meta: %w", err)
		}
		batch.Queue(createSQL, userID, req.SourceModuleID, req.OriginalText, metaBytes)
	}
	br := tx.SendBatch(ctx, batch)
	entries := make([]Entry, 0, len(reqs))
	for _, req := range reqs {
		var e Entry
		if err := br.QueryRow().Scan(&e.ID, &e.UserID, &e.OriginalText, &e.CreatedAt); err != nil {
			_ = br.Close()
			return nil, fmt.Errorf("mistakes: create: %w", err)
		}
		e.Category = req.Category
		e.CorrectedText = req.CorrectedText
		e.SubTopic = req.SubTopic
		e.SourceModuleID = req.SourceModuleID
		e.PathID = req.PathID
		e.Subject = req.Subject
		e.TopicTag = req.TopicTag
		e.Status = StatusNew
		entries = append(entries, e)
	}
	if err := br.Close(); err != nil {
		return nil, fmt.Errorf("mistakes: create: %w", err)
	}
	return entries, nil
}

const MasteredIntervalDays = 21

var statusDerivationCTE = fmt.Sprintf(`
	WITH ordered AS (
		SELECT la.*,
		       (la.meta->>'category')::text AS category,
		       (la.meta->>'path_id')::text AS path_id,
		       (la.meta->>'subject')::text AS subject,
		       (la.meta->>'topic_tag')::text AS topic_tag,
		       COALESCE(la.meta->>'sub_topic', '') AS sub_topic,
		       ROW_NUMBER() OVER (PARTITION BY `+categoryKeySQL(spotSQL("la."))+` ORDER BY la.created_at) AS rn,
		       LAG(la.created_at)    OVER (PARTITION BY `+categoryKeySQL(spotSQL("la."))+` ORDER BY la.created_at) AS prev_created_at,
		       LAG(la.created_at, 2) OVER (PARTITION BY `+categoryKeySQL(spotSQL("la."))+` ORDER BY la.created_at) AS prev_prev_created_at,
		       (c.interval_days >= %[1]d OR fp.at IS NOT NULL) AS mastered,
		       COALESCE(CASE WHEN c.interval_days >= %[1]d THEN c.last_reviewed_at END, fp.at) AS mastered_at
		FROM learning_annotations la
		LEFT JOIN srs_items c ON c.annotation_id = la.id
		LEFT JOIN LATERAL (
			SELECT s.updated_at AS at FROM concept_attempts a
			JOIN user_concept_state s ON s.user_id = a.user_id AND s.concept_key = a.concept_key AND s.point_key = a.point_key
			WHERE a.user_id = la.user_id AND a.idem_key = '`+knowledge.IdemMistake+`' || la.id::text
			  AND s.status IN ('`+string(knowledge.StatusFixed)+`', '`+string(knowledge.StatusMastered)+`', '`+string(knowledge.StatusKnown)+`')
			  AND `+features.UserFeatureSQL("$1", knowledge.FeatureKey)+`
			LIMIT 1
		) fp ON true
		WHERE la.user_id = $1 AND la.annotation_type = 'mistake'
	)
	SELECT id, user_id, category, text, (meta->>'corrected_text')::text AS corrected_text, source_id, mastered_at, created_at, path_id, subject, topic_tag, sub_topic,
	       CASE
	         WHEN mastered THEN '`+StatusResolved+`'
	         WHEN rn = 1 THEN '`+StatusNew+`'
	         WHEN prev_prev_created_at IS NULL THEN '`+StatusRecurring+`'
	         WHEN (created_at - prev_created_at) <= (prev_created_at - prev_prev_created_at) THEN '`+StatusRecurring+`'
	         ELSE '`+StatusImproving+`'
	       END AS status
	FROM ordered`, MasteredIntervalDays)

// spotSQL names what a weak spot is about: its point, else its topic, else the category within its subject,
// so "wrong concept" stops lumping unrelated topics together.
func spotSQL(prefix string) string {
	if prefix != "" {
		return "COALESCE(NULLIF(" + prefix + "meta->>'sub_topic', ''), NULLIF(" + prefix + "meta->>'topic_tag', ''), " + prefix + "meta->>'category' || ' in ' || NULLIF(" + prefix + "meta->>'subject', ''), " + prefix + "meta->>'category')"
	}
	return "COALESCE(NULLIF(sub_topic, ''), NULLIF(topic_tag, ''), category || ' in ' || NULLIF(subject, ''), category)"
}

func categoryKeySQL(col string) string {
	return "COALESCE(NULLIF(regexp_replace(lower(" + col + "), '[^[:alnum:]]+', '', 'g'), ''), lower(" + col + "))"
}

func (r *Repo) List(ctx context.Context, userID string, f ListFilter) ([]Entry, error) {
	query := statusDerivationCTE
	args := []any{userID}

	outerHasWhere := false
	addFilter := func(clause string, arg any) {
		args = append(args, arg)
		if outerHasWhere {
			query += fmt.Sprintf(" AND %s $%d", clause, len(args))
		} else {
			query += fmt.Sprintf(" WHERE %s $%d", clause, len(args))
			outerHasWhere = true
		}
	}
	if f.Category != nil {
		addFilter("category =", *f.Category)
	}
	if f.PathID != nil {
		addFilter("path_id =", *f.PathID)
	}
	if f.TopicTag != nil {
		addFilter("topic_tag =", *f.TopicTag)
	}
	if f.Subject != nil {
		addFilter("subject =", *f.Subject)
	}
	if f.PointRef != nil {
		addFilter("id::text IN (SELECT substr(a.idem_key, "+strconv.Itoa(len(knowledge.IdemMistake)+1)+`) FROM concept_attempts a
			JOIN user_concept_state s ON s.user_id = a.user_id AND s.concept_key = a.concept_key AND s.point_key = a.point_key
			WHERE a.user_id = $1 AND a.idem_key LIKE '`+knowledge.IdemMistake+`%' AND s.ref =`, *f.PointRef)
		query += ")"
	}
	if f.From != nil {
		addFilter("created_at >=", *f.From)
	}
	if f.To != nil {
		addFilter("created_at <=", *f.To)
	}
	limit := f.Limit
	if limit <= 0 || limit > MaxListLimit {
		limit = DefaultListLimit
	}
	args = append(args, limit, max(0, f.Offset))
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mistakes: list: %w", err)
	}
	defer rows.Close()

	out := []Entry{}
	for rows.Next() {
		var e Entry
		var correctedText *string
		if err := rows.Scan(&e.ID, &e.UserID, &e.Category, &e.OriginalText, &correctedText,
			&e.SourceModuleID, &e.ResolvedAt, &e.CreatedAt, &e.PathID, &e.Subject, &e.TopicTag, &e.SubTopic, &e.Status); err != nil {
			return nil, fmt.Errorf("mistakes: scan entry: %w", err)
		}
		if correctedText != nil {
			e.CorrectedText = *correctedText
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) Summary(ctx context.Context, userID string, f ListFilter) ([]CategorySummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT (meta->>'category')::text as category,
		        COUNT(*),
		        MIN(created_at),
		        MAX(created_at),
		        COUNT(*) FILTER (WHERE created_at > now() - interval '7 days') AS recent,
		        COUNT(*) FILTER (WHERE created_at <= now() - interval '7 days' AND created_at > now() - interval '14 days') AS prior
		 FROM learning_annotations
		 WHERE user_id = $1 AND annotation_type = 'mistake'
		   AND ($2::text IS NULL OR meta->>'path_id' = $2)
		   AND ($3::text IS NULL OR meta->>'subject' = $3)
		 GROUP BY (meta->>'category')::text
		 ORDER BY COUNT(*) DESC`, userID, f.PathID, f.Subject)
	if err != nil {
		return nil, fmt.Errorf("mistakes: summary: %w", err)
	}
	defer rows.Close()

	out := []CategorySummary{}
	for rows.Next() {
		var s CategorySummary
		var recent, prior int
		if err := rows.Scan(&s.Category, &s.Total, &s.FirstOccurredAt, &s.LastOccurredAt, &recent, &prior); err != nil {
			return nil, fmt.Errorf("mistakes: scan summary: %w", err)
		}
		switch {
		case recent > prior:
			s.Trend = TrendWorsening
		case recent < prior:
			s.Trend = TrendImproving
		default:
			s.Trend = TrendStable
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) Delete(ctx context.Context, userID, entryID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM learning_annotations WHERE id = $1 AND user_id = $2 AND annotation_type = 'mistake'`,
		entryID, userID)
	if err != nil {
		return fmt.Errorf("mistakes: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const maxSnapLabels = 500

type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *Repo) Categories(ctx context.Context, q Queryer, userID string) ([]CategoryCount, error) {
	rows, err := q.Query(ctx,
		`SELECT meta->>'category', count(*) FROM learning_annotations
		  WHERE user_id = $1 AND annotation_type = 'mistake' AND COALESCE(meta->>'category', '') <> ''
		  GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT $2`, userID, maxSnapLabels)
	if err != nil {
		return nil, fmt.Errorf("mistakes: categories: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[CategoryCount])
	if err != nil {
		return nil, fmt.Errorf("mistakes: categories: %w", err)
	}
	return out, nil
}
