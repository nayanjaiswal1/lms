package workspace

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/gitlab"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/orgs"
	"github.com/mindforge/backend/internal/profile"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

type Deps struct {
	Pool    *pgxpool.Pool
	Cfg     *config.Config
	Perms   PermissionChecker
	Invites *orgs.InviteService
	Notif   *notifications.Service
	AI      ai.LLMProvider
	Jobs    *jobs.Registry
	Limiter *ratelimit.Limiter

	Profile *profile.Repo

	Calendar *calendar.Service

	Gitlab *gitlab.Service

	Certificates *certificates.Service

	Now func() time.Time
}

type Service struct {
	repo     *Repo
	pool     *pgxpool.Pool
	cfg      *config.Config
	perms    PermissionChecker
	invites  *orgs.InviteService
	notif    *notifications.Service
	ai       ai.LLMProvider
	jobs     *jobs.Registry
	limiter  *ratelimit.Limiter
	profile  *profile.Repo
	calendar *calendar.Service
	gitlab   *gitlab.Service
	certs    *certificates.Service
	now      func() time.Time
}

func NewService(d Deps) *Service {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		repo:     NewRepo(d.Pool),
		pool:     d.Pool,
		cfg:      d.Cfg,
		perms:    d.Perms,
		invites:  d.Invites,
		notif:    d.Notif,
		ai:       d.AI,
		jobs:     d.Jobs,
		limiter:  d.Limiter,
		profile:  d.Profile,
		calendar: d.Calendar,
		gitlab:   d.Gitlab,
		certs:    d.Certificates,
		now:      now,
	}
}

func (s *Service) Repo() *Repo { return s.repo }
