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

	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	MinLearners = 10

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

func New(pool *pgxpool.Pool, rdb *redis.Client, secret string) *Service {
	return &Service{pool: pool, rdb: rdb, limiter: ratelimit.New(rdb), secret: []byte(secret), kinds: map[string]Kind{}}
}

func (s *Service) Register(name string, k Kind) { s.kinds[name] = k }

func (s *Service) kind(name string) (Kind, error) {
	k, ok := s.kinds[name]
	if !ok {
		return nil, ErrNotFound
	}
	return k, nil
}

func (s *Service) Resolve(ctx context.Context, kind, ref string) (Subject, error) {
	k, err := s.kind(kind)
	if err != nil {
		return Subject{}, err
	}
	return k.Resolve(ctx, ref)
}

func (s *Service) Kind(name string) (Kind, error) { return s.kind(name) }

type PingRequest struct {
	Kind    string `json:"kind"`
	Ref     string `json:"ref"`
	ID      string `json:"id"`
	Bucket  *int   `json:"bucket"`
	Percent *int   `json:"percent"`
}

type PingResult struct {
	ID string `json:"id,omitempty"`
}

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
	onlineWindow = 150 * time.Second
)

type OnlineResult struct {
	Online int    `json:"online"`
	ID     string `json:"id,omitempty"`
}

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

type Stats struct {
	Visible        bool             `json:"visible"`
	VisitorsMonth  int              `json:"visitors_month"`
	Learners       int              `json:"learners"`
	Active7d       int              `json:"active_7d"`
	MedianProgress int              `json:"median_progress"`
	Buckets        [bucketCount]int `json:"buckets"`
	UpdatedAt      *time.Time       `json:"updated_at,omitempty"`

	DailyVisitors   []HistoryPoint `json:"daily_visitors"`
	MonthlyVisitors []HistoryPoint `json:"monthly_visitors"`
}

type HistoryPoint struct {
	Start    string `json:"start"`
	Visitors int    `json:"visitors"`
}

const (
	historyDays   = 30
	historyMonths = 12
)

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
