package knowledge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/metrics"
)

const (
	// MaxContextTokens is the hard cap of one session-plan response.
	MaxContextTokens = 1200
	bytesPerToken    = 3.5
	// maxCandidates bounds the ranking input; the query returns due and open points only.
	maxCandidates = 200
	maxClusters   = 8
	keepClusters  = 3
	keepSections  = 10
	maxVetQ       = 20
	dateLayout    = "2006-01-02"
	// ModeNormal and ModeReturning are the two plan shapes.
	ModeNormal    = "normal"
	ModeReturning = "returning"
)

// Target is one point of the session plan. R..M is the cheap tier every target
// carries; E, S and Ru are the error detail, kept only for the targets.
type Target struct {
	R  int    `json:"r"`
	C  string `json:"c"`
	P  string `json:"p"`
	L  int    `json:"l"`
	M  Status `json:"m"`
	E  string `json:"e,omitempty"`
	S  string `json:"s,omitempty"`
	Ru string `json:"ru,omitempty"`
}

// Cluster summarises one cluster for a returning learner.
type Cluster struct {
	K        string `json:"k"`
	NPts     int    `json:"n_pts"`
	Mastered int    `json:"mastered"`
	Gaps     int    `json:"gaps"`
	LastSeen string `json:"last_seen"`
}

// TopicInfo is what the learner already has under the requested topic: the
// canonical concept, the titles of its sections (so the AI sends only the delta)
// and the latest live miss.
type TopicInfo struct {
	C   string       `json:"c"`
	Sec []string     `json:"sec"`
	Lm  *LastMistake `json:"lm,omitempty"`
}

// Vet flags one planned question the learner has already been asked.
type Vet struct {
	I       int    `json:"i"` // index into the vet_questions the caller sent
	Rep     bool   `json:"rep"`
	Last    string `json:"last"`
	LvlNext int    `json:"lvl_next"`
}

// Context is the session plan an AI client gets: a few targets, never the history.
type Context struct {
	Etag  string     `json:"etag,omitempty"`
	NC    int        `json:"nc,omitempty"` // 1: nothing changed since the caller's etag
	Mode  string     `json:"mode,omitempty"`
	T     []Target   `json:"t"`
	Cl    []Cluster  `json:"cl,omitempty"`
	Topic *TopicInfo `json:"topic,omitempty"`
	Vet   []Vet      `json:"vet,omitempty"`
	// Pat is the weekly snapshot cut to contextPatternCap per list; omitted when empty.
	Pat  *Patterns `json:"patterns,omitempty"`
	Next string    `json:"next,omitempty"`
	// Empty: the learner has no points at all (not serialized; the caller may fall back).
	Empty bool `json:"-"`
}

// ContextRequest is get_learning_context's input.
type ContextRequest struct {
	UserID string
	Topic  string   // concept key or prefix
	Since  string   // etag of the caller's last plan
	Cursor int      // offset into the ranked list
	Vet    []string // question texts the AI plans to ask
}

// EstimateTokens approximates the tokens of v's JSON (bytes / 3.5).
func EstimateTokens(v any) int {
	b, _ := json.Marshal(v)
	return int(math.Ceil(float64(len(b)) / bytesPerToken))
}

// fit drops detail in a fixed order until the plan is within MaxContextTokens:
// rollups, then error detail from the lowest-ranked target up, then clusters
// beyond keepClusters, and last the lowest-ranked targets themselves.
func (c *Context) fit(start int) {
	over := func() bool { return EstimateTokens(c) > MaxContextTokens }
	if !over() {
		return
	}
	c.Pat = nil
	for i := range c.T {
		c.T[i].Ru = ""
	}
	for i := len(c.T) - 1; i >= 0 && over(); i-- {
		c.T[i].S, c.T[i].E = "", ""
	}
	if len(c.Cl) > keepClusters && over() {
		c.Cl = c.Cl[:keepClusters]
	}
	if c.Topic != nil {
		for len(c.Topic.Sec) > keepSections && over() {
			c.Topic.Sec = c.Topic.Sec[:len(c.Topic.Sec)-1]
		}
	}
	for len(c.T) > 1 && over() {
		c.T = c.T[:len(c.T)-1]
		c.Next = strconv.Itoa(start + len(c.T))
	}
}

// Context builds the session plan: due and open points ranked by the pure rules,
// at most Room of them, plus a repeat check of the questions the AI plans to ask.
func (s *Service) Context(ctx context.Context, req ContextRequest) (Context, error) {
	now := s.now()
	prefs, err := s.repo.prefs(ctx, req.UserID)
	if err != nil {
		return Context{}, err
	}
	total, lastSeen, err := s.repo.summary(ctx, req.UserID)
	if err != nil {
		return Context{}, err
	}
	out := Context{Mode: ModeNormal, T: []Target{}, Empty: total == 0}
	if out.Vet, err = s.vet(ctx, req.UserID, req.Vet); err != nil {
		return Context{}, err
	}
	topic := strings.TrimSpace(req.Topic)
	if topic != "" {
		if out.Topic, err = s.topicInfo(ctx, req.UserID, topic); err != nil {
			return Context{}, err
		}
		if out.Topic != nil {
			topic = out.Topic.C
			out.Empty = false
		}
	}
	pts, err := s.repo.dueCandidates(ctx, req.UserID, topic)
	if err != nil {
		return Context{}, err
	}
	reviewed, err := s.repo.reviewedToday(ctx, req.UserID)
	if err != nil {
		return Context{}, err
	}
	// ponytail: importance and goal date are not wired (a point has no path), so rank is overdueness plus gap bonus.
	byRef := make(map[int]PointState, len(pts))
	cands := make([]Candidate, 0, len(pts))
	for _, p := range pts {
		byRef[p.Ref] = p
		cands = append(cands, Candidate{Ref: p.Ref, Cluster: p.ClusterKey, Status: p.Status, Level: p.Level, IntervalDays: p.IntervalDays, DueAt: p.DueAt})
	}
	ranked := Ranked(cands, now)
	start := min(max(req.Cursor, 0), len(ranked))
	end := min(start+Room(prefs, reviewed), len(ranked))
	for _, c := range ranked[start:end] {
		p := byRef[c.Ref]
		out.T = append(out.T, Target{R: p.Ref, C: p.ConceptKey, P: p.Label, L: p.Level, M: p.Status, E: p.LastErrType, S: p.LastErrSig, Ru: p.Rollup})
	}
	if end < len(ranked) && reviewed+end < prefs.DailyReviewCap {
		out.Next = strconv.Itoa(end)
	}
	if IsReturning(lastSeen, now, prefs) {
		out.Mode = ModeReturning
		if out.Cl, err = s.repo.clusters(ctx, req.UserID, now, maxClusters); err != nil {
			return Context{}, err
		}
	}
	pat, err := s.Patterns(ctx, req.UserID)
	if err != nil {
		return Context{}, err
	}
	if !pat.IsEmpty() {
		capped := pat.capped(contextPatternCap)
		out.Pat = &capped
	}
	sum, _ := json.Marshal(struct {
		M  string
		T  []Target
		Cl []Cluster
		Tp *TopicInfo
		Pt *Patterns
	}{out.Mode, out.T, out.Cl, out.Topic, out.Pat})
	h := sha256.Sum256(sum)
	out.Etag = hex.EncodeToString(h[:6])
	if req.Since != "" && req.Since == out.Etag {
		return Context{NC: 1, T: []Target{}, Vet: out.Vet, Empty: out.Empty}, nil
	}
	out.fit(start)
	metrics.ContextTokens(EstimateTokens(out))
	return out, nil
}

// vet reports which of the planned questions were asked before. Only repeats are
// returned: it warns, it never rejects.
func (s *Service) vet(ctx context.Context, userID string, qs []string) ([]Vet, error) {
	if len(qs) > maxVetQ {
		return nil, fmt.Errorf("%w: at most %d vet_questions", ErrInvalid, maxVetQ)
	}
	fps := make([]string, 0, len(qs))
	for _, q := range qs {
		fps = append(fps, Fingerprint(q))
	}
	asked, err := s.repo.lastAsked(ctx, userID, fps)
	if err != nil {
		return nil, err
	}
	var out []Vet
	for i, fp := range fps {
		if a, ok := asked[fp]; ok && strings.TrimSpace(qs[i]) != "" {
			metrics.VetRepeatWarn()
			out = append(out, Vet{I: i, Rep: true, Last: a.at.UTC().Format(dateLayout), LvlNext: min(a.level+1, LevelMax)})
		}
	}
	return out, nil
}

type askedAt struct {
	level int
	at    time.Time
}

// prefs reads the learner's review preferences (user_profiles.learning), defaults when unset.
func (r *Repo) prefs(ctx context.Context, userID string) (Prefs, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `SELECT learning FROM user_profiles WHERE user_id = $1`, userID).Scan(&raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Prefs{}, fmt.Errorf("read prefs: %w", err)
	}
	var p Prefs
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return Prefs{}, fmt.Errorf("decode prefs: %w", err)
		}
	}
	return p.WithDefaults(), nil
}

// summary is the learner's point count and the last time any point was seen.
func (r *Repo) summary(ctx context.Context, userID string) (int, time.Time, error) {
	var n int
	var last *time.Time
	if err := r.pool.QueryRow(ctx,
		`SELECT count(*), max(last_seen_at) FROM user_concept_state WHERE user_id = $1`, userID).Scan(&n, &last); err != nil {
		return 0, time.Time{}, fmt.Errorf("point summary: %w", err)
	}
	if last == nil {
		return n, time.Time{}, nil
	}
	return n, *last, nil
}

// likeEscaper makes a user string literal inside a LIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// dueCandidates returns the points that are due or open (gap, stuck), most overdue
// first, optionally under one concept (or its sub-concepts). Bounded by maxCandidates.
func (r *Repo) dueCandidates(ctx context.Context, userID, topic string) ([]PointState, error) {
	topic = likeEscaper.Replace(strings.ToLower(strings.TrimSpace(topic)))
	rows, err := r.pool.Query(ctx, pointSelect+`
		WHERE s.user_id = $1 AND s.status <> 'suppressed'
		  AND ($2 = '' OR lower(s.concept_key) LIKE $2 OR lower(s.concept_key) LIKE $2 || '/%')
		  AND (s.status IN ('gap', 'stuck') OR i.due_at <= now())
		ORDER BY i.due_at NULLS LAST, s.ref LIMIT $3`, userID, topic, maxCandidates)
	if err != nil {
		return nil, fmt.Errorf("due candidates: %w", err)
	}
	pts, err := pgx.CollectRows(rows, scanPoint)
	if err != nil {
		return nil, fmt.Errorf("due candidates: %w", err)
	}
	return pts, nil
}

// reviewedToday counts the distinct points answered since UTC midnight, in any channel.
func (r *Repo) reviewedToday(ctx context.Context, userID string) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT count(DISTINCT (concept_key, point_key)) FROM concept_attempts
		  WHERE user_id = $1 AND voided_at IS NULL AND outcome IN ('hit', 'miss')
		    AND recorded_at >= date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("reviewed today: %w", err)
	}
	return n, nil
}

// clusters is the top limit clusters, open gaps first then most recent.
func (r *Repo) clusters(ctx context.Context, userID string, now time.Time, limit int) ([]Cluster, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cluster_key, count(*), count(*) FILTER (WHERE status = 'mastered'),
		        count(*) FILTER (WHERE status IN ('gap', 'stuck')), COALESCE(max(last_seen_at), $2)
		   FROM user_concept_state WHERE user_id = $1 AND status <> 'suppressed'
		  GROUP BY cluster_key
		  ORDER BY count(*) FILTER (WHERE status IN ('gap', 'stuck')) DESC, max(last_seen_at) DESC NULLS LAST
		  LIMIT $3`, userID, now, limit)
	if err != nil {
		return nil, fmt.Errorf("clusters: %w", err)
	}
	defer rows.Close()
	out := []Cluster{}
	for rows.Next() {
		var c Cluster
		var seen time.Time
		if err := rows.Scan(&c.K, &c.NPts, &c.Mastered, &c.Gaps, &seen); err != nil {
			return nil, fmt.Errorf("scan cluster: %w", err)
		}
		c.LastSeen = seen.UTC().Format(dateLayout)
		out = append(out, c)
	}
	return out, rows.Err()
}

// lastAsked maps a question fingerprint to the most recent live attempt at it.
func (r *Repo) lastAsked(ctx context.Context, userID string, fps []string) (map[string]askedAt, error) {
	out := map[string]askedAt{}
	if len(fps) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (q_fp) q_fp, level, occurred_at FROM concept_attempts
		  WHERE user_id = $1 AND q_fp = ANY($2) AND voided_at IS NULL
		  ORDER BY q_fp, occurred_at DESC`, userID, fps)
	if err != nil {
		return nil, fmt.Errorf("last asked: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var fp string
		var a askedAt
		if err := rows.Scan(&fp, &a.level, &a.at); err != nil {
			return nil, fmt.Errorf("scan last asked: %w", err)
		}
		out[fp] = a
	}
	return out, rows.Err()
}

// topicInfo snaps the topic to the learner's concept and reads its sections and
// last miss; nil when the learner has nothing under it (the topic stays a plain
// prefix filter).
func (s *Service) topicInfo(ctx context.Context, userID, topic string) (*TopicInfo, error) {
	concept, err := s.repo.snapConcept(ctx, s.repo.pool, userID, topic)
	if err != nil {
		return nil, err
	}
	if concept == "" {
		concept = topic
	}
	sec, err := s.repo.sectionTitles(ctx, s.repo.pool, userID, concept, true)
	if err != nil {
		return nil, err
	}
	lm, err := s.repo.lastMistake(ctx, s.repo.pool, userID, concept)
	if err != nil {
		return nil, err
	}
	if len(sec) == 0 && lm == nil {
		return nil, nil
	}
	return &TopicInfo{C: concept, Sec: sec, Lm: lm}, nil
}
