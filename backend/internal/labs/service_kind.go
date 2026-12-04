package labs

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/labkinds"
	"github.com/mindforge/backend/internal/storage"
)

func kindFor(lab *LabDefinition) (labkinds.Kind, bool) {
	return labkinds.Get(lab.LabType)
}

func (s *Service) completionPolicy(lab *LabDefinition) labkinds.CompletionPolicy {
	if kind, ok := kindFor(lab); ok {
		return kind.CompletionPolicy()
	}
	return labkinds.CompleteOnRequiredPass
}

func pickVariantKey(userID, labID string, keys []string) string {
	sum := sha256.Sum256([]byte(userID + "|" + labID))
	return keys[binary.BigEndian.Uint64(sum[:8])%uint64(len(keys))]
}

func (s *Service) choosePinnedVariant(ctx context.Context, lab *LabDefinition, userID string) (string, error) {
	if lab.BuildID == nil {
		return "", ErrKindLabNotBuilt
	}
	keys, err := s.repo.ListVariantKeys(ctx, *lab.BuildID)
	if err != nil {
		return "", fmt.Errorf("labs.Service.choosePinnedVariant: %w", err)
	}
	if len(keys) == 0 {
		return "", ErrKindLabNotBuilt
	}
	if forced, ok := ctx.Value(variantOverrideKey{}).(string); ok && forced != "" {
		if !slices.Contains(keys, forced) {
			return "", ErrKindLabNotBuilt
		}
		return forced, nil
	}
	return pickVariantKey(userID, lab.ID, keys), nil
}

type variantOverrideKey struct{}

func WithVariantOverride(ctx context.Context, variantKey string) context.Context {
	return context.WithValue(ctx, variantOverrideKey{}, variantKey)
}

const BundleKeyPrefix = storage.BundleKeyPrefix

func (s *Service) StoreBundle(ctx context.Context, data []byte) (key, sha string, err error) {
	if s.bundleStore == nil {
		return "", "", ErrBundleStoreUnavailable
	}
	key, sha, err = storage.PutBundle(ctx, s.bundleStore, data)
	if err != nil {
		return "", "", fmt.Errorf("labs.Service.StoreBundle: %w", err)
	}
	return key, sha, nil
}

func (s *Service) downloadBundle(ctx context.Context, key, wantSHA string) ([]byte, error) {
	if s.bundleStore == nil {
		return nil, ErrBundleStoreUnavailable
	}
	data, err := s.bundleStore.Download(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.downloadBundle: %w", err)
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), wantSHA) {
		return nil, fmt.Errorf("labs.Service.downloadBundle: %s: %w", key, ErrBundleCorrupt)
	}
	return data, nil
}

func (s *Service) loadVariant(ctx context.Context, buildID, variantKey string, withWorkspace, withGrader bool) (*labkinds.VariantView, error) {
	rec, err := s.repo.GetVariantRecord(ctx, buildID, variantKey)
	if err != nil {
		return nil, fmt.Errorf("labs.loadVariant: %w", err)
	}
	v := variantViewOf(rec)
	if withWorkspace {
		if v.WorkspaceBundle, err = s.downloadBundle(ctx, rec.WorkspaceKey, rec.WorkspaceSHA); err != nil {
			return nil, fmt.Errorf("labs.loadVariant: %w", err)
		}
	}
	if withGrader {
		if v.GraderBundle, err = s.downloadBundle(ctx, rec.GraderKey, rec.GraderSHA); err != nil {
			return nil, fmt.Errorf("labs.loadVariant: %w", err)
		}
	}
	return v, nil
}

func variantViewOf(rec *VariantRecord) *labkinds.VariantView {
	return &labkinds.VariantView{
		BuildID: rec.BuildID, VariantKey: rec.VariantKey, BriefMD: rec.BriefMD,
		ProtectedManifest: rec.ProtectedManifest, AppPorts: rec.AppPorts, IDEPort: rec.IDEPort, Payload: rec.Payload,
	}
}

func (s *Service) sessionVariant(ctx context.Context, lab *LabDefinition, session *LabSession, withWorkspace, withGrader bool) (*labkinds.VariantView, error) {
	buildID := sessionBuildID(ctx, s.repo, lab, session)
	if buildID == "" || session.VariantKey == nil || *session.VariantKey == "" {
		return nil, ErrKindLabNotBuilt
	}
	return s.loadVariant(ctx, buildID, *session.VariantKey, withWorkspace, withGrader)
}

func sessionBuildID(ctx context.Context, repo *Repo, lab *LabDefinition, session *LabSession) string {
	if id, err := repo.TaskVersionBuildID(ctx, session.TaskVersionID); err == nil && id != nil {
		return *id
	}
	if lab.BuildID != nil {
		return *lab.BuildID
	}
	return ""
}

const extractBundleScript = `mkdir -p ` + labWorkdir + ` && tar -xzf - -C ` + labWorkdir

const WorkDir = labWorkdir

func ExtractWorkspace(ctx context.Context, rt ContainerRuntime, containerID string, tarGz []byte) error {
	_, stderr, exitCode, err := rt.ExecStdin(ctx, containerID, extractBundleScript, tarGz, SetupScriptTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.ExtractWorkspace: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.ExtractWorkspace: exited %d: %s", exitCode, strings.TrimSpace(stderr))
	}
	return nil
}

func ShellQuote(s string) string { return shellQuote(s) }

func (s *Service) seedKindWorkspace(ctx context.Context, containerID string, lab *LabDefinition, session *LabSession) error {
	v, err := s.sessionVariant(ctx, lab, session, true, false)
	if err != nil {
		return fmt.Errorf("labs.Service.seedKindWorkspace: %w", err)
	}
	_, stderr, exitCode, err := s.container.ExecStdin(ctx, containerID, extractBundleScript, v.WorkspaceBundle, SetupScriptTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.Service.seedKindWorkspace: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.seedKindWorkspace: tar exited %d: %s", exitCode, strings.TrimSpace(stderr))
	}
	cfg, err := s.repo.GetOrgConfig(ctx, session.OrgID)
	if err != nil {
		return fmt.Errorf("labs.Service.seedKindWorkspace: %w", err)
	}
	if !missionOn(true, cfg.DebugUI) {
		return nil
	}
	if err := s.applyMissionIDESettings(ctx, containerID); err != nil {
		return fmt.Errorf("labs.Service.seedKindWorkspace: %w", err)
	}
	return nil
}
