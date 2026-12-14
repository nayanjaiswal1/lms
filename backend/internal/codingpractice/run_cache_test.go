package codingpractice

import (
	"context"
	"testing"

	"github.com/nayanjaiswal1/kit/redistest"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/assessment"
)

func TestRunCacheKeySeparatesUsersVersionsAndFieldBoundaries(t *testing.T) {
	c := runCache{rdb: &redis.Client{}, version: "1.0.0"}
	content := assessment.CodingContent{TimeLimitMs: 1000}
	base := c.key(learner{"org", "u1"}, "py", "print(1)", content)
	require.NotEqual(t, base, c.key(learner{"org", "u2"}, "py", "print(1)", content))
	require.NotEqual(t, base, c.key(learner{"org2", "u1"}, "py", "print(1)", content))
	require.NotEqual(t, base, runCache{version: "1.0.1"}.key(learner{"org", "u1"}, "py", "print(1)", content))
	require.NotEqual(t, c.key(learner{"org", "u1"}, "pyp", "rint(1)", content), base)
	require.NotEqual(t, base, c.key(learner{"org", "u1"}, "py", "print(1)", assessment.CodingContent{TimeLimitMs: 2000}))
	require.Equal(t, base, c.key(learner{"org", "u1"}, "py", "print(1)", content))
}

func TestRunCacheSkipsNondeterministicCode(t *testing.T) {
	c := runCache{rdb: &redis.Client{}}
	require.True(t, c.cacheable("print(sum(map(int, input().split())))"))
	for _, src := range []string{"import random\nprint(random.randint(1,9))", "console.log(Date.now())", "import time"} {
		require.False(t, c.cacheable(src), src)
	}
	require.False(t, runCache{}.cacheable("print(1)"))
}

func TestRunCacheRoundTripAndNoTLE(t *testing.T) {
	ctx := context.Background()
	c := runCache{rdb: redistest.New(t), version: "v"}
	ok := assessment.RunResult{Status: "passed", TestsTotal: 1, TestsPassed: 1, Cases: []assessment.CaseResult{{Passed: true, Status: statusAccepted}}}
	c.put(ctx, "k1", ok)
	got, hit := c.get(ctx, "k1")
	require.True(t, hit)
	require.Equal(t, ok.TestsPassed, got.TestsPassed)

	c.put(ctx, "k2", assessment.RunResult{Status: "failed", Cases: []assessment.CaseResult{{Status: "tle"}}})
	_, hit = c.get(ctx, "k2")
	require.False(t, hit)
}
