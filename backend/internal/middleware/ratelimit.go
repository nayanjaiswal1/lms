package middleware

import (
	"context"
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

type PathLimit struct {
	Prefix string
	Bucket string
	Max    int
	Window time.Duration
}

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

type skipUserLimitKey struct{}

func WithoutUserRateLimit(ctx context.Context) context.Context {
	return context.WithValue(ctx, skipUserLimitKey{}, true)
}

func RateLimitUser(rdb *redis.Client, max int, window time.Duration) func(http.Handler) http.Handler {
	limiter := ratelimit.New(rdb)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok || r.Context().Value(skipUserLimitKey{}) != nil {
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
