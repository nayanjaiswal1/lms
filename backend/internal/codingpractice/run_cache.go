package codingpractice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/metrics"
)

const runCacheTTL = time.Hour

var nondeterministic = regexp.MustCompile(`(?i)\b(rand\w*|random|time|date|now|clock|uuid\w*|urandom|socket|http\w*|fetch|requests|urllib|net|getenv|environ|thread\w*|goroutine|go\s+func|async|await|setTimeout|Instant|System\.nanoTime|currentTimeMillis)\b`)

type runCache struct {
	rdb     *redis.Client
	version string
}

func (c runCache) key(l learner, language, code string, content assessment.CodingContent) string {
	raw, _ := json.Marshal([]any{c.version, l.orgID, l.userID, language, code, content.TestCases, content.TimeLimitMs, content.MemoryLimitKb, content.Runtime, content.SandboxImage})
	sum := sha256.Sum256(raw)
	return "cp:run:" + hex.EncodeToString(sum[:])
}

func (c runCache) cacheable(code string) bool {
	return c.rdb != nil && !nondeterministic.MatchString(code)
}

func (c runCache) get(ctx context.Context, key string) (assessment.RunResult, bool) {
	raw, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.WarnContext(ctx, "codingpractice: run cache get", "error", err)
		}
		return assessment.RunResult{}, false
	}
	var r assessment.RunResult
	if err := json.Unmarshal(raw, &r); err != nil {
		return assessment.RunResult{}, false
	}
	return r, true
}

func (c runCache) put(ctx context.Context, key string, r assessment.RunResult) {
	if slices.ContainsFunc(r.Cases, func(cr assessment.CaseResult) bool { return cr.Status == "tle" }) {
		return
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return
	}
	if err := c.rdb.Set(ctx, key, raw, runCacheTTL).Err(); err != nil {
		slog.WarnContext(ctx, "codingpractice: run cache set", "error", err)
	}
}

func (s *service) cachedRun(ctx context.Context, l learner, language, code string, content assessment.CodingContent) (assessment.RunResult, error) {
	if !s.cache.cacheable(code) {
		metrics.CodeRunCache("skip")
		return s.execute(ctx, language, code, content)
	}
	key := s.cache.key(l, language, code, content)
	if r, ok := s.cache.get(ctx, key); ok {
		metrics.CodeRunCache("hit")
		return r, nil
	}
	metrics.CodeRunCache("miss")
	r, err := s.execute(ctx, language, code, content)
	if err == nil {
		s.cache.put(ctx, key, r)
	}
	return r, err
}
