package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	kitmw "github.com/nayanjaiswal1/kit/middleware"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/redis/go-redis/v9"
)

// RateLimit returns a middleware that enforces a sliding-window request limit
// per client IP per URL path.
//
// The window itself lives in internal/ratelimit so auth handlers can apply a
// second, account-scoped limit on the same request without an import cycle.
// The IP limit alone is not sufficient for credential-stuffing defence: every
// browser-facing auth call reaches this service from the Next.js server, so a
// great many users share one source address (see RealIP and
// auth.Handler.limitByAccount).
//
// A Retry-After header is always included on 429 responses.
func RateLimit(rdb *redis.Client, max int, window time.Duration) func(http.Handler) http.Handler {
	limiter := ratelimit.New(rdb)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := "rl:" + r.URL.Path + ":" + kitmw.ClientIP(r)
			if allowed, retryAfter := limiter.Allow(r.Context(), key, max, window); !allowed {
				writeTooMany(w, retryAfter)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// PathLimit is one per-IP limit applied to every request whose path starts
// with Prefix. Requests sharing a Bucket share one budget per client IP, so a
// scanner cannot dodge the limit by varying the path (attempt tokens, short
// codes).
type PathLimit struct {
	Prefix string
	Bucket string
	Max    int
	Window time.Duration
}

// RateLimitPaths enforces the first PathLimit whose Prefix matches the
// request, per client IP. Requests matching no rule pass through untouched.
// Used for the unauthenticated surface (public tests, OAuth, MCP, certificate
// lookup), which sits outside every authenticated group.
func RateLimitPaths(rdb *redis.Client, rules []PathLimit) func(http.Handler) http.Handler {
	limiter := ratelimit.New(rdb)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, rule := range rules {
				if !strings.HasPrefix(r.URL.Path, rule.Prefix) {
					continue
				}
				key := "rl:" + rule.Bucket + ":" + kitmw.ClientIP(r)
				if allowed, retryAfter := limiter.Allow(r.Context(), key, rule.Max, rule.Window); !allowed {
					writeTooMany(w, retryAfter)
					return
				}
				break
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitUser enforces a per-user request budget on an authenticated group.
// It must run after RequireAuth.
func RateLimitUser(rdb *redis.Client, max int, window time.Duration) func(http.Handler) http.Handler {
	limiter := ratelimit.New(rdb)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			if allowed, retryAfter := limiter.Allow(r.Context(), "rl:user:"+claims.UserID, max, window); !allowed {
				writeTooMany(w, retryAfter)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeTooMany(w http.ResponseWriter, retryAfter time.Duration) {
	w.Header().Set("Retry-After", fmt.Sprintf("%d", ratelimit.RetryAfterSeconds(retryAfter)))
	httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
}
