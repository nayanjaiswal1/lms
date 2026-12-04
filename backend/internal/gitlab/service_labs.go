package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
)

const labWorkdir = "/home/labuser/work"

func (s *Service) PrepareLabRepo(ctx context.Context, sessionID, userID, _ string) (string, error) {
	teamID, err := s.sessionProjectTeamID(ctx, sessionID)
	if err != nil {
		return "", fmt.Errorf("gitlab: prepare lab repo: resolve session team: %w", err)
	}
	if teamID == "" {
		return "", nil
	}

	team, err := s.repo.GetTeamByID(ctx, teamID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("gitlab: prepare lab repo: get team: %w", err)
	}
	if team.GitlabProjectID == nil || team.GitlabWebURL == nil || *team.GitlabWebURL == "" {
		return "", nil
	}

	conn, err := s.repo.GetConnection(ctx, team.OrgID, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("gitlab: prepare lab repo: get connection: %w", err)
	}

	token, err := s.vault.Decrypt(conn.AccessTokenEnc)
	if err != nil {
		return "", fmt.Errorf("gitlab: prepare lab repo: decrypt connection token: %w", err)
	}

	cloneURL, err := credentialedCloneURL(*team.GitlabWebURL, string(token))
	if err != nil {
		return "", fmt.Errorf("gitlab: prepare lab repo: build clone url: %w", err)
	}

	email := conn.GitlabUsername + "@users.noreply.gitlab"
	if conn.GitlabEmail != nil && *conn.GitlabEmail != "" {
		email = *conn.GitlabEmail
	}

	dir := labWorkdir + "/" + labRepoDirName(*team.GitlabWebURL)

	script := fmt.Sprintf(
		"git config --global user.name %s && git config --global user.email %s && rm -rf %s && git clone %s %s",
		shellQuote(conn.GitlabUsername), shellQuote(email), shellQuote(dir), shellQuote(cloneURL), shellQuote(dir),
	)
	return script, nil
}

func (s *Service) sessionProjectTeamID(ctx context.Context, sessionID string) (string, error) {
	var teamID *string
	if err := s.pool.QueryRow(ctx, `SELECT project_team_id FROM lab_sessions WHERE id = $1`, sessionID).Scan(&teamID); err != nil {
		return "", fmt.Errorf("query lab_sessions.project_team_id: %w", err)
	}
	if teamID == nil {
		return "", nil
	}
	return *teamID, nil
}

func credentialedCloneURL(webURL, token string) (string, error) {
	u, err := url.Parse(webURL)
	if err != nil {
		return "", fmt.Errorf("parse web url: %w", err)
	}
	u.User = url.UserPassword("oauth2", token)
	if !strings.HasSuffix(u.Path, ".git") {
		u.Path += ".git"
	}
	return u.String(), nil
}

func labRepoDirName(webURL string) string {
	u, err := url.Parse(webURL)
	if err != nil || u.Path == "" {
		return "repo"
	}
	name := path.Base(u.Path)
	if name == "" || name == "." || name == "/" {
		return "repo"
	}
	return name
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
