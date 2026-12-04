package labs

import (
	"context"
	"fmt"
	"time"
)

type ContainerInfo struct {
	ID        string
	Name      string
	CreatedAt time.Time

	StartedAt time.Time
}

type ContainerRuntime interface {
	Start(ctx context.Context, sessionID string, resetCount int, image string) (containerID, containerHost string, err error)

	StartWarm(ctx context.Context, warmID string, image string) (containerID, containerHost string, err error)

	StartValidation(ctx context.Context, id string, image string) (containerID, containerHost string, err error)

	Kill(ctx context.Context, containerID string) error

	Exec(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error)

	ExecStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error)

	ExecCapture(ctx context.Context, containerID, script string, maxBytes int) (stdout, stderr string, exitCode int, err error)

	ExecSetup(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error)

	IsRunning(ctx context.Context, containerID string) bool

	Pause(ctx context.Context, containerID string) error

	Unpause(ctx context.Context, containerID string) error

	CPUPercent(ctx context.Context, containerID string) (float64, error)

	List(ctx context.Context, namePrefix string) ([]ContainerInfo, error)

	Classify(image string) ImageProfile
}

type IsolatedStarter interface {
	StartIsolatedValidation(ctx context.Context, id string, image string) (containerID, containerHost string, err error)
}

var _ IsolatedStarter = (*DockerContainerService)(nil)

type QuotaReporter interface {
	StorageQuotaEnforced() bool
}

var _ QuotaReporter = (*DockerContainerService)(nil)

const (
	ReadinessProbePath = "/usr/local/bin/lab-ready"

	ReadinessProbeTimeoutSeconds = 10

	ReadinessPollInterval = 1 * time.Second
)

const readinessProbeScript = `[ -x ` + ReadinessProbePath + ` ] || exit 0; exec ` + ReadinessProbePath

func ProbeContainerReady(ctx context.Context, rt ContainerRuntime, containerID string) bool {
	_, _, exitCode, err := rt.Exec(ctx, containerID, readinessProbeScript, ReadinessProbeTimeoutSeconds)
	return err == nil && exitCode == 0
}

func WaitContainerReady(ctx context.Context, rt ContainerRuntime, containerID string) (time.Duration, error) {
	start := time.Now()
	for {
		if ProbeContainerReady(ctx, rt, containerID) {
			return time.Since(start), nil
		}
		if !rt.IsRunning(ctx, containerID) {
			return time.Since(start), fmt.Errorf("labs.WaitContainerReady: sandbox %s exited before becoming ready", containerID)
		}
		select {
		case <-time.After(ReadinessPollInterval):
		case <-ctx.Done():
			return time.Since(start), fmt.Errorf("labs.WaitContainerReady: sandbox %s not ready after %s: %w", containerID, time.Since(start).Round(time.Second), ctx.Err())
		}
	}
}
