package labs

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
)

const WorkspaceDir = "/home/labuser/work"

const labWorkdir = WorkspaceDir

const fileExecTimeoutSec = 10
const resourcesExecTimeoutSec = 15

type LabFileEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type ValidateResult struct {
	Valid  bool   `json:"valid"`
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
}

func resolveWorkdirPath(rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", fmt.Errorf("%w: path is required", ErrInvalidPath)
	}
	if path.IsAbs(rel) {
		return "", fmt.Errorf("%w: path must be relative", ErrInvalidPath)
	}
	cleaned := path.Clean(rel)
	if cleaned == "." || cleaned == ".." || cleaned == "/" ||
		strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("%w: path escapes the lab workdir", ErrInvalidPath)
	}
	return cleaned, nil
}

func containerPath(rel string) string {
	return labWorkdir + "/" + rel
}

func hasKubectl(environment string) bool {
	return strings.Contains(environment, "k8s")
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func (s *Service) loadRunnableSession(ctx context.Context, sessionID, userID string) (*LabSession, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.loadRunnableSession: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.loadRunnableSession: %w", err)
	}

	if session.Status != SessionStatusRunning && session.Status != SessionStatusPaused {
		return nil, ErrSessionNotRunning
	}
	if err := s.ensureContainerResumed(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.Service: %w", err)
	}
	return session, nil
}

func (s *Service) ListFiles(ctx context.Context, sessionID, userID string) ([]LabFileEntry, error) {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.ListFiles: %w", err)
	}

	script := fmt.Sprintf(
		`cd %s && mkdir -p %s && find . -mindepth 1 | while IFS= read -r f; do rel=${f#./}; if [ -d "$f" ]; then echo "d $rel"; else echo "f $rel"; fi; done`,
		shellQuote(labWorkdir), shellQuote(labWorkdir),
	)
	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ListFiles: exec: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("labs.Service.ListFiles: find failed: %s", stderr)
	}

	entries := []LabFileEntry{}
	for _, line := range strings.Split(strings.TrimRight(stdout, "\n"), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		if len(parts) != 2 {
			continue
		}
		typ := "file"
		if parts[0] == "d" {
			typ = "dir"
		}
		entries = append(entries, LabFileEntry{Path: parts[1], Type: typ})
	}
	return entries, nil
}

func (s *Service) ReadFile(ctx context.Context, sessionID, userID, relPath string) (string, error) {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return "", fmt.Errorf("labs.ReadFile: %w", err)
	}
	rel, err := resolveWorkdirPath(relPath)
	if err != nil {
		return "", fmt.Errorf("labs.ReadFile: %w", err)
	}

	script := fmt.Sprintf("cat %s", shellQuote(containerPath(rel)))
	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return "", fmt.Errorf("labs.Service.ReadFile: exec: %w", err)
	}
	if exitCode != 0 {
		return "", fmt.Errorf("labs.Service.ReadFile: %w: %s", ErrNotFound, stderr)
	}
	return stdout, nil
}

func (s *Service) WriteFile(ctx context.Context, sessionID, userID, relPath, content string) error {
	if len(content) > MaxWriteFileBytes {
		return ErrContentTooLarge
	}

	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.WriteFile: %w", err)
	}
	rel, err := resolveWorkdirPath(relPath)
	if err != nil {
		return fmt.Errorf("labs.WriteFile: %w", err)
	}

	full := containerPath(rel)
	dir := path.Dir(full)

	script := fmt.Sprintf("mkdir -p %s && cat > %s", shellQuote(dir), shellQuote(full))
	_, stderr, exitCode, err := s.container.ExecStdin(ctx, *session.ContainerID, script, []byte(content), fileExecTimeoutSec)
	if err != nil {
		return fmt.Errorf("labs.Service.WriteFile: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.WriteFile: write failed: %s", stderr)
	}
	return nil
}

func (s *Service) CreateDirectory(ctx context.Context, sessionID, userID, relPath string) error {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.CreateDirectory: %w", err)
	}
	rel, err := resolveWorkdirPath(relPath)
	if err != nil {
		return fmt.Errorf("labs.CreateDirectory: %w", err)
	}

	script := fmt.Sprintf("mkdir -p %s", shellQuote(containerPath(rel)))
	_, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return fmt.Errorf("labs.Service.CreateDirectory: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.CreateDirectory: mkdir failed: %s", stderr)
	}
	return nil
}

func (s *Service) RenameFile(ctx context.Context, sessionID, userID, fromPath, toPath string) error {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.RenameFile: %w", err)
	}
	from, err := resolveWorkdirPath(fromPath)
	if err != nil {
		return fmt.Errorf("labs.RenameFile: %w", err)
	}
	to, err := resolveWorkdirPath(toPath)
	if err != nil {
		return fmt.Errorf("labs.RenameFile: %w", err)
	}

	fullFrom, fullTo := containerPath(from), containerPath(to)
	script := fmt.Sprintf("mkdir -p %s && mv %s %s", shellQuote(path.Dir(fullTo)), shellQuote(fullFrom), shellQuote(fullTo))
	_, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return fmt.Errorf("labs.Service.RenameFile: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.RenameFile: %w: %s", ErrNotFound, stderr)
	}
	return nil
}

func (s *Service) DeleteFile(ctx context.Context, sessionID, userID, relPath string) error {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.DeleteFile: %w", err)
	}
	rel, err := resolveWorkdirPath(relPath)
	if err != nil {
		return fmt.Errorf("labs.DeleteFile: %w", err)
	}

	script := fmt.Sprintf("rm -rf %s", shellQuote(containerPath(rel)))
	_, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return fmt.Errorf("labs.Service.DeleteFile: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.DeleteFile: delete failed: %s", stderr)
	}
	return nil
}

func (s *Service) ValidateFile(ctx context.Context, sessionID, userID, relPath string) (*ValidateResult, error) {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.ValidateFile: %w", err)
	}
	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ValidateFile: get lab: %w", err)
	}
	if !hasKubectl(lab.Environment) {
		return nil, ErrLabTypeUnsupported
	}
	rel, err := resolveWorkdirPath(relPath)
	if err != nil {
		return nil, fmt.Errorf("labs.ValidateFile: %w", err)
	}

	script := fmt.Sprintf("kubectl apply --dry-run=server -f %s", shellQuote(containerPath(rel)))
	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, fileExecTimeoutSec)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.ValidateFile: exec: %w", err)
	}
	return &ValidateResult{Valid: exitCode == 0, Stdout: stdout, Stderr: stderr}, nil
}

func (s *Service) GetResources(ctx context.Context, sessionID, userID string) (json.RawMessage, error) {
	session, err := s.loadRunnableSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.GetResources: %w", err)
	}
	lab, err := s.repo.GetLabForSession(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.GetResources: get lab: %w", err)
	}
	if !hasKubectl(lab.Environment) {
		return nil, ErrLabTypeUnsupported
	}

	script := "kubectl get all,ns,pv,pvc,cm,secret -A -o json"
	stdout, stderr, exitCode, err := s.container.Exec(ctx, *session.ContainerID, script, resourcesExecTimeoutSec)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.GetResources: exec: %w", err)
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("labs.Service.GetResources: kubectl get failed: %s", stderr)
	}
	if !json.Valid([]byte(stdout)) {
		return nil, fmt.Errorf("labs.Service.GetResources: kubectl returned non-JSON output (%d bytes)", len(stdout))
	}
	return json.RawMessage(stdout), nil
}
