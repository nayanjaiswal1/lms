package adaptive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/skillgap"
	"github.com/mindforge/backend/internal/topics"
)

const (
	maxQuestions        = 20
	maxPerTopic         = 4
	minQuestions        = 5
	maxRemedialPerPath  = 5
	remedialMinutes     = 30
	evidenceDays        = 90
	minSkipQuestions    = 2
	defaultCooldownDays = 7
	remedialPrefix      = "review-"
)

var (
	ErrNotFound    = errors.New("adaptive: not found")
	ErrNoQuestions = errors.New("adaptive: not enough questions for a placement test")
	ErrBadTopics   = errors.New("adaptive: topics were not suggested")
)

type CooldownError struct{ Until time.Time }

func (e CooldownError) Error() string { return "adaptive: placement retake available later" }

type Settings struct {
	Expert       int `json:"expert"`
	Advanced     int `json:"advanced"`
	Intermediate int `json:"intermediate"`
	CooldownDays int `json:"cooldown_days"`
}

var defaultSettings = Settings{Expert: 85, Advanced: 70, Intermediate: 50, CooldownDays: defaultCooldownDays}

func (s Settings) Validate() map[string]string {
	fields := map[string]string{}
	if s.Intermediate < 1 || s.Intermediate >= s.Advanced || s.Advanced >= s.Expert || s.Expert > 100 {
		fields["expert"] = "Use rising scores from 1 to 100."
	}
	if s.CooldownDays < 0 || s.CooldownDays > 90 {
		fields["cooldown_days"] = "Use 0 to 90 days."
	}
	return fields
}

func (s Settings) level(pct float64) skillgap.Level {
	switch {
	case pct >= float64(s.Expert):
		return skillgap.Expert
	case pct >= float64(s.Advanced):
		return skillgap.Advanced
	case pct >= float64(s.Intermediate):
		return skillgap.Intermediate
	default:
		return skillgap.Beginner
	}
}

var levelPace = map[skillgap.Level]float64{
	skillgap.Beginner: 1, skillgap.Intermediate: 0.85, skillgap.Advanced: 0.7, skillgap.Expert: 0.5,
}

func (s *Service) Settings(ctx context.Context, orgID string) (Settings, error) {
	out := defaultSettings
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT placement FROM org_settings WHERE org_id = $1`, orgID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("adaptive: settings: %w", err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("adaptive: decode settings: %w", err)
	}
	return out, nil
}

func (s *Service) SaveSettings(ctx context.Context, orgID string, in Settings) error {
	if _, err := s.pool.Exec(ctx, `INSERT INTO org_settings (org_id, placement) VALUES ($1, $2)
		ON CONFLICT (org_id) DO UPDATE SET placement = EXCLUDED.placement, updated_at = now()`, orgID, in); err != nil {
		return fmt.Errorf("adaptive: save settings: %w", err)
	}
	return nil
}

type storedQuestion struct {
	ID        string `json:"id"`
	VersionID string `json:"version_id"`
	Tag       string `json:"tag"`
}

type Option struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type Question struct {
	ID       string   `json:"id"`
	Prompt   string   `json:"prompt"`
	Multiple bool     `json:"multiple"`
	Options  []Option `json:"options"`
}

type TopicScore struct {
	Tag     string `json:"tag"`
	Correct int    `json:"correct"`
	Total   int    `json:"total"`
}

func (t TopicScore) pct() float64 { return float64(t.Correct) / float64(max(t.Total, 1)) * 100 }

type SkipSuggestion struct {
	TopicTag string `json:"topic_tag"`
	Title    string `json:"title"`
	Topic    string `json:"topic"`
}

type Status struct {
	Available        bool             `json:"available"`
	Adaptive         bool             `json:"adaptive"`
	Percentage       *float64         `json:"percentage"`
	Level            *string          `json:"level"`
	TakenAt          *time.Time       `json:"taken_at"`
	RetakeAt         *time.Time       `json:"retake_at"`
	Topics           []TopicScore     `json:"topics"`
	Skippable        []SkipSuggestion `json:"skippable"`
	EstimatedMinutes int              `json:"estimated_minutes"`
}

const slugSQL = `trim(BOTH '-' FROM regexp_replace(lower(%s), '[^a-z0-9]+', '-', 'g'))`

var itemKeysSQL = `SELECT pi.id, pi.topic_key, ` + fmt.Sprintf(slugSQL, "k") + ` AS key FROM path_items pi
	CROSS JOIN LATERAL unnest(ARRAY[pi.topic_key, pi.title, pi.category] || pi.group_path) k
	WHERE pi.path_id = $1 AND k IS NOT NULL AND pi.topic_key NOT LIKE '` + remedialPrefix + `%'`

func (s *Service) membership(ctx context.Context, orgID, userID, pathID string) (adaptive, owned bool, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT up.adaptive, p.created_by = $2 AND NOT p.is_system AND NOT p.is_public
		        AND NOT EXISTS (SELECT 1 FROM user_paths o WHERE o.path_id = p.id AND o.user_id <> $2)
		 FROM user_paths up JOIN paths p ON p.id = up.path_id AND p.deleted_at IS NULL AND (p.org_id IS NULL OR p.org_id = $3)
		 WHERE up.path_id = $1 AND up.user_id = $2`, pathID, userID, orgID).Scan(&adaptive, &owned)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, ErrNotFound
	}
	if err != nil {
		return false, false, fmt.Errorf("adaptive: path membership: %w", err)
	}
	return adaptive, owned, nil
}

func (s *Service) SetAdaptive(ctx context.Context, userID, pathID string, on bool) error {
	tag, err := s.pool.Exec(ctx, `UPDATE user_paths SET adaptive = $3 WHERE path_id = $1 AND user_id = $2`, pathID, userID, on)
	if err != nil {
		return fmt.Errorf("adaptive: set opt-out: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) pick(ctx context.Context, orgID, pathID string) ([]storedQuestion, error) {
	rows, err := s.pool.Query(ctx,
		`WITH keys AS (`+itemKeysSQL+`),
		 matched AS (
		   SELECT DISTINCT ON (q.id) q.id, qv.id AS version_id, lower(t) AS tag
		   FROM questions q
		   JOIN question_versions qv ON qv.question_id = q.id AND qv.version = q.current_version
		   CROSS JOIN LATERAL unnest(q.tags) t
		   WHERE q.org_id = $2 AND q.type = 'mcq' AND q.status = 'active' AND `+fmt.Sprintf(slugSQL, "t")+` IN (SELECT key FROM keys WHERE key <> '')
		   ORDER BY q.id, t),
		 ranked AS (SELECT *, row_number() OVER (PARTITION BY tag ORDER BY random()) AS n FROM matched)
		 SELECT id::text, version_id::text, tag FROM ranked WHERE n <= $3 ORDER BY n, random() LIMIT $4`,
		pathID, orgID, maxPerTopic, maxQuestions)
	if err != nil {
		return nil, fmt.Errorf("adaptive: pick questions: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedQuestion])
	if err != nil {
		return nil, fmt.Errorf("adaptive: question rows: %w", err)
	}
	return out, nil
}

func (s *Service) contents(ctx context.Context, qs []storedQuestion) (map[string]json.RawMessage, error) {
	ids := make([]string, len(qs))
	for i, q := range qs {
		ids[i] = q.VersionID
	}
	rows, err := s.pool.Query(ctx, `SELECT id::text, content FROM question_versions WHERE id = ANY ($1::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("adaptive: question content: %w", err)
	}
	out := map[string]json.RawMessage{}
	var id string
	var content []byte
	if _, err := pgx.ForEachRow(rows, []any{&id, &content}, func() error { out[id] = slices.Clone(content); return nil }); err != nil {
		return nil, fmt.Errorf("adaptive: question content rows: %w", err)
	}
	return out, nil
}

func (s *Service) Start(ctx context.Context, orgID, userID, pathID string) ([]Question, error) {
	if _, _, err := s.membership(ctx, orgID, userID, pathID); err != nil {
		return nil, err
	}
	settings, err := s.Settings(ctx, orgID)
	if err != nil {
		return nil, err
	}
	last, err := s.last(ctx, userID, pathID)
	if err != nil {
		return nil, err
	}
	if last != nil {
		if until := last.at.AddDate(0, 0, settings.CooldownDays); s.now().Before(until) {
			return nil, CooldownError{Until: until}
		}
	}
	qs, err := s.pick(ctx, orgID, pathID)
	if err != nil {
		return nil, err
	}
	if len(qs) < minQuestions {
		return nil, ErrNoQuestions
	}
	var saved []storedQuestion
	if err := s.pool.QueryRow(ctx,
		`INSERT INTO placement_attempts (org_id, user_id, path_id, questions) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id, path_id) WHERE submitted_at IS NULL DO UPDATE SET path_id = EXCLUDED.path_id RETURNING questions`,
		orgID, userID, pathID, qs).Scan(&saved); err != nil {
		return nil, fmt.Errorf("adaptive: start placement: %w", err)
	}
	contents, err := s.contents(ctx, saved)
	if err != nil {
		return nil, err
	}
	out := make([]Question, 0, len(saved))
	for _, q := range saved {
		var c assessment.MCQContent
		if err := json.Unmarshal(contents[q.VersionID], &c); err != nil {
			return nil, fmt.Errorf("adaptive: decode question: %w", err)
		}
		view := Question{ID: q.ID, Prompt: c.Prompt, Multiple: c.Multiple, Options: make([]Option, len(c.Options))}
		for i, o := range c.Options {
			view.Options[i] = Option{ID: o.ID, Text: o.Text}
		}
		out = append(out, view)
	}
	return out, nil
}

func (s *Service) Submit(ctx context.Context, orgID, userID, pathID string, answers map[string][]string) (Status, error) {
	adaptive, owned, err := s.membership(ctx, orgID, userID, pathID)
	if err != nil {
		return Status{}, err
	}
	settings, err := s.Settings(ctx, orgID)
	if err != nil {
		return Status{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		var qs []storedQuestion
		err := tx.QueryRow(ctx, `SELECT id::text, questions FROM placement_attempts
			WHERE user_id = $1 AND path_id = $2 AND submitted_at IS NULL FOR UPDATE`, userID, pathID).Scan(&id, &qs)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("adaptive: load placement: %w", err)
		}
		contents, err := s.contents(ctx, qs)
		if err != nil {
			return err
		}
		scores, correct := []TopicScore{}, 0
		for _, q := range qs {
			answer, err := json.Marshal(map[string][]string{"selected": answers[q.ID]})
			if err != nil {
				return fmt.Errorf("adaptive: encode answer: %w", err)
			}
			ok, _, err := assessment.GradeMCQ(contents[q.VersionID], answer, 1)
			if err != nil {
				return fmt.Errorf("adaptive: grade placement: %w", err)
			}
			i := slices.IndexFunc(scores, func(t TopicScore) bool { return t.Tag == q.Tag })
			if i < 0 {
				scores = append(scores, TopicScore{Tag: q.Tag})
				i = len(scores) - 1
			}
			scores[i].Total++
			if ok {
				scores[i].Correct++
				correct++
			}
		}
		pct := math.Round(float64(correct)/float64(len(qs))*10000) / 100
		level := settings.level(pct).String()
		if _, err := tx.Exec(ctx, `UPDATE placement_attempts SET submitted_at = $5, percentage = $2, level = $3, topics = $4 WHERE id = $1`,
			id, pct, level, scores, s.now()); err != nil {
			return fmt.Errorf("adaptive: save placement: %w", err)
		}
		if !owned {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE paths SET skill_level = $2, updated_at = now() WHERE id = $1`, pathID, level); err != nil {
			return fmt.Errorf("adaptive: save level: %w", err)
		}
		if !adaptive {
			return nil
		}
		return addRemedial(ctx, tx, pathID, scores, settings)
	})
	if err != nil {
		return Status{}, err
	}
	return s.Status(ctx, orgID, userID, pathID)
}

func addRemedial(ctx context.Context, tx pgx.Tx, pathID string, scores []TopicScore, settings Settings) error {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM paths WHERE id = $1 FOR UPDATE`, pathID); err != nil {
		return fmt.Errorf("adaptive: lock path: %w", err)
	}
	for _, t := range scores {
		if t.pct() >= float64(settings.Intermediate) {
			continue
		}
		var at int
		err := tx.QueryRow(ctx,
			`WITH keys AS (`+itemKeysSQL+`)
			 SELECT min(pi.order_index) FROM path_items pi JOIN keys k ON k.id = pi.id
			 WHERE k.key = `+fmt.Sprintf(slugSQL, "$2::text")+`
			   AND NOT EXISTS (SELECT 1 FROM path_items r WHERE r.path_id = $1 AND r.topic_key = $3)
			   AND (SELECT count(*) FROM path_items r WHERE r.path_id = $1 AND r.topic_key LIKE '`+remedialPrefix+`%') < $4
			 HAVING min(pi.order_index) IS NOT NULL`,
			pathID, t.Tag, remedialPrefix+t.Tag, maxRemedialPerPath).Scan(&at)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return fmt.Errorf("adaptive: remedial position: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE path_items SET order_index = order_index + 1 WHERE path_id = $1 AND order_index >= $2`, pathID, at); err != nil {
			return fmt.Errorf("adaptive: make room: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO path_items (path_id, title, topic_key, category, difficulty, order_index, day_offset, estimated_minutes, group_path, description, metadata)
			 SELECT path_id, 'Review the basics: ' || $3::text, $4, category, 'easy', $2, day_offset, $5, group_path,
			        'Added because your results show this topic needs more practice.', jsonb_build_object('remedial_for', $3::text)
			 FROM path_items WHERE path_id = $1 AND order_index = $2 + 1 LIMIT 1`,
			pathID, at, t.Tag, remedialPrefix+t.Tag, remedialMinutes); err != nil {
			return fmt.Errorf("adaptive: add remedial item: %w", err)
		}
	}
	return nil
}

type lastPlacement struct {
	at     time.Time
	pct    float64
	level  string
	topics []TopicScore
}

func (s *Service) last(ctx context.Context, userID, pathID string) (*lastPlacement, error) {
	var l lastPlacement
	err := s.pool.QueryRow(ctx, `SELECT submitted_at, percentage, level, topics FROM placement_attempts
		WHERE user_id = $1 AND path_id = $2 AND submitted_at IS NOT NULL ORDER BY submitted_at DESC LIMIT 1`, userID, pathID).
		Scan(&l.at, &l.pct, &l.level, &l.topics)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("adaptive: last placement: %w", err)
	}
	return &l, nil
}

func (s *Service) Status(ctx context.Context, orgID, userID, pathID string) (Status, error) {
	out := Status{Topics: []TopicScore{}, Skippable: []SkipSuggestion{}}
	var err error
	if out.Adaptive, _, err = s.membership(ctx, orgID, userID, pathID); err != nil {
		return Status{}, err
	}
	settings, err := s.Settings(ctx, orgID)
	if err != nil {
		return Status{}, err
	}
	qs, err := s.pick(ctx, orgID, pathID)
	if err != nil {
		return Status{}, err
	}
	out.Available = len(qs) >= minQuestions
	last, err := s.last(ctx, userID, pathID)
	if err != nil || last == nil {
		return out, err
	}
	retake := last.at.AddDate(0, 0, settings.CooldownDays)
	out.Percentage, out.Level, out.TakenAt, out.RetakeAt, out.Topics = &last.pct, &last.level, &last.at, &retake, last.topics
	if out.Skippable, err = s.skippable(ctx, userID, pathID, last.topics, settings); err != nil {
		return Status{}, err
	}
	var minutes int
	if err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(sum(COALESCE(pi.estimated_minutes, 60)), 0)::int FROM path_items pi
		 LEFT JOIN user_topics ut ON ut.topic_key = pi.topic_key AND ut.user_id = $2
		 WHERE pi.path_id = $1 AND NOT `+topics.DoneSQL("ut"), pathID, userID).Scan(&minutes); err != nil {
		return Status{}, fmt.Errorf("adaptive: remaining minutes: %w", err)
	}
	out.EstimatedMinutes = int(math.Ceil(float64(minutes) * levelPace[settings.level(last.pct)]))
	return out, nil
}

func (s *Service) skippable(ctx context.Context, userID, pathID string, scores []TopicScore, settings Settings) ([]SkipSuggestion, error) {
	tags := []string{}
	for _, t := range scores {
		if t.Total >= minSkipQuestions && t.pct() >= float64(settings.Expert) {
			tags = append(tags, t.Tag)
		}
	}
	if len(tags) == 0 {
		return []SkipSuggestion{}, nil
	}
	rows, err := s.pool.Query(ctx,
		`WITH keys AS (`+itemKeysSQL+`)
		 SELECT topic_key, title, tag FROM (
		   SELECT DISTINCT ON (pi.id) pi.topic_key, pi.title, t.tag, pi.order_index
		   FROM path_items pi JOIN keys k ON k.id = pi.id
		   JOIN unnest($3::text[]) t(tag) ON `+fmt.Sprintf(slugSQL, "t.tag")+` = k.key
		   LEFT JOIN user_topics ut ON ut.topic_key = pi.topic_key AND ut.user_id = $2
		   WHERE NOT `+topics.DoneSQL("ut")+` ORDER BY pi.id, t.tag) x
		 ORDER BY order_index LIMIT 200`, pathID, userID, tags)
	if err != nil {
		return nil, fmt.Errorf("adaptive: skippable topics: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SkipSuggestion])
	if err != nil {
		return nil, fmt.Errorf("adaptive: skippable rows: %w", err)
	}
	return out, nil
}

func (s *Service) Skip(ctx context.Context, orgID, userID, pathID string, tags []string) (Status, error) {
	current, err := s.Status(ctx, orgID, userID, pathID)
	if err != nil {
		return Status{}, err
	}
	for _, tag := range tags {
		if !slices.ContainsFunc(current.Skippable, func(o SkipSuggestion) bool { return o.TopicTag == tag }) {
			return Status{}, ErrBadTopics
		}
	}
	now := s.now()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, tag := range tags {
			if err := topics.SetState(ctx, tx, userID, tag, topics.StatusKnown, &now, true); err != nil {
				return fmt.Errorf("adaptive: skip topic: %w", err)
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE user_paths up SET current_day_offset = next.day, current_day_since = CURRENT_DATE
			 FROM (SELECT min(pi.day_offset) AS day FROM path_items pi
			       LEFT JOIN user_topics ut ON ut.topic_key = pi.topic_key AND ut.user_id = $2
			       WHERE pi.path_id = $1 AND pi.day_offset IS NOT NULL AND NOT `+topics.DoneSQL("ut")+`) next
			 WHERE up.path_id = $1 AND up.user_id = $2 AND up.started_on IS NOT NULL AND next.day > up.current_day_offset`, pathID, userID); err != nil {
			return fmt.Errorf("adaptive: move start: %w", err)
		}
		return nil
	})
	if err != nil {
		return Status{}, err
	}
	return s.Status(ctx, orgID, userID, pathID)
}

func (s *Service) adaptPaths(ctx context.Context, orgID, userID string) error {
	settings, err := s.Settings(ctx, orgID)
	if err != nil {
		return err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT lower(t), count(*) FILTER (WHERE aa.is_correct)::int, count(*)::int
		 FROM attempt_answers aa
		 JOIN assessment_attempts at ON at.id = aa.attempt_id AND at.user_id = $1 AND at.org_id = $2 AND at.submitted_at > $3
		 JOIN questions q ON q.id = aa.question_id CROSS JOIN LATERAL unnest(q.tags) t
		 WHERE aa.is_correct IS NOT NULL GROUP BY 1 HAVING count(*) >= $4 ORDER BY 1`,
		userID, orgID, s.now().AddDate(0, 0, -evidenceDays), skillgap.MinEvidence)
	if err != nil {
		return fmt.Errorf("adaptive: evidence: %w", err)
	}
	scores, err := pgx.CollectRows(rows, pgx.RowToStructByPos[TopicScore])
	if err != nil {
		return fmt.Errorf("adaptive: evidence rows: %w", err)
	}
	if len(scores) == 0 {
		return nil
	}
	rows, err = s.pool.Query(ctx, `SELECT path_id::text FROM user_paths WHERE user_id = $1 AND adaptive`, userID)
	if err != nil {
		return fmt.Errorf("adaptive: learner paths: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("adaptive: learner path rows: %w", err)
	}
	for _, id := range ids {
		_, owned, err := s.membership(ctx, orgID, userID, id)
		if errors.Is(err, ErrNotFound) || (err == nil && !owned) {
			continue
		}
		if err != nil {
			return err
		}
		if err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return addRemedial(ctx, tx, id, scores, settings) }); err != nil {
			return err
		}
	}
	return nil
}
