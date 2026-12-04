package labbuild

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/labkinds"
	"github.com/redis/go-redis/v9"
)

const (
	runtimeStampPath = "/opt/mindforge/RUNTIME_ID"

	unstampedPrefix = "unstamped:"

	runtimeCacheTTL  = 5 * time.Minute
	runtimeKeyPrefix = "labbuild:runtime:"

	runtimeLastKeyPrefix = "labbuild:runtime:last:"
	runtimeLastTTL       = 30 * 24 * time.Hour
	runtimeProbeSecs     = 30

	runtimeProbeTimeout = 60 * time.Second
)

func (s *Service) runtimeID(ctx context.Context, kindName string) (string, error) {
	kind, ok := labkinds.Get(kindName)
	if !ok {
		return "", fmt.Errorf("labbuild.runtimeID: unknown lab kind %q", kindName)
	}
	image := kind.Image()
	key := runtimeKeyPrefix + image
	if id, err := s.rdb.Get(ctx, key).Result(); err == nil {
		return id, nil
	} else if !errors.Is(err, redis.Nil) {
		return "", fmt.Errorf("labbuild.runtimeID: cache: %w", err)
	}
	id, probeErr := s.probeRuntime(ctx, image)
	if probeErr != nil {
		last, err := s.rdb.Get(ctx, runtimeLastKeyPrefix+image).Result()
		if err != nil {
			return "", fmt.Errorf("labbuild.runtimeID: %w (no last known stamp: %v)", probeErr, err)
		}
		slog.Warn("labbuild: runtime probe failed, using the last known stamp", "image", image, "error", probeErr)
		return last, nil
	}
	if _, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, key, id, runtimeCacheTTL)
		p.Set(ctx, runtimeLastKeyPrefix+image, id, runtimeLastTTL)
		return nil
	}); err != nil {
		return "", fmt.Errorf("labbuild.runtimeID: cache: %w", err)
	}
	return id, nil
}

func (s *Service) probeRuntime(ctx context.Context, image string) (string, error) {
	lease, err := s.acquirePod(ctx, "")
	if err != nil {
		return "", fmt.Errorf("labbuild.probeRuntime: %w", err)
	}
	if lease == nil {
		return "", errNoCapacity
	}
	defer lease.Release()
	pctx, cancel := context.WithTimeout(lease.Ctx, runtimeProbeTimeout)
	defer cancel()
	containerID, _, err := s.runtime.StartValidation(pctx, "runtime-"+strings.ReplaceAll(uuid.NewString(), "-", ""), image)
	if err != nil {
		return "", fmt.Errorf("labbuild.probeRuntime: start probe sandbox: %w", err)
	}
	defer func() { _ = s.runtime.Kill(context.Background(), containerID) }()
	stdout, _, _, err := s.runtime.Exec(pctx, containerID, "cat "+runtimeStampPath+" 2>/dev/null || true", runtimeProbeSecs)
	if err != nil {
		return "", fmt.Errorf("labbuild.probeRuntime: read stamp: %w", err)
	}
	if id := strings.TrimSpace(stdout); id != "" {
		return id, nil
	}
	return unstampedPrefix + image, nil
}
