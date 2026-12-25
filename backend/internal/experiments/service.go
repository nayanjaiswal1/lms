package experiments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
)

const (
	Control = "control"

	goalEnrolled = "enrolled"
)

var ErrUnknown = errors.New("experiments: unknown experiment")

type Definition struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Variants    []string `json:"variants"`
	Goal        string   `json:"goal"`
}

var definitions = []Definition{
	{Key: "course_cta", Name: "Free course button", Description: "Compares \"Enroll for free\" (control) with \"Start learning\" on free courses.",
		Variants: []string{Control, "start"}, Goal: goalEnrolled},
}

func find(key string) (Definition, error) {
	for _, d := range definitions {
		if d.Key == key {
			return d, nil
		}
	}
	return Definition{}, ErrUnknown
}

type Sink interface {
	ExposedTx(ctx context.Context, tx pgx.Tx, userID, key, variant string) error
}

type Service struct {
	pool *pgxpool.Pool
	sink Sink
}

func New(pool *pgxpool.Pool, sink Sink) *Service { return &Service{pool: pool, sink: sink} }

func (s *Service) Variant(ctx context.Context, userID, key string) (string, error) {
	d, err := find(key)
	if err != nil {
		return "", err
	}
	variant := Control
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var bucket int
		var seen *string
		err := tx.QueryRow(ctx,
			`SELECT feature_rollout_bucket($2::uuid, 'exp:' || e.key),
			        (SELECT variant FROM experiment_exposures WHERE experiment_key = e.key AND user_id = $2)
			 FROM experiments e WHERE e.key = $1 AND e.status = 'running'`, key, userID).Scan(&bucket, &seen)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("experiments: assign: %w", err)
		}
		if seen != nil {
			variant = *seen
			return nil
		}
		variant = d.Variants[bucket*len(d.Variants)/100]
		tag, err := tx.Exec(ctx,
			`INSERT INTO experiment_exposures (experiment_key, user_id, variant) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, key, userID, variant)
		if err != nil {
			return fmt.Errorf("experiments: log exposure: %w", err)
		}
		if tag.RowsAffected() == 1 && s.sink != nil {
			return s.sink.ExposedTx(ctx, tx, userID, key, variant)
		}
		return nil
	})
	return variant, err
}

type Result struct {
	Variant   string `json:"variant"`
	Users     int    `json:"users"`
	Converted int    `json:"converted"`
}

type Experiment struct {
	Definition
	Status    string     `json:"status"`
	StartedAt *time.Time `json:"started_at"`
	StoppedAt *time.Time `json:"stopped_at"`
	Results   []Result   `json:"results"`
}

func (s *Service) List(ctx context.Context) ([]Experiment, error) {
	out := make([]Experiment, 0, len(definitions))
	for _, d := range definitions {
		e := Experiment{Definition: d, Status: "not_started"}
		var counts []byte
		err := s.pool.QueryRow(ctx,
			`SELECT e.status, e.started_at, e.stopped_at,
			        (SELECT COALESCE(jsonb_object_agg(v.variant, jsonb_build_object('users', v.users, 'converted', v.converted)), '{}'::jsonb) FROM (
			           SELECT x.variant, count(*) AS users,
			                  count(*) FILTER (WHERE EXISTS (SELECT 1 FROM enrollments n WHERE n.user_id = x.user_id AND n.enrolled_at >= x.exposed_at
			                                                 AND n.enrolled_at < COALESCE(e.stopped_at, now()))) AS converted
			           FROM experiment_exposures x WHERE x.experiment_key = e.key GROUP BY x.variant) v)
			 FROM experiments e WHERE e.key = $1`, d.Key).Scan(&e.Status, &e.StartedAt, &e.StoppedAt, &counts)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("experiments: list: %w", err)
		}
		byVariant := map[string]Result{}
		if len(counts) > 0 {
			if err := json.Unmarshal(counts, &byVariant); err != nil {
				return nil, fmt.Errorf("experiments: decode results: %w", err)
			}
		}
		for _, v := range d.Variants {
			r := byVariant[v]
			r.Variant = v
			e.Results = append(e.Results, r)
		}
		out = append(out, e)
	}
	return out, nil
}

func (s *Service) SetRunning(ctx context.Context, actorID, key string, running bool) error {
	if _, err := find(key); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		sql, action := `UPDATE experiments SET status = 'stopped', stopped_at = now() WHERE key = $1 AND status = 'running'`, "experiment.stopped"
		if running {
			sql, action = `INSERT INTO experiments (key) VALUES ($1)
			  ON CONFLICT (key) DO UPDATE SET status = 'running', stopped_at = NULL WHERE experiments.status = 'stopped'`, "experiment.started"
		}
		tag, err := tx.Exec(ctx, sql, key)
		if err != nil {
			return fmt.Errorf("experiments: set status: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return platformaudit.Record(ctx, tx, platformaudit.Entry{ActorID: actorID, Action: action, TargetType: platformaudit.TargetExperiment, TargetID: key})
	})
}
