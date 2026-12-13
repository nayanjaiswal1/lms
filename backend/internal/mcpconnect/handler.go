package mcpconnect

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/interviewprep"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/qbank"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/timeline"
	"github.com/mindforge/backend/internal/wiki"
	"github.com/nayanjaiswal1/kit/llm"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

type Router struct {
	cfg              *config.Config
	pool             *pgxpool.Pool
	repo             *Repo
	coursesRepo      *courses.Repo
	coursesSvc       *courses.Service
	calendarSvc      *calendar.Service
	timeline         *timeline.Service
	mistakesRepo     *mistakes.Repo
	mistakesSvc      *mistakes.Service
	srsRepo          *srs.Repo
	interviewPrepSvc *interviewprep.Service
	qbankSvc         *qbank.Service
	pathsRepo        *paths.Repo
	buddies          *paths.Buddies
	journalRepo      *entries.Repo
	habitSvc         *habit.Service
	wikiSvc          *wiki.Service
	know             *knowledge.Service
	limiter          *ratelimit.Limiter
	perms            *authz.Service
	features         *features.Service

	embedder llm.Embedder
}

func New(cfg *config.Config, pool *pgxpool.Pool, coursesRepo *courses.Repo, coursesSvc *courses.Service, calendarSvc *calendar.Service, mistakesRepo *mistakes.Repo, mistakesSvc *mistakes.Service, srsRepo *srs.Repo, interviewPrepSvc *interviewprep.Service, qbankSvc *qbank.Service, perms *authz.Service, featureSvc *features.Service, embedder llm.Embedder, know *knowledge.Service, limiter *ratelimit.Limiter, rewardsSvc *rewards.Service) *Router {
	return &Router{
		cfg: cfg, pool: pool, repo: NewRepo(pool),
		coursesRepo: coursesRepo, coursesSvc: coursesSvc, calendarSvc: calendarSvc, timeline: timeline.New(pool, calendarSvc, know),
		mistakesRepo: mistakesRepo, mistakesSvc: mistakesSvc, srsRepo: srsRepo,
		interviewPrepSvc: interviewPrepSvc,
		qbankSvc:         qbankSvc,
		pathsRepo:        paths.NewRepo(pool).WithRewards(rewardsSvc),
		buddies:          paths.NewBuddies(pool, nil),
		journalRepo:      entries.NewRepo(pool),
		habitSvc:         habit.NewService(habit.NewRepo(pool)),
		wikiSvc:          wiki.NewService(wiki.NewRepo(pool), coursesRepo),
		perms:            perms,
		know:             know,
		limiter:          limiter,
		features:         featureSvc,
		embedder:         embedder,
	}
}
