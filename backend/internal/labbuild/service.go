package labbuild

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labblock"
	"github.com/mindforge/backend/internal/labkinds"
	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/library"
	"github.com/mindforge/backend/internal/storage"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/redis/go-redis/v9"
)

const (
	renderExecTimeoutSeconds = 600
	renderJobTimeoutMS       = 15 * 60 * 1000
	verifyJobTimeoutMS       = 40 * 60 * 1000
	jobMaxRetries            = 2

	stuckBuildGrace    = 10 * time.Minute
	buildRateWindow    = 24 * time.Hour
	outputDir          = "/tmp/mf-out"
	rendererCmd        = "python3 -I /opt/mindforge/mf-build --out " + outputDir
	permCoursesPublish = "courses.publish"
)

type Config struct {
	BuildsPerUserDay int

	VerifyParallelPerOrg int

	ValidatePodsMax int

	BuildDeadline time.Duration
}

func NewConfig(cfg *config.Config) Config {
	return Config{
		BuildsPerUserDay: cfg.LabBuildsPerUserDay, VerifyParallelPerOrg: cfg.LabVerifyParallelPerOrg,
		ValidatePodsMax: cfg.LabBuildValidatePodsMax,
		BuildDeadline:   cfg.LabBuildDeadline,
	}
}

func (s *Service) RegisterJobs(reg *jobs.Registry) {
	reg.Register(HandlerRecipeBuild, s.BuildJob())
	reg.Register(HandlerRecipeVerify, s.VerifyJob())
	reg.Register(HandlerBuildGC, s.BuildGCJob())
	reg.OnDead(HandlerRecipeBuild, s.DeadHook())
	reg.OnDead(HandlerRecipeVerify, s.DeadHook())
	for _, h := range []string{HandlerRecipeBuild, HandlerRecipeVerify} {
		reg.SetMaxConcurrent(h, max(s.cfg.ValidatePodsMax, 1))
	}
	for _, h := range []string{HandlerRecipeBuild, HandlerRecipeVerify, HandlerBuildGC} {
		reg.SetResumable(h)
	}
}

type Service struct {
	pool      *pgxpool.Pool
	rdb       *redis.Client
	runtime   labs.ContainerRuntime
	store     storage.PrivateStore
	labs      *labs.Service
	library   *library.Service
	authoring *labauthor.Service
	jobs      *jobs.Registry
	limiter   *ratelimit.Limiter
	cfg       Config
	repo      *Repo
	labsRepo  *labs.Repo
	sem       *ratelimit.Semaphore
}

func New(pool *pgxpool.Pool, rdb *redis.Client, runtime labs.ContainerRuntime, store storage.PrivateStore,
	labsSvc *labs.Service, lib *library.Service, authoring *labauthor.Service, reg *jobs.Registry, cfg Config) *Service {
	return &Service{
		pool: pool, rdb: rdb, runtime: runtime, store: store, labs: labsSvc, library: lib, authoring: authoring,
		jobs: reg, limiter: ratelimit.New(rdb), cfg: cfg, repo: NewRepo(pool), labsRepo: labs.NewRepo(pool),
		sem: ratelimit.NewSemaphore(rdb),
	}
}

type resolved struct {
	Recipe   *labblock.Recipe
	Analysis *labauthor.Analysis
	Kind     labkinds.Kind
}

func (s *Service) resolveSnapshot(ctx context.Context, snap Snapshot) (*resolved, error) {
	kind, ok := labkinds.Get(snap.LabKind)
	if !ok {
		return nil, fmt.Errorf("%w: %q", labauthor.ErrUnknownLabKind, snap.LabKind)
	}
	ids := make([]string, 0, len(snap.Spec.Blocks))
	for _, b := range snap.Spec.Blocks {
		ids = append(ids, b.BlockVersionID)
	}
	vers, err := s.authoring.Repo().ResolveVersions(ctx, snap.OrgID, ids)
	if err != nil {
		return nil, fmt.Errorf("labbuild.resolveSnapshot: %w", err)
	}
	recipe, missing := labauthor.BuildRecipe(snap.LabKind, snap.OrgID, snap.Spec, vers)
	if len(missing) > 0 {
		return &resolved{Recipe: recipe, Analysis: &labauthor.Analysis{Issues: missing}, Kind: kind}, nil
	}
	return &resolved{Recipe: recipe, Analysis: labauthor.Analyze(recipe), Kind: kind}, nil
}

func variantSeed(recipeHash, variantKey string, specSeed int64) int64 {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", recipeHash, variantKey, specSeed)))
	return int64(binary.BigEndian.Uint64(sum[:8]) &^ (1 << 63))
}

func runSeed(buildID, variantKey, run string, i int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%d", buildID, variantKey, run, i)))
	return hex.EncodeToString(sum[:12])
}

func ptr[T any](v T) *T { return &v }

func (s *Service) enqueue(ctx context.Context, handler, buildID, createdBy string, timeoutMS int) (string, error) {
	job, err := jobs.Enqueue(ctx, s.pool, s.jobs, jobs.EnqueueParams{
		Handler: handler, Priority: jobs.PriorityNormal, Payload: map[string]string{"build_id": buildID},
		MaxRetries: ptr(jobMaxRetries), TimeoutMS: ptr(timeoutMS),
		IdempotencyKey: ptr(handler + ":" + buildID), CreatedBy: ptr(createdBy),
	})
	if err != nil && !errors.Is(err, jobs.ErrDuplicateKey) {
		return "", fmt.Errorf("labbuild.Service.enqueue %s: %w", handler, err)
	}
	return job.ID, nil
}
