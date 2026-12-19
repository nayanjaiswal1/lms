package knowledge

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/nayanjaiswal1/kit/db"
)

var ErrDuplicate = errors.New("knowledge: duplicate section")

const (
	MaxSectionOps = 100

	recentAttemptLimit = 20
	mistakeLimit       = 20
	clientLimit        = 20
	maxSearchRunes     = 80
	trendWindow        = 7 * 24 * time.Hour
)

const (
	ViewEdit     = "edit"
	ViewRead     = "read"
	GroupSubject = "subject"
	GroupStatus  = "status"
	GroupPath    = "path"
)

var (
	notebookViews  = []string{ViewEdit, ViewRead}
	notebookGroups = []string{GroupSubject, GroupStatus, GroupPath}
)

const (
	TrendWorsening = "worsening"
	TrendStable    = "stable"
	TrendImproving = "improving"
)

var statusUrgency = []Status{StatusStuck, StatusGap, StatusLearning, StatusNew, StatusTaught, StatusFixed, StatusMastered, StatusKnown, StatusSuppressed}

func statusUrgencyStrings() []string {
	out := make([]string, len(statusUrgency))
	for i, s := range statusUrgency {
		out[i] = string(s)
	}
	return out
}

type ConceptSummary struct {
	Subject      string     `json:"subject"`
	Concept      string     `json:"concept"`
	Status       Status     `json:"status"`
	Level        int        `json:"level"`
	SectionCount int        `json:"section_count"`
	DueCount     int        `json:"due_count"`
	WeakCount    int        `json:"weak_count"`
	LastActivity *time.Time `json:"last_activity"`
	Path         string     `json:"path"`
	Label        string     `json:"label"`
}

type ConceptPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor,omitempty"`
}

type SectionView struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Position  int       `json:"position"`
	Source    string    `json:"source"`
	ConnID    string    `json:"conn_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ClientStats struct {
	Client   string    `json:"client"`
	Attempts int       `json:"attempts"`
	Hits     int       `json:"hits"`
	Misses   int       `json:"misses"`
	HitRate  float64   `json:"hit_rate"`
	Level    int       `json:"level"`
	LastAt   time.Time `json:"last_at"`
}

type AttemptView struct {
	ID         string    `json:"id"`
	Point      string    `json:"point"`
	Outcome    string    `json:"outcome"`
	Level      int       `json:"level"`
	Quality    int       `json:"quality"`
	Source     string    `json:"source"`
	Client     string    `json:"client"`
	ErrSig     string    `json:"err_sig"`
	OccurredAt time.Time `json:"occurred_at"`
}

type MistakeGroup struct {
	Point   string    `json:"point"`
	Label   string    `json:"label"`
	ErrType string    `json:"err_type"`
	ErrSig  string    `json:"err_sig"`
	Count   int       `json:"count"`
	LastAt  time.Time `json:"last_at"`
	Trend   string    `json:"trend"`
}

type ConceptDetail struct {
	Concept  string         `json:"concept"`
	Label    string         `json:"label"`
	Subject  string         `json:"subject"`
	Status   Status         `json:"status"`
	Level    int            `json:"level"`
	Sections []SectionView  `json:"sections"`
	Points   []PointState   `json:"points"`
	Due      []PointState   `json:"due"`
	Clients  []ClientStats  `json:"clients"`
	Attempts []AttemptView  `json:"attempts"`
	Mistakes []MistakeGroup `json:"mistakes"`
	Paths    []ConceptPath  `json:"paths"`
}

func trendOf(recent, previous int) string {
	switch {
	case recent > previous:
		return TrendWorsening
	case recent < previous:
		return TrendImproving
	}
	return TrendStable
}

const conceptsCTE = `WITH pts AS (
  SELECT (array_agg(s.cluster_key ORDER BY s.ref))[1] AS subject, s.concept_key,
         (count(*) FILTER (WHERE s.status IN ('gap','stuck')))::int AS weak,
         (count(*) FILTER (WHERE i.due_at <= $2))::int AS due,
         COALESCE(round(avg(s.level)), 0)::int AS level,
         (array_agg(s.status ORDER BY array_position($3::text[], s.status)))[1] AS status,
         max(s.last_seen_at) AS seen
    FROM user_concept_state s
    LEFT JOIN srs_items i ON i.user_id = s.user_id AND i.subject_type = 'point' AND i.subject_id = s.concept_key || '/' || s.point_key
   WHERE s.user_id = $1 GROUP BY s.concept_key),
secs AS (
  SELECT concept_key, min(subject) AS subject, count(*)::int AS n, max(GREATEST(created_at, updated_at)) AS at
    FROM concept_sections WHERE user_id = $1 GROUP BY 1),
c AS (
  SELECT COALESCE(p.subject, s.subject) AS subject, COALESCE(p.concept_key, s.concept_key) AS concept_key,
         COALESCE(p.status, 'new') AS status, COALESCE(p.level, 0) AS level, COALESCE(s.n, 0) AS sections,
         COALESCE(p.due, 0) AS due, COALESCE(p.weak, 0) AS weak, GREATEST(p.seen, s.at) AS last_activity
    FROM pts p FULL JOIN secs s ON s.concept_key = p.concept_key)`

func encodeCursor(parts ...string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(parts, "\x00")))
}

func decodeCursor(cursor string, n int) ([]string, error) {
	if cursor == "" {
		return make([]string, n), nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	parts := strings.Split(string(b), "\x00")
	if err != nil || len(parts) != n {
		return nil, fmt.Errorf("%w: bad cursor", ErrInvalid)
	}
	return parts, nil
}

func clampLimit(limit int) int {
	return min(max(limit, 1), maxPageSize)
}

func nonNilSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func finishPage[T any](items []T, limit int, cursorOf func(T) string) ConceptPage[T] {
	page := ConceptPage[T]{Items: nonNilSlice(items)}
	if len(items) > limit {
		page.Items = items[:limit]
		page.NextCursor = cursorOf(items[limit-1])
	}
	return page
}

func (s *Service) Concepts(ctx context.Context, userID, subject, q, cursor string, limit int) (ConceptPage[ConceptSummary], error) {
	after, err := decodeCursor(cursor, 2)
	if err != nil {
		return ConceptPage[ConceptSummary]{}, err
	}
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) > maxSearchRunes {
		return ConceptPage[ConceptSummary]{}, fmt.Errorf("%w: search is too long", ErrInvalid)
	}
	limit = clampLimit(limit)
	rows, err := s.pool.Query(ctx, conceptsCTE+`
SELECT subject, concept_key, status, level, sections, due, weak, last_activity,
       COALESCE((SELECT p.name FROM path_items si
                   JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $1
                   JOIN paths p ON p.id = si.path_id AND p.deleted_at IS NULL
                  WHERE si.topic_key = c.concept_key
                  ORDER BY up.added_at, p.id LIMIT 1), ''),
       COALESCE(CASE WHEN c.concept_key ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
                     THEN (SELECT si.title FROM path_items si WHERE si.topic_key = c.concept_key ORDER BY si.order_index LIMIT 1) END,
                c.concept_key)
  FROM c
 WHERE ($4 = '' OR subject = $4)
   AND ($5 = '' OR concept_key ILIKE '%' || $5 || '%' ESCAPE E'\\')
   AND (subject, concept_key) > ($6, $7)
 ORDER BY subject, concept_key LIMIT $8`,
		userID, s.now(), statusUrgencyStrings(), subject, likeEscaper.Replace(q), after[0], after[1], limit+1)
	if err != nil {
		return ConceptPage[ConceptSummary]{}, fmt.Errorf("knowledge concepts: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[ConceptSummary])
	if err != nil {
		return ConceptPage[ConceptSummary]{}, fmt.Errorf("knowledge concepts: %w", err)
	}
	return finishPage(items, limit, func(x ConceptSummary) string { return encodeCursor(x.Subject, x.Concept) }), nil
}

func (s *Service) Concept(ctx context.Context, userID, concept string) (ConceptDetail, error) {
	points, err := s.repo.ListPoints(ctx, userID, PointFilter{Concept: concept}, maxPageSize, 0)
	if err != nil {
		return ConceptDetail{}, err
	}
	sections, err := s.repo.sections(ctx, s.pool, userID, concept)
	if err != nil {
		return ConceptDetail{}, err
	}
	linked, err := s.repo.conceptPaths(ctx, s.pool, userID, concept)
	if err != nil {
		return ConceptDetail{}, err
	}
	if len(points) == 0 && len(sections) == 0 && len(linked) == 0 {
		return ConceptDetail{}, ErrNotFound
	}
	d := ConceptDetail{Concept: concept, Label: conceptLabel(concept, linked), Status: StatusNew, Sections: sections, Points: points, Due: []PointState{}, Paths: linked}
	if len(points) > 0 || len(sections) > 0 {
		if d.Subject, err = s.repo.conceptSubject(ctx, s.pool, userID, concept); err != nil {
			return ConceptDetail{}, err
		}
	} else {
		d.Subject = linked[0].Name
	}
	now, sum := s.now(), 0
	for i, p := range points {
		sum += p.Level
		if i == 0 || slices.Index(statusUrgency, p.Status) < slices.Index(statusUrgency, d.Status) {
			d.Status = p.Status
		}
		if !p.DueAt.IsZero() && !p.DueAt.After(now) {
			d.Due = append(d.Due, p)
		}
	}
	if len(points) > 0 {
		d.Level = (2*sum + len(points)) / (2 * len(points))
	}
	if d.Clients, err = s.repo.clientStats(ctx, userID, concept); err != nil {
		return ConceptDetail{}, err
	}
	if d.Attempts, err = s.repo.recentAttempts(ctx, userID, concept); err != nil {
		return ConceptDetail{}, err
	}
	if d.Mistakes, err = s.repo.mistakeGroups(ctx, userID, concept, now); err != nil {
		return ConceptDetail{}, err
	}
	return d, nil
}

func (r *Repo) sections(ctx context.Context, q querier, userID, concept string) ([]SectionView, error) {
	rows, err := q.Query(ctx, `SELECT id::text, kind, title, body, position, source, COALESCE(conn_id, ''), created_at, updated_at
		FROM concept_sections WHERE user_id = $1 AND concept_key = $2 ORDER BY position, created_at, id`, userID, concept)
	if err != nil {
		return nil, fmt.Errorf("sections: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SectionView])
	if err != nil {
		return nil, fmt.Errorf("sections: %w", err)
	}
	return nonNilSlice(out), nil
}

func (r *Repo) clientStats(ctx context.Context, userID, concept string) ([]ClientStats, error) {
	rows, err := r.pool.Query(ctx, `SELECT COALESCE(conn_id, source), count(*)::int,
		       (count(*) FILTER (WHERE outcome = 'hit'))::int, (count(*) FILTER (WHERE outcome = 'miss'))::int,
		       COALESCE(max(level), 0)::int, max(occurred_at)
		  FROM concept_attempts WHERE user_id = $1 AND concept_key = $2 AND voided_at IS NULL
		 GROUP BY 1 ORDER BY max(occurred_at) DESC LIMIT $3`, userID, concept, clientLimit)
	if err != nil {
		return nil, fmt.Errorf("client stats: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ClientStats, error) {
		var c ClientStats
		err := row.Scan(&c.Client, &c.Attempts, &c.Hits, &c.Misses, &c.Level, &c.LastAt)
		if graded := c.Hits + c.Misses; graded > 0 {
			c.HitRate = float64(c.Hits) / float64(graded)
		}
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("client stats: %w", err)
	}
	return nonNilSlice(out), nil
}

func (r *Repo) recentAttempts(ctx context.Context, userID, concept string) ([]AttemptView, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, point_key, outcome, level::int, quality::int, source, COALESCE(conn_id, source),
		       COALESCE(err_sig, ''), occurred_at
		  FROM concept_attempts WHERE user_id = $1 AND concept_key = $2 AND voided_at IS NULL
		 ORDER BY occurred_at DESC, id LIMIT $3`, userID, concept, recentAttemptLimit)
	if err != nil {
		return nil, fmt.Errorf("recent attempts: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[AttemptView])
	if err != nil {
		return nil, fmt.Errorf("recent attempts: %w", err)
	}
	return nonNilSlice(out), nil
}

func (r *Repo) mistakeGroups(ctx context.Context, userID, concept string, now time.Time) ([]MistakeGroup, error) {
	rows, err := r.pool.Query(ctx, `SELECT a.point_key, COALESCE(min(s.label), a.point_key), COALESCE(a.err_type, ''), COALESCE(a.err_sig, ''),
		       count(*)::int, max(a.occurred_at),
		       (count(*) FILTER (WHERE a.occurred_at > $3))::int,
		       (count(*) FILTER (WHERE a.occurred_at <= $3 AND a.occurred_at > $4))::int
		  FROM concept_attempts a
		  LEFT JOIN user_concept_state s ON s.user_id = a.user_id AND s.concept_key = a.concept_key AND s.point_key = a.point_key
		 WHERE a.user_id = $1 AND a.concept_key = $2 AND a.voided_at IS NULL AND a.outcome = 'miss'
		 GROUP BY a.point_key, COALESCE(a.err_type, ''), COALESCE(a.err_sig, '')
		 ORDER BY max(a.occurred_at) DESC LIMIT $5`,
		userID, concept, now.Add(-trendWindow), now.Add(-2*trendWindow), mistakeLimit)
	if err != nil {
		return nil, fmt.Errorf("mistake groups: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (MistakeGroup, error) {
		var m MistakeGroup
		var recent, previous int
		err := row.Scan(&m.Point, &m.Label, &m.ErrType, &m.ErrSig, &m.Count, &m.LastAt, &recent, &previous)
		m.Trend = trendOf(recent, previous)
		return m, err
	})
	if err != nil {
		return nil, fmt.Errorf("mistake groups: %w", err)
	}
	return nonNilSlice(out), nil
}

type SectionPatch struct {
	ID    string  `json:"id"`
	Kind  *string `json:"kind"`
	Title *string `json:"title"`
	Body  *string `json:"body"`
}

type SectionsEdit struct {
	Edits  []SectionPatch `json:"edits"`
	Delete []string       `json:"delete"`
	Order  []string       `json:"order"`
}

func (e SectionsEdit) validate() error {
	if len(e.Edits) == 0 && len(e.Delete) == 0 && len(e.Order) == 0 {
		return fmt.Errorf("%w: nothing to change", ErrInvalid)
	}
	if len(e.Edits) > MaxSectionOps || len(e.Delete) > MaxSectionOps || len(e.Order) > MaxSectionOps {
		return fmt.Errorf("%w: at most %d entries per list", ErrInvalid, MaxSectionOps)
	}
	ids := append(slices.Clone(e.Delete), e.Order...)
	for _, p := range e.Edits {
		ids = append(ids, p.ID)
	}
	for _, id := range ids {
		if _, err := uuid.Parse(id); err != nil {
			return fmt.Errorf("%w: bad section id", ErrInvalid)
		}
	}
	if sorted := slices.Sorted(slices.Values(e.Order)); len(slices.Compact(sorted)) != len(sorted) {
		return fmt.Errorf("%w: order repeats an id", ErrInvalid)
	}
	for _, p := range e.Edits {
		switch {
		case p.Kind == nil && p.Title == nil && p.Body == nil:
			return fmt.Errorf("%w: edit changes nothing", ErrInvalid)
		case p.Kind != nil && !slices.Contains(SectionKinds, *p.Kind):
			return fmt.Errorf("%w: kind must be one of %s", ErrInvalid, strings.Join(SectionKinds, ", "))
		case p.Title != nil && !runesBetween(*p.Title, MaxSectionTitleRunes):
			return fmt.Errorf("%w: title must be 1-%d characters", ErrInvalid, MaxSectionTitleRunes)
		case p.Body != nil && !runesBetween(*p.Body, MaxSectionBodyRunes):
			return fmt.Errorf("%w: body must be 1-%d characters", ErrInvalid, MaxSectionBodyRunes)
		}
	}
	return nil
}

func runesBetween(s string, hi int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= hi
}

func (s *Service) EditSections(ctx context.Context, userID, concept string, e SectionsEdit) ([]SectionView, error) {
	if err := e.validate(); err != nil {
		return nil, err
	}
	var out []SectionView
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockConcept(ctx, tx, userID, concept); err != nil {
			return err
		}
		for _, id := range e.Delete {
			if err := s.repo.deleteSection(ctx, tx, userID, concept, id); err != nil {
				return err
			}
		}
		for _, p := range e.Edits {
			if err := s.repo.patchSection(ctx, tx, userID, concept, p); err != nil {
				return err
			}
		}
		if len(e.Order) > 0 {
			if err := s.repo.orderSections(ctx, tx, userID, concept, e.Order); err != nil {
				return err
			}
		}
		var err error
		out, err = s.repo.sections(ctx, tx, userID, concept)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("knowledge edit sections: %w", err)
	}
	return out, nil
}

func (r *Repo) deleteSection(ctx context.Context, q querier, userID, concept, id string) error {
	var got string
	err := q.QueryRow(ctx, `DELETE FROM concept_sections WHERE id = $1::uuid AND user_id = $2 AND concept_key = $3 RETURNING id::text`,
		id, userID, concept).Scan(&got)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete section: %w", err)
	}
	return nil
}

func (s *Service) DeleteSection(ctx context.Context, userID, concept, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: bad section id", ErrInvalid)
	}
	if err := s.repo.deleteSection(ctx, s.pool, userID, concept, id); err != nil {
		return fmt.Errorf("knowledge delete section: %w", err)
	}
	return nil
}

func (r *Repo) patchSection(ctx context.Context, tx pgx.Tx, userID, concept string, p SectionPatch) error {
	trim := func(s *string) *string {
		if s == nil {
			return nil
		}
		t := strings.TrimSpace(*s)
		return &t
	}
	body := trim(p.Body)
	var fp *string
	if body != nil {
		f := Fingerprint(*body)
		fp = &f
	}
	var id string
	err := tx.QueryRow(ctx, `UPDATE concept_sections SET kind = COALESCE($4::text, kind), title = COALESCE($5::text, title),
		       body = COALESCE($6::text, body), fingerprint = CASE WHEN kind = 'note' THEN fingerprint ELSE COALESCE($7::text, fingerprint) END, updated_at = now()
		 WHERE id = $1::uuid AND user_id = $2 AND concept_key = $3
		 RETURNING id::text`, p.ID, userID, concept, p.Kind, trim(p.Title), body, fp).Scan(&id)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case db.IsUniqueViolation(err):
		return ErrDuplicate
	}
	return fmt.Errorf("patch section: %w", err)
}

func (r *Repo) orderSections(ctx context.Context, tx pgx.Tx, userID, concept string, ids []string) error {
	if _, err := tx.Exec(ctx, `UPDATE concept_sections SET position = position + $3
		WHERE user_id = $1 AND concept_key = $2 AND id <> ALL($4::uuid[])`, userID, concept, len(ids), ids); err != nil {
		return fmt.Errorf("order sections: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE concept_sections s SET position = o.idx - 1
		FROM unnest($3::uuid[]) WITH ORDINALITY AS o(id, idx)
		WHERE s.id = o.id AND s.user_id = $1 AND s.concept_key = $2`, userID, concept, ids)
	if err != nil {
		return fmt.Errorf("order sections: %w", err)
	}
	if int(tag.RowsAffected()) != len(ids) {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE concept_sections s SET position = r.n
		FROM (SELECT id, row_number() OVER (ORDER BY position, created_at, id) - 1 AS n
		        FROM concept_sections WHERE user_id = $1 AND concept_key = $2) r
		WHERE s.id = r.id`, userID, concept); err != nil {
		return fmt.Errorf("order sections: %w", err)
	}
	return nil
}

func lockConcept(ctx context.Context, tx pgx.Tx, userID, concept string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		fmt.Sprintf("ks:%s:%d:%s", userID, len(concept), concept)); err != nil {
		return fmt.Errorf("lock concept: %w", err)
	}
	return nil
}

type NotebookPrefs struct {
	View  string `json:"view"`
	Group string `json:"group"`
}

func (s *Service) SaveNotebookPrefs(ctx context.Context, userID string, p NotebookPrefs) (NotebookPrefs, error) {
	if p.View == "" || p.Group == "" {
		return NotebookPrefs{}, fmt.Errorf("%w: view and group are required", ErrInvalid)
	}
	if err := (Prefs{NotebookView: p.View, NotebookGroup: p.Group}).validateNotebook(); err != nil {
		return NotebookPrefs{}, err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO user_profiles (user_id, learning)
		VALUES ($1, jsonb_build_object('notebook_view', $2::text, 'notebook_group', $3::text))
		ON CONFLICT (user_id) DO UPDATE SET learning = COALESCE(user_profiles.learning, '{}'::jsonb) || EXCLUDED.learning`,
		userID, p.View, p.Group); err != nil {
		return NotebookPrefs{}, fmt.Errorf("knowledge save notebook prefs: %w", err)
	}
	return p, nil
}

func conceptLabel(concept string, linked []ConceptPath) string {
	if _, err := uuid.Parse(concept); err == nil && len(linked) > 0 && linked[0].Title != "" {
		return linked[0].Title
	}
	return concept
}
