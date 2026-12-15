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

type Service struct {
	pool *pgxpool.Pool
	repo *Repo
	now  func() time.Time

	gate func(ctx context.Context, userID string) (bool, error)
}

func NewService(pool *pgxpool.Pool) *Service {
	fr := features.NewRepo(pool)
	return &Service{pool: pool, repo: NewRepo(pool), now: time.Now,
		gate: func(ctx context.Context, userID string) (bool, error) {
			return fr.UserHasFeature(ctx, userID, FeatureKey)
		}}
}

func (s *Service) Enabled(ctx context.Context, userID string) (bool, error) {
	return s.gate(ctx, userID)
}

type RecordInput struct {
	UserID     string
	OrgID      string
	Concept    string
	Point      string
	PointKey   string
	Cluster    string
	Outcome    Outcome
	Level      int
	Quality    int
	Source     string
	ConnID     string
	IdemKey    string
	QFP        string
	ErrType    string
	ErrSig     string
	OccurredAt time.Time
}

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
	case checkTopicName(in.Concept) != nil:
		return checkTopicName(in.Concept)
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

func (s *Service) Record(ctx context.Context, in RecordInput) (RecordResult, error) {
	if err := in.validate(); err != nil {
		return RecordResult{}, err
	}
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
		var err error
		res, err = s.recordTx(ctx, tx, in)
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

func (s *Service) RecordTx(ctx context.Context, tx pgx.Tx, in RecordInput) (RecordResult, error) {
	if err := in.validate(); err != nil {
		return RecordResult{}, err
	}
	res, err := s.recordTx(ctx, tx, in)
	if err != nil {
		return RecordResult{}, fmt.Errorf("knowledge record: %w", err)
	}
	if !res.Duplicate {
		metrics.KnowledgeRecorded(in.Source)
	}
	return res, nil
}

func (s *Service) recordTx(ctx context.Context, tx pgx.Tx, in RecordInput) (RecordResult, error) {
	recorded := s.now()
	label := strings.TrimSpace(in.Point)
	// A concept keeps the subject it already has; a new one takes the caller's.
	cluster, err := s.repo.conceptSubject(ctx, tx, in.UserID, in.Concept)
	if err != nil {
		return RecordResult{}, err
	}
	if given := strings.TrimSpace(in.Cluster); given != "" && cluster == in.Concept {
		cluster = given
	}
	key := in.PointKey
	if key == "" {
		if key, err = s.repo.snap(ctx, tx, in.UserID, in.Concept, label); err != nil {
			return RecordResult{}, err
		}
		if key == "" {
			if key = pointKey(label); key == "" {
				return RecordResult{}, fmt.Errorf("%w: point has no letters or digits", ErrInvalid)
			}
		}
	}
	if err := lockPoint(ctx, tx, in.UserID, in.Concept, key); err != nil {
		return RecordResult{}, err
	}
	if err := s.repo.ensurePoint(ctx, tx, in.UserID, in.Concept, key, label, cluster); err != nil {
		return RecordResult{}, err
	}
	id, err := s.repo.insertAttempt(ctx, tx, newAttempt{
		UserID: in.UserID, OrgID: in.OrgID, Concept: in.Concept, Point: key,
		Outcome: in.Outcome, Level: in.Level, Quality: in.Quality, Source: in.Source,
		ConnID: in.ConnID, IdemKey: in.IdemKey, QFP: in.QFP, ErrType: in.ErrType,
		ErrSig:     CleanSig(in.ErrSig),
		OccurredAt: occurredAt(in, recorded),
	})
	if err != nil {
		return RecordResult{}, err
	}
	res := RecordResult{AttemptID: id, Duplicate: id == ""}
	if !res.Duplicate {
		if err := s.recompute(ctx, tx, in.UserID, in.Concept, key); err != nil {
			return RecordResult{}, err
		}
	}
	res.Point, err = s.repo.getPoint(ctx, tx, in.UserID, in.Concept, key)
	return res, err
}

func occurredAt(in RecordInput, recorded time.Time) time.Time {
	if in.Source == SourceBackfill && !in.OccurredAt.IsZero() && in.OccurredAt.Before(recorded) {
		return in.OccurredAt
	}
	return ClampOccurred(in.OccurredAt, recorded)
}

func (s *Service) recompute(ctx context.Context, tx pgx.Tx, userID, concept, point string) error {
	rows, err := s.repo.loadAttempts(ctx, tx, userID, concept, point)
	if err != nil {
		return err
	}
	return s.repo.saveState(ctx, tx, userID, concept, point, Fold(rows, s.now()))
}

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

func (s *Service) Undo(ctx context.Context, userID, attemptID string) (PointState, error) {
	var out PointState
	err := s.inTx(ctx, func(tx pgx.Tx) error {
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

func (s *Service) Merge(ctx context.Context, userID, concept, from, into string) (PointState, error) {
	if from == into {
		return PointState{}, fmt.Errorf("knowledge merge: %w: points are the same", ErrInvalid)
	}
	var out PointState
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		keys := []string{from, into}
		slices.Sort(keys)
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
	if err := s.repo.mergePoints(ctx, tx, userID, concept, from, concept, into); err != nil {
		return PointState{}, err
	}
	if err := s.recompute(ctx, tx, userID, concept, into); err != nil {
		return PointState{}, err
	}
	return s.repo.getPoint(ctx, tx, userID, concept, into)
}

func ValidErrType(t string) bool { return slices.Contains(validErr, t) }

// slugPath matches a file-path or slug name such as "frontend/react-hooks-rules".
// A topic name shows to the student as is (notebook, Learn with AI path), so it must read like a title.
var slugPath = regexp.MustCompile(`^[a-z0-9]+(?:[-_][a-z0-9]+)*(?:/[a-z0-9]+(?:[-_][a-z0-9]+)*)+$`)

// checkTopicName rejects a slug path with a message an AI can act on.
func checkTopicName(name string) error {
	if slugPath.MatchString(strings.TrimSpace(name)) {
		return fmt.Errorf("%w: %q is a path, not a topic name: send a readable name such as \"React hooks rules\" and put the area in subject", ErrInvalid, name)
	}
	return nil
}
