package knowledge

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/metrics"
)

// FeatureKey is the feature flag that gates every user-facing knowledge surface.
const FeatureKey = "knowledge_memory"

const (
	MaxConceptRunes = 80
	MaxLabelRunes   = 200
	maxIdemRunes    = 120
	maxPageSize     = 200
)

var (
	nonSlug     = regexp.MustCompile(`[^a-z0-9]+`)
	validSource = []string{SourceMCP, SourcePractice, SourceRound, SourceCoding, SourceRevision, SourceMistake, SourceManual, SourceBackfill}
	validErr    = []string{"", ErrMisconception, ErrForgot, ErrConfused, ErrSyntax, ErrEdgeCase, ErrOther}
	validOut    = []Outcome{OutcomeHit, OutcomeMiss, OutcomeTaught, OutcomeKnown, OutcomeReset, OutcomeSuppress}
)

// Service records learning events and keeps the per-point cache in step with them.
type Service struct {
	pool *pgxpool.Pool
	repo *Repo
	now  func() time.Time
	// gate reports whether FeatureKey is on for a user; replaced in tests.
	gate func(ctx context.Context, userID string) (bool, error)
}

func NewService(pool *pgxpool.Pool) *Service {
	fr := features.NewRepo(pool)
	return &Service{pool: pool, repo: NewRepo(pool), now: time.Now,
		gate: func(ctx context.Context, userID string) (bool, error) {
			return fr.UserHasFeature(ctx, userID, FeatureKey)
		}}
}

// Enabled reports whether the knowledge memory feature is on for the user.
func (s *Service) Enabled(ctx context.Context, userID string) (bool, error) {
	return s.gate(ctx, userID)
}

// RecordInput is one learning event. Point is a free-text label; it is snapped
// onto an existing similar point of the same Concept or becomes a new point.
type RecordInput struct {
	UserID     string
	OrgID      string // optional
	Concept    string // concept key, e.g. "go/concurrency"
	Point      string // human label of the key point
	Cluster    string // optional; defaults to Concept
	Outcome    Outcome
	Level      int // ladder level asked at, 0-4
	Quality    int // 0-3, see QualityFromScore
	Source     string
	ConnID     string // session id from the client, optional
	IdemKey    string // makes retries a no-op, optional
	QFP        string // fingerprint of the question, never its text
	ErrType    string
	ErrSig     string
	OccurredAt time.Time // zero means now; clamped to the last 24h (not for SourceBackfill)
}

// RecordResult is the state after the event. Duplicate is true when IdemKey was
// already recorded, in which case nothing changed.
type RecordResult struct {
	AttemptID string
	Duplicate bool
	Point     PointState
}

func (in RecordInput) validate() error {
	switch {
	case in.UserID == "":
		return fmt.Errorf("%w: user_id required", ErrInvalid)
	case strings.TrimSpace(in.Concept) == "" || utf8.RuneCountInString(in.Concept) > MaxConceptRunes:
		return fmt.Errorf("%w: concept must be 1-%d characters", ErrInvalid, MaxConceptRunes)
	case strings.TrimSpace(in.Point) == "" || utf8.RuneCountInString(in.Point) > MaxLabelRunes:
		return fmt.Errorf("%w: point must be 1-%d characters", ErrInvalid, MaxLabelRunes)
	case !slices.Contains(validOut, in.Outcome):
		return fmt.Errorf("%w: unknown outcome %q", ErrInvalid, in.Outcome)
	case in.Level < 0 || in.Level > LevelMax:
		return fmt.Errorf("%w: level must be 0-%d", ErrInvalid, LevelMax)
	case in.Quality < 0 || in.Quality > 3:
		return fmt.Errorf("%w: quality must be 0-3", ErrInvalid)
	case !slices.Contains(validSource, in.Source):
		return fmt.Errorf("%w: unknown source %q", ErrInvalid, in.Source)
	case !ValidErrType(in.ErrType):
		return fmt.Errorf("%w: unknown err_type %q", ErrInvalid, in.ErrType)
	case utf8.RuneCountInString(in.IdemKey) > maxIdemRunes:
		return fmt.Errorf("%w: idem_key too long", ErrInvalid)
	}
	return nil
}

// pointKey turns a label into a stable key.
func pointKey(label string) string {
	k := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(label), "-"), "-")
	if utf8.RuneCountInString(k) > MaxConceptRunes {
		k = strings.Trim(string([]rune(k)[:MaxConceptRunes]), "-")
	}
	return k
}

func (s *Service) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// Record appends one event to the ledger and refreshes the point's cached state
// and review schedule, all in one transaction.
func (s *Service) Record(ctx context.Context, in RecordInput) (RecordResult, error) {
	if err := in.validate(); err != nil {
		return RecordResult{}, err
	}
	recorded := s.now()
	label := strings.TrimSpace(in.Point)
	cluster := strings.TrimSpace(in.Cluster)
	if cluster == "" {
		cluster = in.Concept
	}

	// A repeat is the same question asked again; sameLevel tells a stale ladder from a deliberate step up.
	var prior askedAt
	var repeat bool
	if in.QFP != "" {
		asked, err := s.repo.lastAsked(ctx, in.UserID, []string{in.QFP})
		if err != nil {
			return RecordResult{}, err
		}
		prior, repeat = asked[in.QFP], len(asked) > 0
	}

	var res RecordResult
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		key, err := s.repo.snap(ctx, tx, in.UserID, in.Concept, label)
		if err != nil {
			return err
		}
		if key == "" {
			if key = pointKey(label); key == "" {
				return fmt.Errorf("%w: point has no letters or digits", ErrInvalid)
			}
		}
		if err := lockPoint(ctx, tx, in.UserID, in.Concept, key); err != nil {
			return err
		}
		if err := s.repo.ensurePoint(ctx, tx, in.UserID, in.Concept, key, label, cluster); err != nil {
			return err
		}
		id, err := s.repo.insertAttempt(ctx, tx, newAttempt{
			UserID: in.UserID, OrgID: in.OrgID, Concept: in.Concept, Point: key,
			Outcome: in.Outcome, Level: in.Level, Quality: in.Quality, Source: in.Source,
			ConnID: in.ConnID, IdemKey: in.IdemKey, QFP: in.QFP, ErrType: in.ErrType,
			ErrSig:     TruncateRunes(strings.TrimSpace(in.ErrSig), maxSigRunes),
			OccurredAt: occurredAt(in, recorded),
		})
		if err != nil {
			return err
		}
		res.AttemptID, res.Duplicate = id, id == ""
		if !res.Duplicate {
			if err := s.recompute(ctx, tx, in.UserID, in.Concept, key); err != nil {
				return err
			}
		}
		res.Point, err = s.repo.getPoint(ctx, tx, in.UserID, in.Concept, key)
		return err
	})
	if err != nil {
		return RecordResult{}, fmt.Errorf("knowledge record: %w", err)
	}
	if !res.Duplicate {
		metrics.KnowledgeRecorded(in.Source)
		if repeat {
			metrics.KnowledgeRepeat(prior.level == in.Level)
		}
	}
	return res, nil
}

// occurredAt clamps a client clock to the last 24h; a backfill keeps the
// original event time, which can be months old, and is only held back from the future.
func occurredAt(in RecordInput, recorded time.Time) time.Time {
	if in.Source == SourceBackfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(recorded) {
		return in.OccurredAt
	}
	return ClampOccurred(in.OccurredAt, recorded)
}

// recompute folds a point's ledger into its cache row and schedule. The caller
// holds the point lock.
func (s *Service) recompute(ctx context.Context, tx pgx.Tx, userID, concept, point string) error {
	rows, err := s.repo.loadAttempts(ctx, tx, userID, concept, point)
	if err != nil {
		return err
	}
	return s.repo.saveState(ctx, tx, userID, concept, point, Fold(rows, s.now()))
}

// Recompute rebuilds one point's cached state from its ledger, under the
// point's advisory lock. Safe to call at any time and from any number of workers.
func (s *Service) Recompute(ctx context.Context, userID, concept, point string) (PointState, error) {
	var out PointState
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockPoint(ctx, tx, userID, concept, point); err != nil {
			return err
		}
		if err := s.recompute(ctx, tx, userID, concept, point); err != nil {
			return err
		}
		var err error
		out, err = s.repo.getPoint(ctx, tx, userID, concept, point)
		return err
	})
	if err != nil {
		return PointState{}, fmt.Errorf("knowledge recompute: %w", err)
	}
	return out, nil
}

// Undo voids one attempt of the user (the ledger row stays) and rebuilds the
// point it belonged to. ErrNotFound when it is not theirs or already voided.
func (s *Service) Undo(ctx context.Context, userID, attemptID string) (PointState, error) {
	var out PointState
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		// ponytail: the point is read before it is locked; an attempt moved by a concurrent Merge
		// in between is voided and recomputed under the old key, and the next Recompute repairs it.
		concept, point, err := s.repo.attemptPoint(ctx, tx, userID, attemptID)
		if err != nil {
			return err
		}
		if err := lockPoint(ctx, tx, userID, concept, point); err != nil {
			return err
		}
		if concept, point, err = s.repo.voidAttempt(ctx, tx, userID, attemptID); err != nil {
			return err
		}
		if err := s.recompute(ctx, tx, userID, concept, point); err != nil {
			return err
		}
		out, err = s.repo.getPoint(ctx, tx, userID, concept, point)
		return err
	})
	if err != nil {
		return PointState{}, fmt.Errorf("knowledge undo: %w", err)
	}
	return out, nil
}

// Merge folds point from into point into of the same concept (two labels that
// turned out to be the same idea): attempts move over, from disappears.
func (s *Service) Merge(ctx context.Context, userID, concept, from, into string) (PointState, error) {
	if from == into {
		return PointState{}, fmt.Errorf("knowledge merge: %w: points are the same", ErrInvalid)
	}
	var out PointState
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		keys := []string{from, into}
		slices.Sort(keys) // fixed order so two opposite merges cannot deadlock
		for _, k := range keys {
			if err := lockPoint(ctx, tx, userID, concept, k); err != nil {
				return err
			}
		}
		var err error
		out, err = s.mergeTx(ctx, tx, userID, concept, from, into)
		return err
	})
	if err != nil {
		return PointState{}, fmt.Errorf("knowledge merge: %w", err)
	}
	return out, nil
}

// mergeTx folds from into into inside tx. The caller holds both point locks.
func (s *Service) mergeTx(ctx context.Context, tx pgx.Tx, userID, concept, from, into string) (PointState, error) {
	for _, k := range []string{from, into} {
		ok, err := s.repo.pointExists(ctx, tx, userID, concept, k)
		if err != nil {
			return PointState{}, err
		}
		if !ok {
			return PointState{}, ErrNotFound
		}
	}
	if err := s.repo.mergePoints(ctx, tx, userID, concept, from, into); err != nil {
		return PointState{}, err
	}
	if err := s.recompute(ctx, tx, userID, concept, into); err != nil {
		return PointState{}, err
	}
	return s.repo.getPoint(ctx, tx, userID, concept, into)
}

// List pages a user's points (limit 1-200).
func (s *Service) List(ctx context.Context, userID string, f PointFilter, limit, offset int) ([]PointState, error) {
	if limit < 1 || limit > maxPageSize || offset < 0 {
		return nil, fmt.Errorf("%w: limit must be 1-%d and offset >= 0", ErrInvalid, maxPageSize)
	}
	return s.repo.ListPoints(ctx, userID, f, limit, offset)
}

// ValidErrType reports whether t is "" or one of the Err* classes.
func ValidErrType(t string) bool { return slices.Contains(validErr, t) }

// Clusters lists the user's clusters with mastery counts, open gaps first.
func (s *Service) Clusters(ctx context.Context, userID string) ([]Cluster, error) {
	return s.repo.clusters(ctx, userID, s.now(), maxPageSize)
}
