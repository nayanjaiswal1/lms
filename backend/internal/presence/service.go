package presence

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/ratelimit"
)

const (
	// MinLearners is the privacy threshold (k): a subject with fewer learners shows no stats and none are stored.
	MinLearners = 10
	// LearnerRetention is how long an idle guest row is kept. The page pings at most weekly, so an active
	// guest keeps their row alive.
	LearnerRetention = 60 * 24 * time.Hour
	activeWindow     = 7 * 24 * time.Hour
	hllTTL           = 40 * 24 * time.Hour
	issuePerDay      = 20
)

type Service struct {
	pool    *pgxpool.Pool
	rdb     *redis.Client
	limiter *ratelimit.Limiter
	secret  []byte
	kinds   map[string]Kind
}

// New builds the service. secret signs anonymous ids; the server refuses to boot without it (config.Load).
func New(pool *pgxpool.Pool, rdb *redis.Client, secret string) *Service {
	return &Service{pool: pool, rdb: rdb, limiter: ratelimit.New(rdb), secret: []byte(secret), kinds: map[string]Kind{}}
}

// Register adds a kind; call it before the server starts serving.
func (s *Service) Register(name string, k Kind) { s.kinds[name] = k }

func (s *Service) kind(name string) (Kind, error) {
	k, ok := s.kinds[name]
	if !ok {
		return nil, ErrNotFound
	}
	return k, nil
}

// Resolve returns the public subject for (kind, ref), or ErrNotFound.
func (s *Service) Resolve(ctx context.Context, kind, ref string) (Subject, error) {
	k, err := s.kind(kind)
	if err != nil {
		return Subject{}, err
	}
	return k.Resolve(ctx, ref)
}

// Kind returns a registered kind (for the public MCP tools).
func (s *Service) Kind(name string) (Kind, error) { return s.kind(name) }

// PingRequest is one visit or progress report. Bucket and Percent nil = a visit only. Percent (0-100) is
// the guest's exact progress and implies its bucket; Bucket alone is what older clients send.
type PingRequest struct {
	Kind    string `json:"kind"`
	Ref     string `json:"ref"`
	ID      string `json:"id"`
	Bucket  *int   `json:"bucket"`
	Percent *int   `json:"percent"`
}

// PingResult carries a newly issued anonymous id, empty when the caller already had one or is signed in.
type PingResult struct {
	ID string `json:"id,omitempty"`
}

// Ping records a visit and, for a guest reporting a bucket, their progress. userID is the signed-in user
// from the session ("" for a guest): a signed-in visitor is counted by user id and their progress is read
// from their account, so no learner row is written for them.
func (s *Service) Ping(ctx context.Context, req PingRequest, userID, ip string) (PingResult, error) {
	if req.Percent != nil {
		if *req.Percent < 0 || *req.Percent > 100 {
			return PingResult{}, ErrBadBucket
		}
		b := BucketOf(*req.Percent, 100)
		req.Bucket = &b
	}
	if req.Bucket != nil && (*req.Bucket < 0 || *req.Bucket > bucketCount) {
		return PingResult{}, ErrBadBucket
	}
	subj, err := s.Resolve(ctx, req.Kind, req.Ref)
	if err != nil {
		return PingResult{}, err
	}

	var res PingResult
	key, guest, issued, err := s.viewer(ctx, req.ID, userID, ip)
	if err != nil {
		return PingResult{}, err
	}
	res.ID = issued

	// A Redis outage must not break the page or local progress: the visit is simply not counted.
	if err := s.countVisit(ctx, req.Kind, subj.ID, key, time.Now().UTC()); err != nil {
		slog.WarnContext(ctx, "presence: count visit failed", "kind", req.Kind, "error", err)
	}
	if guest != "" && req.Bucket != nil {
		if err := s.saveLearner(ctx, req.Kind, subj.ID, "a:"+guest, *req.Bucket, req.Percent); err != nil {
			return PingResult{}, err
		}
	}
	return res, nil
}

// viewer names who is calling: a signed-in user by account, a guest by their signed anonymous id. A guest
// without one is issued a new id (returned as issued), within the per-IP daily limit.
func (s *Service) viewer(ctx context.Context, id, userID, ip string) (key, guest, issued string, err error) {
	switch {
	case userID != "":
		return "u:" + userID, "", "", nil
	case id == "":
		if ok, _ := s.limiter.Allow(ctx, "presence:issue:"+ip, issuePerDay, 24*time.Hour); !ok {
			return "", "", "", ErrIssueLimited
		}
		signed, err := s.issueID()
		if err != nil {
			return "", "", "", err
		}
		return "a:" + signed[:32], signed[:32], signed, nil
	default:
		guest, err = s.verifyID(id)
		if err != nil {
			return "", "", "", err
		}
		return "a:" + guest, guest, "", nil
	}
}

const (
	// onlineWindow is how long after its last heartbeat a viewer still counts as online; clients beat every 60s.
	onlineWindow = 150 * time.Second
)

// OnlineResult is the live viewer count of a public subject; ID is a newly issued anonymous id, if any.
type OnlineResult struct {
	Online int    `json:"online"`
	ID     string `json:"id,omitempty"`
}

// Online records a heartbeat of this viewer on a subject and returns how many distinct viewers beat in the last
// onlineWindow. Count only: no identity is stored beyond the opaque viewer key, which expires with the window.
// ponytail: no subject lookup (no DB hit per beat), so any ref gets a counter, bounded by length limits and the
// 150s key expiry; add a Redis-cached Resolve if arbitrary refs become a problem. Stale members are pruned on
// 1 beat in 10 (reads use ZCOUNT over the window), so a beat is ZADD + ZCOUNT + EXPIRE.
func (s *Service) Online(ctx context.Context, req PingRequest, userID, ip string) (OnlineResult, error) {
	key, _, issued, err := s.viewer(ctx, req.ID, userID, ip)
	if err != nil {
		return OnlineResult{}, err
	}
	now := time.Now().UTC()
	cutoff := fmt.Sprintf("%d", now.Add(-onlineWindow).UnixMilli())
	zkey := fmt.Sprintf("online:%s:%s", req.Kind, req.Ref)
	pipe := s.rdb.Pipeline()
	pipe.ZAdd(ctx, zkey, redis.Z{Score: float64(now.UnixMilli()), Member: key})
	card := pipe.ZCount(ctx, zkey, cutoff, "+inf")
	pipe.Expire(ctx, zkey, onlineWindow)
	if now.UnixMilli()%10 == 0 {
		pipe.ZRemRangeByScore(ctx, zkey, "-inf", "("+cutoff)
	}
	// A Redis outage must not break the page: no count is shown.
	if _, err := pipe.Exec(ctx); err != nil {
		slog.WarnContext(ctx, "presence: online heartbeat failed", "kind", req.Kind, "error", err)
		return OnlineResult{ID: issued}, nil
	}
	return OnlineResult{Online: int(card.Val()), ID: issued}, nil
}

func hllKey(kind, subjectID string, day time.Time) string {
	return fmt.Sprintf("hll:v:%s:%s:%s", kind, subjectID, day.Format("20060102"))
}

func (s *Service) countVisit(ctx context.Context, kind, subjectID, key string, now time.Time) error {
	k := hllKey(kind, subjectID, now)
	pipe := s.rdb.Pipeline()
	pipe.PFAdd(ctx, k, key)
	pipe.Expire(ctx, k, hllTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("presence: pfadd: %w", err)
	}
	return nil
}

// saveLearner stores a guest's bucket and, when the client sent it, exact percent (nil for older clients).
func (s *Service) saveLearner(ctx context.Context, kind, subjectID, key string, bucket int, percent *int) error {
	var err error
	if bucket == 0 {
		_, err = s.pool.Exec(ctx, `DELETE FROM presence_learners WHERE kind = $1 AND subject_id = $2 AND visitor_key = $3`,
			kind, subjectID, key)
	} else {
		_, err = s.pool.Exec(ctx,
			`INSERT INTO presence_learners (kind, subject_id, visitor_key, bucket, percent) VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (kind, subject_id, visitor_key) DO UPDATE SET bucket = EXCLUDED.bucket, percent = EXCLUDED.percent, updated_at = now()`,
			kind, subjectID, key, bucket, percent)
	}
	if err != nil {
		return fmt.Errorf("presence: save learner: %w", err)
	}
	return nil
}

// ForgetGuest deletes a guest's learner row after they import their progress into an account. Best effort by
// design: a bad id is ignored (nothing to forget), and the caller only logs a failure.
func (s *Service) ForgetGuest(ctx context.Context, kind, subjectID, signedID string) error {
	guest, err := s.verifyID(signedID)
	if err != nil {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM presence_learners WHERE kind = $1 AND subject_id = $2 AND visitor_key = $3`,
		kind, subjectID, "a:"+guest); err != nil {
		return fmt.Errorf("presence: forget guest: %w", err)
	}
	return nil
}

// Stats is the snapshot shown on a public page. Visible is false below the privacy threshold.
type Stats struct {
	Visible        bool             `json:"visible"`
	VisitorsMonth  int              `json:"visitors_month"`
	Learners       int              `json:"learners"`
	Active7d       int              `json:"active_7d"`
	MedianProgress int              `json:"median_progress"`
	Buckets        [bucketCount]int `json:"buckets"`
	UpdatedAt      *time.Time       `json:"updated_at,omitempty"`
	// Unique visitors per UTC day (last historyDays) and per calendar month (last historyMonths), oldest first.
	// Only present while Visible, so history is hidden under the same privacy threshold as the snapshot.
	DailyVisitors   []HistoryPoint `json:"daily_visitors"`
	MonthlyVisitors []HistoryPoint `json:"monthly_visitors"`
}

// HistoryPoint is one period of visitor history; Start is the UTC day, or the first day of the month.
type HistoryPoint struct {
	Start    string `json:"start"`
	Visitors int    `json:"visitors"`
}

const (
	historyDays   = 30
	historyMonths = 12
)

// history reads the newest n rows of one period kind, returned oldest first.
func (s *Service) history(ctx context.Context, kind, subjectID, period string, n int) ([]HistoryPoint, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT to_char(period_start, 'YYYY-MM-DD'), visitors FROM (
		     SELECT period_start, visitors FROM presence_visitor_history
		      WHERE kind = $1 AND subject_id = $2 AND period = $3
		      ORDER BY period_start DESC LIMIT $4) t
		  ORDER BY period_start`, kind, subjectID, period, n)
	if err != nil {
		return nil, fmt.Errorf("presence: read %s history: %w", period, err)
	}
	defer rows.Close()
	pts := []HistoryPoint{}
	for rows.Next() {
		var p HistoryPoint
		if err := rows.Scan(&p.Start, &p.Visitors); err != nil {
			return nil, fmt.Errorf("presence: scan %s history: %w", period, err)
		}
		pts = append(pts, p)
	}
	return pts, rows.Err()
}

// Stats returns the stored snapshot for a public subject, ErrNotFound otherwise.
func (s *Service) Stats(ctx context.Context, kind, ref string) (Stats, error) {
	subj, err := s.Resolve(ctx, kind, ref)
	if err != nil {
		return Stats{}, err
	}
	var st Stats
	var buckets []int
	err = s.pool.QueryRow(ctx,
		`SELECT visitors_month, learners, active_7d, median_progress, buckets, updated_at
		   FROM presence_stats WHERE kind = $1 AND subject_id = $2`, kind, subj.ID,
	).Scan(&st.VisitorsMonth, &st.Learners, &st.Active7d, &st.MedianProgress, &buckets, &st.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Stats{}, nil
	}
	if err != nil {
		return Stats{}, fmt.Errorf("presence: read stats: %w", err)
	}
	copy(st.Buckets[:], buckets)
	if st.DailyVisitors, err = s.history(ctx, kind, subj.ID, "day", historyDays); err != nil {
		return Stats{}, err
	}
	if st.MonthlyVisitors, err = s.history(ctx, kind, subj.ID, "month", historyMonths); err != nil {
		return Stats{}, err
	}
	st.Visible = true
	return st, nil
}
