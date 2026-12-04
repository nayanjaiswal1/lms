package labs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type DockerContainerService struct {
	profiles map[string]ImageProfile
	limits   RuntimeLimits
	network  NetworkPolicy

	routedValidation bool
}

func (c *DockerContainerService) WithRoutedValidation() *DockerContainerService {
	c.routedValidation = true
	return c
}

type RuntimeLimits struct {
	PidsLimit int

	StorageQuota bool
}

type NetworkPolicy struct {
	PerSession bool

	Internal bool

	ProxyContainer string
}

func (c *DockerContainerService) SetHardening(l RuntimeLimits, n NetworkPolicy) {
	c.limits, c.network = l, n
}

func (c *DockerContainerService) StorageQuotaEnforced() bool { return c.limits.StorageQuota }

func NewDockerContainerService(profiles map[string]ImageProfile) *DockerContainerService {
	if profiles == nil {
		profiles = map[string]ImageProfile{}
	}
	return &DockerContainerService{profiles: profiles}
}

func (c *DockerContainerService) Classify(image string) ImageProfile {
	return c.profiles[image]
}

func (c *DockerContainerService) Start(ctx context.Context, sessionID string, resetCount int, image string) (containerID, containerHost string, err error) {
	return c.startNamed(ctx, fmt.Sprintf("mindforge-lab-%s-%d", sessionID, resetCount), image)
}

func (c *DockerContainerService) StartWarm(ctx context.Context, warmID string, image string) (containerID, containerHost string, err error) {
	return c.startNamed(ctx, WarmContainerNamePrefix+warmID, image)
}

func (c *DockerContainerService) StartValidation(ctx context.Context, id string, image string) (containerID, containerHost string, err error) {
	return c.startNamed(ctx, ValidationContainerNamePrefix+id, image)
}

func (c *DockerContainerService) StartIsolatedValidation(ctx context.Context, id string, image string) (containerID, containerHost string, err error) {
	return c.start(ctx, ValidationContainerNamePrefix+id, image, true)
}

func (c *DockerContainerService) buildRunArgs(name, image string) []string {
	return c.buildRunArgsNet(name, image, false)
}

func (c *DockerContainerService) buildRunArgsNet(name, image string, isolated bool) []string {
	profile := c.Classify(image)

	cpu := profile.CPU
	if cpu == "" {
		cpu = ContainerCPU
	}
	memMB := profile.MemoryMB
	if memMB == 0 {
		memMB = ContainerMemoryMB
	}
	network := c.networkFor(name, profile)
	if isolated {
		network = c.isolatedNetworkFor(profile)
	}
	pids := profile.PidsLimit
	if pids == 0 {
		pids = c.limits.PidsLimit
	}
	if pids == 0 {
		pids = DefaultContainerPidsLimit
	}
	mem := fmt.Sprintf("%dm", memMB)

	args := []string{"run", "-d", "--name", name, "--cpus", cpu, "--memory", mem, "--memory-swap", mem,
		"--pids-limit", strconv.Itoa(pids),
		"--ulimit", fmt.Sprintf("nofile=%d:%d", ContainerNofileLimit, ContainerNofileLimit),
		"--ulimit", "core=0"}
	if c.limits.StorageQuota {
		args = append(args, "--storage-opt", storageOptSize(profile))
	}

	switch profile.DockerMechanism {
	case "sysbox-runc":

		args = append(args, "--cap-drop", "ALL", "--runtime", "sysbox-runc")
	case "rootless-dind":

		args = append(args,
			"--cap-drop", "ALL",
			"--cap-add", "SYS_ADMIN",
			"--cap-add", "SETUID",
			"--cap-add", "SETGID",
			"--cap-add", "NET_ADMIN",
			"--device", "/dev/fuse",
			"--device", "/dev/net/tun",
			"--security-opt", "seccomp=unconfined",
			"--security-opt", "apparmor=unconfined",
		)
	default:
		args = append(args, "--cap-drop", "ALL", "--security-opt", "no-new-privileges")
	}

	return append(args, "--network", network, "--restart", "no", image)
}

const NoEgressNetwork = "mindforge-validate-noegress"

func (c *DockerContainerService) isolatedNetworkFor(profile ImageProfile) string {
	if profile.Elevated || c.routedValidation {
		return NoEgressNetwork
	}
	return "none"
}

func ensureNoEgressNetwork(ctx context.Context) error {
	if _, err := runCmd(ctx, "docker", "network", "inspect", NoEgressNetwork); err == nil {
		return nil
	}
	if _, err := runCmd(ctx, "docker", "network", "create", "--opt", "com.docker.network.bridge.enable_ip_masquerade=false", NoEgressNetwork); err != nil {
		if _, ierr := runCmd(ctx, "docker", "network", "inspect", NoEgressNetwork); ierr == nil {
			return nil
		}
		return fmt.Errorf("labs.ensureNoEgressNetwork: %w", err)
	}
	return nil
}

func storageOptSize(profile ImageProfile) string {
	diskGB := profile.DiskGB
	if diskGB == 0 {
		diskGB = ContainerDiskGB
	}
	return fmt.Sprintf("size=%dG", diskGB)
}

func (c *DockerContainerService) ProbeStorageQuota(ctx context.Context, image string) error {
	name := ProbeContainerNamePrefix + strconv.FormatInt(time.Now().UnixNano(), 36)
	if _, err := runCmd(ctx, "docker", "create", "--name", name, "--storage-opt", "size=1G", image); err != nil {
		return fmt.Errorf("labs.DockerContainerService.ProbeStorageQuota: storage-opt unsupported (need overlay2 on XFS with pquota): %w", err)
	}
	if _, err := runCmd(ctx, "docker", "rm", "-f", name); err != nil {
		return fmt.Errorf("labs.DockerContainerService.ProbeStorageQuota: remove probe: %w", err)
	}
	return nil
}

func (c *DockerContainerService) networkFor(name string, profile ImageProfile) string {
	switch {
	case profile.Network != "":
		return profile.Network
	case c.network.PerSession:
		return name
	default:
		return SharedLabNetwork
	}
}

func (c *DockerContainerService) usesSessionNetwork(name string, profile ImageProfile) bool {
	return c.network.PerSession && c.networkFor(name, profile) == name
}

func (c *DockerContainerService) sessionNetworkCreateArgs(name string) []string {
	args := []string{"network", "create", "--label", SessionNetworkLabel}
	if c.network.Internal {
		args = append(args, "--internal")
	}
	return append(args, name)
}

func (c *DockerContainerService) sessionNetworkConnectArgs(name string) []string {
	return []string{"network", "connect", name, c.network.ProxyContainer}
}

func (c *DockerContainerService) startNamed(ctx context.Context, name, image string) (containerID, containerHost string, err error) {
	return c.start(ctx, name, image, false)
}

func (c *DockerContainerService) start(ctx context.Context, name, image string, isolated bool) (containerID, containerHost string, err error) {
	profile := c.Classify(image)
	perSession := !isolated && c.usesSessionNetwork(name, profile)
	if perSession {
		if c.network.ProxyContainer == "" {
			return "", "", errors.New("labs.DockerContainerService.Start: per-session networks need LABS_PROXY_CONTAINER")
		}
		if _, err := runCmd(ctx, "docker", c.sessionNetworkCreateArgs(name)...); err != nil {
			return "", "", fmt.Errorf("labs.DockerContainerService.Start: network create: %w", err)
		}
		if _, err := runCmd(ctx, "docker", c.sessionNetworkConnectArgs(name)...); err != nil {
			c.removeNetwork(name)
			return "", "", fmt.Errorf("labs.DockerContainerService.Start: network connect proxy: %w", err)
		}
	}

	if isolated && c.isolatedNetworkFor(profile) == NoEgressNetwork {
		if err := ensureNoEgressNetwork(ctx); err != nil {
			return "", "", err
		}
	}
	out, err := runCmd(ctx, "docker", c.buildRunArgsNet(name, image, isolated)...)
	if err != nil {
		if perSession {
			c.removeNetwork(name)
		}
		return "", "", fmt.Errorf("labs.DockerContainerService.Start: docker run: %w", err)
	}
	containerID = strings.TrimSpace(out)

	if len(containerID) < 12 {
		_ = c.Kill(context.Background(), containerID)
		if perSession {
			c.removeNetwork(name)
		}
		return "", "", fmt.Errorf("labs.DockerContainerService.Start: docker run returned an unusable container id %q", containerID)
	}

	containerHost = fmt.Sprintf("%s:7681", containerID[:12])
	return containerID, containerHost, nil
}

func (c *DockerContainerService) removeNetwork(name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if c.network.ProxyContainer != "" {
		_, _ = runCmd(ctx, "docker", "network", "disconnect", "-f", name, c.network.ProxyContainer)
	}
	_, _ = runCmd(ctx, "docker", "network", "rm", name)
}

func (c *DockerContainerService) Kill(ctx context.Context, containerID string) error {
	var name string
	if c.network.PerSession {
		if out, err := runCmd(ctx, "docker", "inspect", "--format", "{{.Name}}", containerID); err == nil {
			name = strings.TrimPrefix(strings.TrimSpace(out), "/")
		}
	}
	if _, err := runCmd(ctx, "docker", "rm", "-f", "-v", containerID); err != nil {
		return fmt.Errorf("labs.DockerContainerService.Kill: %w", err)
	}
	if name != "" {
		c.removeNetwork(name)
	}
	return nil
}

func (c *DockerContainerService) Pause(ctx context.Context, containerID string) error {
	if _, err := runCmd(ctx, "docker", "pause", containerID); err != nil {
		return fmt.Errorf("labs.DockerContainerService.Pause: %w", err)
	}
	return nil
}

func (c *DockerContainerService) CPUPercent(ctx context.Context, containerID string) (float64, error) {
	out, err := runCmd(ctx, "docker", "stats", "--no-stream", "--format", "{{.CPUPerc}}", containerID)
	if err != nil {
		return 0, fmt.Errorf("labs.DockerContainerService.CPUPercent: %w", err)
	}
	pct, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(out), "%"), 64)
	if err != nil {
		return 0, fmt.Errorf("labs.DockerContainerService.CPUPercent: parse %q: %w", strings.TrimSpace(out), err)
	}
	return pct, nil
}

func (c *DockerContainerService) Unpause(ctx context.Context, containerID string) error {
	if _, err := runCmd(ctx, "docker", "unpause", containerID); err != nil {
		return fmt.Errorf("labs.DockerContainerService.Unpause: %w", err)
	}
	return nil
}

func (c *DockerContainerService) Exec(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return c.execWithStdin(ctx, containerID, script, nil, timeoutSec)
}

func (c *DockerContainerService) ExecStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return c.execWithStdin(ctx, containerID, script, stdin, timeoutSec)
}

func (c *DockerContainerService) ExecSetup(ctx context.Context, containerID, script string, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return c.execAs(ctx, "", containerID, script, nil, timeoutSec)
}

func (c *DockerContainerService) ExecCapture(ctx context.Context, containerID, script string, maxBytes int) (stdout, stderr string, exitCode int, err error) {
	cmd := exec.CommandContext(ctx, "docker", "exec", "--user", "labuser", containerID, "bash", "-c", script)
	outBuf, errBuf := newBoundedBufferN(maxBytes), newBoundedBufferN(MaxExecOutputBytes)
	cmd.Stdout = outBuf
	cmd.Stderr = errBuf
	err = cmd.Run()
	stdout, stderr = outBuf.String(), errBuf.String()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return stdout, stderr, exitErr.ExitCode(), nil
		}
		return stdout, stderr, -1, fmt.Errorf("labs.DockerContainerService.ExecCapture: %w", err)
	}
	return stdout, stderr, 0, nil
}

func (c *DockerContainerService) execWithStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	return c.execAs(ctx, "labuser", containerID, script, stdin, timeoutSec)
}

func (c *DockerContainerService) execAs(ctx context.Context, user, containerID, script string, stdin []byte, timeoutSec int) (stdout, stderr string, exitCode int, err error) {
	escaped := strings.ReplaceAll(script, "'", "'\\''")
	args := []string{"exec"}
	if stdin != nil {
		args = append(args, "-i")
	}
	if user != "" {
		args = append(args, "--user", user)
	}
	args = append(args, containerID,
		"bash", "-c", fmt.Sprintf("timeout %d bash -c '%s'", timeoutSec, escaped))
	cmd := exec.CommandContext(ctx, "docker", args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	outBuf, errBuf := newBoundedBuffer(), newBoundedBuffer()
	cmd.Stdout = outBuf
	cmd.Stderr = errBuf
	err = cmd.Run()
	stdout = outBuf.String()
	stderr = errBuf.String()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return stdout, stderr, exitErr.ExitCode(), nil
		}
		return stdout, stderr, -1, fmt.Errorf("labs.DockerContainerService.Exec: %w", err)
	}
	return stdout, stderr, 0, nil
}

type boundedBuffer struct {
	buf       bytes.Buffer
	truncated bool
	limit     int
}

func newBoundedBuffer() *boundedBuffer { return newBoundedBufferN(MaxExecOutputBytes) }

func newBoundedBufferN(limit int) *boundedBuffer { return &boundedBuffer{limit: limit} }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.buf.Len(); room > 0 {
		if len(p) <= room {
			return b.buf.Write(p)
		}
		if _, err := b.buf.Write(p[:room]); err != nil {
			return 0, fmt.Errorf("labs.Write: %w", err)
		}
	}
	b.truncated = true
	return len(p), nil
}

func (b *boundedBuffer) String() string {
	if b.truncated {
		return b.buf.String() + "\n…(output truncated)"
	}
	return b.buf.String()
}

func (c *DockerContainerService) IsRunning(ctx context.Context, containerID string) bool {
	out, err := runCmd(ctx, "docker", "inspect", "--format", "{{.State.Running}}", containerID)
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) == "true"
}

var dockerPSCreatedAtLayouts = []string{
	"2006-01-02 15:04:05 -0700 MST",
	"2006-01-02 15:04:05.999999999 -0700 MST",
}

func parseDockerPSCreatedAt(s string) (time.Time, error) {
	var lastErr error
	for _, layout := range dockerPSCreatedAtLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		} else {
			lastErr = err
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized docker ps CreatedAt format %q: %w", s, lastErr)
}

func (c *DockerContainerService) List(ctx context.Context, namePrefix string) ([]ContainerInfo, error) {
	out, err := runCmd(ctx, "docker", "ps", "-a",
		"--filter", "name="+namePrefix,
		"--format", "{{.Names}}\t{{.ID}}\t{{.CreatedAt}}",
	)
	if err != nil {
		return nil, fmt.Errorf("labs.DockerContainerService.List: %w", err)
	}
	var infos []ContainerInfo
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		createdAt, parseErr := parseDockerPSCreatedAt(parts[2])
		if parseErr != nil {
			createdAt = time.Now()
		}
		infos = append(infos, ContainerInfo{Name: parts[0], ID: parts[1], CreatedAt: createdAt})
	}
	return infos, nil
}

func runCmd(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		if stderr := strings.TrimSpace(errBuf.String()); stderr != "" {
			return "", fmt.Errorf("%w: %s", err, stderr)
		}
		return "", fmt.Errorf("labs.runCmd: %w", err)
	}
	return outBuf.String(), nil
}
