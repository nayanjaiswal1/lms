package gitlab

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/netguard"
	"github.com/nayanjaiswal1/kit/secrets"
)

type Service struct {
	repo          *Repo
	cfg           *config.Config
	vault         *secrets.Vault
	pool          *pgxpool.Pool
	jobsRegistry  *jobs.Registry
	notifications *notifications.Service

	aiProvider ai.LLMProvider

	workItemLinker WorkItemLinker

	groups *groups.Service
}

const (
	GitlabRefKindBranch = "branch"
	GitlabRefKindMR     = "mr"
	GitlabRefKindCommit = "commit"
)

type GitlabRefInfo struct {
	Kind           string
	Ref            string
	MergeRequestID *string
	MRState        string
	AuthorUserID   *string
	SourceBranch   string
}

type WorkItemLinker interface {
	LinkGitlabRef(ctx context.Context, orgID, teamID, ticketKey string, info GitlabRefInfo) error
}

func (s *Service) SetWorkItemLinker(l WorkItemLinker) {
	s.workItemLinker = l
}

func (s *Service) ClientForOrg(ctx context.Context, orgID string) (*Client, error) {
	return s.clientFor(ctx, orgID, nil)
}

func NewService(pool *pgxpool.Pool, cfg *config.Config, vault *secrets.Vault, jobsRegistry *jobs.Registry, notifSvc *notifications.Service, aiProvider ai.LLMProvider) *Service {
	return &Service{repo: NewRepo(pool), cfg: cfg, vault: vault, pool: pool, jobsRegistry: jobsRegistry, notifications: notifSvc, aiProvider: aiProvider}
}

func (s *Service) resolveInstallation(ctx context.Context, orgID string, installationID *string) (*GitlabInstallation, error) {
	if installationID != nil {
		return s.repo.GetInstallationByID(ctx, orgID, *installationID)
	}
	return s.repo.GetDefaultInstallation(ctx, orgID)
}

func (s *Service) clientFor(ctx context.Context, orgID string, installationID *string) (*Client, error) {
	inst, err := s.resolveInstallation(ctx, orgID, installationID)
	if err != nil {
		return nil, fmt.Errorf("gitlab.clientFor: %w", err)
	}
	token, err := s.vault.Decrypt(inst.AccessTokenEnc)
	if err != nil {
		return nil, fmt.Errorf("gitlab: decrypt installation token: %w", err)
	}
	return NewClient(inst.BaseURL, string(token)), nil
}

func (s *Service) clientForTeam(ctx context.Context, orgID, assignmentID string) (*Client, error) {
	assignment, err := s.repo.GetAssignmentByID(ctx, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: resolve team's assignment: %w", err)
	}
	return s.clientFor(ctx, orgID, assignment.InstallationID)
}

func (s *Service) GetStatus(ctx context.Context, orgID, userID string) (*StatusView, error) {
	view := StatusView{Installations: []InstallationStatusView{}}

	installations, err := s.repo.ListInstallations(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get status: list installations: %w", err)
	}
	for _, inst := range installations {
		view.Installations = append(view.Installations, toInstallationView(&inst))
	}

	conn, err := s.repo.GetConnection(ctx, orgID, userID)
	switch {
	case err == nil:
		view.Connection = ConnectionStatusView{
			Connected:      true,
			GitlabUsername: conn.GitlabUsername,
			Status:         conn.Status,
			Scopes:         conn.Scopes,
			LastUsedAt:     conn.LastUsedAt,
			CreatedAt:      &conn.CreatedAt,
		}
	case errors.Is(err, ErrNotFound):

	default:
		return nil, fmt.Errorf("gitlab: get status: get connection: %w", err)
	}

	return &view, nil
}

func (s *Service) InstallationExists(ctx context.Context, orgID, id string) error {
	_, err := s.repo.GetInstallationByID(ctx, orgID, id)
	return err
}

func (s *Service) ListInstallations(ctx context.Context, orgID string) ([]GitlabInstallation, error) {
	return s.repo.ListInstallations(ctx, orgID)
}

func (s *Service) SetDefaultInstallation(ctx context.Context, orgID, id string) (*GitlabInstallation, error) {
	if err := s.repo.SetDefaultInstallation(ctx, orgID, id); err != nil {
		return nil, fmt.Errorf("gitlab.SetDefaultInstallation: %w", err)
	}
	return s.repo.GetInstallationByID(ctx, orgID, id)
}

func (s *Service) GetOrgConfig(ctx context.Context, orgID string) (*GitlabOrgConfig, error) {
	cfg, err := s.repo.GetOrgConfig(ctx, orgID)
	if errors.Is(err, ErrNotFound) {
		return &GitlabOrgConfig{OrgID: orgID, AllowProjectOverride: true}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("gitlab.GetOrgConfig: %w", err)
	}
	return cfg, nil
}

func (s *Service) SetOrgConfig(ctx context.Context, orgID string, allowOverride bool) (*GitlabOrgConfig, error) {
	return s.repo.UpsertOrgConfig(ctx, orgID, allowOverride)
}

func (s *Service) VerifyInstallation(ctx context.Context, orgID, id string) (*GitlabInstallation, error) {
	inst, err := s.repo.GetInstallationByID(ctx, orgID, id)
	if err != nil {
		return nil, fmt.Errorf("gitlab.VerifyInstallation: %w", err)
	}
	token, err := s.vault.Decrypt(inst.AccessTokenEnc)
	if err != nil {
		return nil, fmt.Errorf("gitlab: decrypt installation token: %w", err)
	}
	client := NewClient(inst.BaseURL, string(token))
	_, verifyErr := client.VerifyUser(ctx)
	var lastError *string
	if verifyErr != nil {
		msg := verifyErr.Error()
		lastError = &msg
	}
	if err := s.repo.UpdateInstallationVerification(ctx, id, verifyErr == nil, lastError); err != nil {
		return nil, fmt.Errorf("gitlab.VerifyInstallation: %w", err)
	}
	return s.repo.GetInstallationByID(ctx, orgID, id)
}

func (s *Service) DeleteInstallation(ctx context.Context, orgID, id string) error {
	return s.repo.DeleteInstallationByID(ctx, orgID, id)
}

func (s *Service) Disconnect(ctx context.Context, orgID, userID string) error {
	conn, err := s.repo.GetConnection(ctx, orgID, userID)
	if err != nil {
		return fmt.Errorf("gitlab.Disconnect: %w", err)
	}
	if inst, instErr := s.repo.GetDefaultInstallation(ctx, orgID); instErr == nil && inst.OAuthClientID != nil {
		if token, decErr := s.vault.Decrypt(conn.AccessTokenEnc); decErr == nil {
			var secret string
			if inst.OAuthClientSecretEnc != nil {
				if dec, derr := s.vault.Decrypt(inst.OAuthClientSecretEnc); derr == nil {
					secret = string(dec)
				}
			}
			httpClient := netguard.NewHTTPClient(10 * time.Second)
			if revokeErr := RevokeToken(ctx, httpClient, inst.BaseURL, *inst.OAuthClientID, secret, string(token)); revokeErr != nil {
				slog.WarnContext(ctx, "gitlab: revoke token on disconnect failed (continuing with local disconnect)",
					"org_id", orgID, "user_id", userID, "error", revokeErr)
			}
		}
	}
	return s.repo.DeleteConnection(ctx, orgID, userID)
}
