package main

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/redis/go-redis/v9"
)

const (
	wsReadLimitBytes = 1 << 20

	maxConnsPerUser = 5
)

func parseAllowedOrigins(csv string) []string {
	var out []string
	for _, o := range strings.Split(csv, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			out = append(out, strings.ToLower(o))
		}
	}
	return out
}

func originAllowed(r *http.Request, allowed []string) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	norm := strings.ToLower(u.Scheme + "://" + u.Host)
	for _, a := range allowed {
		if a == norm {
			return true
		}
	}
	return false
}

const connLeaseTTL = 30 * time.Second

type connLimiter struct {
	sem *ratelimit.Semaphore
}

func newConnLimiter(rdb *redis.Client) *connLimiter {
	return &connLimiter{sem: ratelimit.NewSemaphore(rdb)}
}

func (l *connLimiter) acquire(ctx context.Context, userID string) (*ratelimit.Lease, error) {
	return l.sem.TryAcquire(ctx, "labproxy:conns:"+userID, maxConnsPerUser, connLeaseTTL)
}
