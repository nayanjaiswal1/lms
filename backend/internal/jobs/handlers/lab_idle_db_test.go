package handlers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/labs"
	"github.com/mindforge/backend/internal/testdb"
)

type noPauseRuntime struct{ cpuRuntime }

func (*noPauseRuntime) Pause(context.Context, string) error { return labs.ErrPauseUnsupported }

func TestIdleSessionLivesAsLongWithoutPauseSupport(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	seedMonitoredSession(t, ctx, pool, "short-break", "aaa111aaa111", "20 minutes")
	seedMonitoredSession(t, ctx, pool, "gone", "bbb222bbb222", "50 minutes")
	rt := &noPauseRuntime{}
	require.NoError(t, NewLabExpireHandler(pool, nil, rt, nil).pauseIdleRunning(ctx))
	require.Equal(t, []string{"bbb222bbb222"}, rt.killed)
}
