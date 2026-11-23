package mcpconnect

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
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
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/systemdesign"
	"github.com/mindforge/backend/internal/timeline"
	"github.com/mindforge/backend/internal/wiki"
)

// Router wires the mcpconnect domain — OAuth 2.1+PKCE for external MCP
// clients, plus the MCP tool server itself — into the main chi router.
// Every tool delegates to an existing domain (courses, calendar, mistakes,
// srs, interviewprep, systemdesign); this package owns no content, progress,
// or event data of its own beyond connection/token bookkeeping.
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
	systemDesignSvc  *systemdesign.Service
	pathsRepo        *paths.Repo
	buddies          *paths.Buddies
	journalRepo      *entries.Repo
	habitSvc         *habit.Service
	wikiSvc          *wiki.Service
	know             *knowledge.Service
	limiter          *ratelimit.Limiter // nil disables the record_knowledge rate limit
	perms            *authz.Service
	features         *features.Service
	// embedder is nil when embeddings are not configured; related.go then matches by trigram only.
	embedder ai.Embedder
}

// New builds the mcpconnect Router with its full dependency graph.
// coursesRepo/coursesSvc/calendarSvc/mistakesRepo/mistakesSvc/srsRepo/
// interviewPrepSvc/systemDesignSvc are the exact same instances the rest of
// the API router shares, so MCP tool calls are authorized by the identical
// rules — and enforce the identical daily rate limit, in interviewPrepSvc's
// case — as the student-facing API. pathsRepo is a fresh *paths.Repo over
// the same pool rather than the shared paths.Handler's instance — paths.Repo
// is a stateless pool wrapper (no service-layer state to diverge from), the
// same choice cmd/server/main.go already makes for its own standalone
// assessment.Handler and secrets vault instances. perms resolves the wiki
// tools' Access from the caller's live permission set.
func New(cfg *config.Config, pool *pgxpool.Pool, coursesRepo *courses.Repo, coursesSvc *courses.Service, calendarSvc *calendar.Service, mistakesRepo *mistakes.Repo, mistakesSvc *mistakes.Service, srsRepo *srs.Repo, interviewPrepSvc *interviewprep.Service, systemDesignSvc *systemdesign.Service, perms *authz.Service, featureSvc *features.Service, embedder ai.Embedder, know *knowledge.Service, limiter *ratelimit.Limiter) *Router {
	return &Router{
		cfg: cfg, pool: pool, repo: NewRepo(pool),
		coursesRepo: coursesRepo, coursesSvc: coursesSvc, calendarSvc: calendarSvc, timeline: timeline.New(pool, calendarSvc, know),
		mistakesRepo: mistakesRepo, mistakesSvc: mistakesSvc, srsRepo: srsRepo,
		interviewPrepSvc: interviewPrepSvc, systemDesignSvc: systemDesignSvc,
		pathsRepo:   paths.NewRepo(pool),
		buddies:     paths.NewBuddies(pool, nil),
		journalRepo: entries.NewRepo(pool),
		habitSvc:    habit.NewService(habit.NewRepo(pool)),
		wikiSvc:     wiki.NewService(wiki.NewRepo(pool), coursesRepo),
		perms:       perms,
		know:        know,
		limiter:     limiter,
		features:    featureSvc,
		embedder:    embedder,
	}
}
