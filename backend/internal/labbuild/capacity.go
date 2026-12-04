package labbuild

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	validatePodsSemKey = "labbuild:validate:pods"
	verifySemKeyPrefix = "labbuild:verify:org:"

	podLeaseTTL = 2 * time.Minute

	capacityBackoff = 30 * time.Second
)

var errNoCapacity = errors.New("labbuild: no validation sandbox capacity")

func verifySemKey(org string) string { return verifySemKeyPrefix + org }

type podLease struct {
	Ctx  context.Context
	held []*ratelimit.Lease
}

func (l *podLease) Release() {
	for i := len(l.held) - 1; i >= 0; i-- {
		l.held[i].Release()
	}
}

func (s *Service) acquirePod(ctx context.Context, orgID string) (*podLease, error) {
	global, err := s.sem.TryAcquire(ctx, validatePodsSemKey, max(s.cfg.ValidatePodsMax, 1), podLeaseTTL)
	if err != nil || global == nil {
		return nil, err
	}
	l := &podLease{Ctx: global.Ctx, held: []*ratelimit.Lease{global}}
	if orgID == "" {
		return l, nil
	}
	org, err := s.sem.TryAcquire(global.Ctx, verifySemKey(orgID), max(s.cfg.VerifyParallelPerOrg, 1), podLeaseTTL)
	if err != nil || org == nil {
		l.Release()
		return nil, err
	}
	l.Ctx, l.held = org.Ctx, append(l.held, org)
	return l, nil
}

func (s *Service) deferBuild(ctx context.Context, b *Build, rep Report, cause error) error {
	if s.cfg.BuildDeadline > 0 && time.Since(b.CreatedAt) >= s.cfg.BuildDeadline {
		rep.Error = fmt.Sprintf("no validation sandbox capacity within %s of queueing the build: %v", s.cfg.BuildDeadline, cause)
		return s.failInfra(ctx, b, rep)
	}
	return jobs.RetryAfter(cause, capacityBackoff)
}

func (s *Service) failInfra(ctx context.Context, b *Build, rep Report) error {
	rep.Infra = true
	return s.failBuild(ctx, b, rep)
}
