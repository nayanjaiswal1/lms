package meetings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/secrets"
	"golang.org/x/oauth2"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/tenant"
)

const (
	CallbackPath = "/api/meetings/callback"

	statusActive  = "active"
	statusExpired = "expired"

	stateTTL      = 10 * time.Minute
	refreshMargin = 2 * time.Minute
)

var (
	ErrNotConfigured = errors.New("meetings: provider is not configured")
	ErrNotConnected  = errors.New("meetings: provider is not connected")
	ErrStateInvalid  = errors.New("meetings: connect request expired or invalid")
	ErrNoConsent     = errors.New("meetings: calendar access was not granted")
	errReconnect     = errors.New("meetings: connection expired")
)

type provider struct {
	name, label string
	oauth       oauth2.Config
	authParams  []oauth2.AuthCodeOption
	scope       string
	api         Provider
}

type Service struct {
	pool      *pgxpool.Pool
	vault     *secrets.Vault
	client    *http.Client
	providers []provider
	appURL    string
}

type Connection struct {
	Provider    string     `json:"provider"`
	Label       string     `json:"label"`
	Connected   bool       `json:"connected"`
	Expired     bool       `json:"expired"`
	IsDefault   bool       `json:"is_default"`
	ConnectedBy *string    `json:"connected_by"`
	ConnectedAt *time.Time `json:"connected_at"`
}

func NewService(pool *pgxpool.Pool, vault *secrets.Vault, cfg *config.Config) *Service {
	s := &Service{pool: pool, vault: vault, client: &http.Client{Timeout: apiTimeout}, appURL: strings.TrimRight(cfg.FrontendURL, "/")}
	redirect := s.appURL + CallbackPath
	if cfg.GoogleMeetClientID != "" && cfg.GoogleMeetClientSecret != "" {
		s.providers = append(s.providers, provider{
			name: ProviderGoogle, label: "Google Meet", scope: googleScope, api: googleMeet{base: googleAPIBase},
			authParams: []oauth2.AuthCodeOption{oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent")},
			oauth: oauth2.Config{
				ClientID: cfg.GoogleMeetClientID, ClientSecret: cfg.GoogleMeetClientSecret, RedirectURL: redirect, Scopes: []string{googleScope},
				Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token"},
			},
		})
	}
	if cfg.ZoomClientID != "" && cfg.ZoomClientSecret != "" {
		s.providers = append(s.providers, provider{
			name: ProviderZoom, label: "Zoom", api: zoom{base: zoomAPIBase},
			oauth: oauth2.Config{
				ClientID: cfg.ZoomClientID, ClientSecret: cfg.ZoomClientSecret, RedirectURL: redirect,
				Endpoint: oauth2.Endpoint{AuthURL: "https://zoom.us/oauth/authorize", TokenURL: "https://zoom.us/oauth/token", AuthStyle: oauth2.AuthStyleInHeader},
			},
		})
	}
	return s
}

func (s *Service) find(name string) (provider, error) {
	for _, p := range s.providers {
		if p.name == name {
			return p, nil
		}
	}
	return provider{}, ErrNotConfigured
}

func (s *Service) configured() []string {
	names := make([]string, 0, len(s.providers))
	for _, p := range s.providers {
		names = append(names, p.name)
	}
	return names
}

func (s *Service) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	if err := pgx.BeginFunc(ctx, s.pool, fn); err != nil {
		return fmt.Errorf("meetings: %w", err)
	}
	return nil
}

func audit(ctx context.Context, tx pgx.Tx, orgID, actor, action, name string) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state)
		 VALUES ($1, $2, $3, 'meeting_provider', $1, jsonb_build_object('provider', $4::text))`, orgID, actor, action, name); err != nil {
		return fmt.Errorf("write audit: %w", err)
	}
	return nil
}

func (s *Service) Connections(ctx context.Context, orgID string) ([]Connection, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT c.provider, c.status, c.is_default, u.name, c.connected_at
		 FROM org_meeting_connections c LEFT JOIN users u ON u.id = c.connected_by WHERE c.org_id = $1`, orgID)
	if err != nil {
		return nil, fmt.Errorf("meetings: list connections: %w", err)
	}
	saved, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Connection, error) {
		c := Connection{Connected: true}
		var status string
		err := row.Scan(&c.Provider, &status, &c.IsDefault, &c.ConnectedBy, &c.ConnectedAt)
		c.Expired = status == statusExpired
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("meetings: list connections: %w", err)
	}
	out := make([]Connection, 0, len(s.providers))
	for _, p := range s.providers {
		item := Connection{Provider: p.name}
		for _, c := range saved {
			if c.Provider == p.name {
				item = c
			}
		}
		item.Label = p.label
		out = append(out, item)
	}
	return out, nil
}

type statePayload struct {
	Provider string `json:"provider"`
	Verifier string `json:"code_verifier"`
}

func (s *Service) StartConnect(ctx context.Context, orgID, userID, name string) (string, error) {
	p, err := s.find(name)
	if err != nil {
		return "", err
	}
	state, verifier := authtoken.RandomHex(24), oauth2.GenerateVerifier()
	payload, err := json.Marshal(statePayload{Provider: name, Verifier: verifier})
	if err != nil {
		return "", fmt.Errorf("meetings: encode state: %w", err)
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO auth_tokens (purpose, token_hash, org_id, user_id, payload, expires_at)
		 VALUES ('meeting_oauth_state', $1, $2, $3, $4::jsonb, now() + make_interval(secs => $5))`,
		authtoken.Hash(state), orgID, userID, string(payload), stateTTL.Seconds()); err != nil {
		return "", fmt.Errorf("meetings: save state: %w", err)
	}
	return p.oauth.AuthCodeURL(state, append([]oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}, p.authParams...)...), nil
}

func (s *Service) CompleteConnect(ctx context.Context, sessionUserID, state, code string) error {
	var orgID string
	var raw []byte
	err := s.pool.QueryRow(ctx,
		`DELETE FROM auth_tokens WHERE purpose = 'meeting_oauth_state' AND token_hash = $1 AND user_id = $2 AND expires_at > now()
		 RETURNING org_id, payload`, authtoken.Hash(state), sessionUserID).Scan(&orgID, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStateInvalid
	}
	if err != nil {
		return fmt.Errorf("meetings: read state: %w", err)
	}
	ctx = tenant.WithOrg(ctx, orgID)
	var payload statePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return fmt.Errorf("meetings: decode state: %w", err)
	}
	p, err := s.find(payload.Provider)
	if err != nil {
		return err
	}
	token, err := p.oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, s.client), code, oauth2.VerifierOption(payload.Verifier))
	if err != nil {
		return fmt.Errorf("meetings: exchange code: %w", err)
	}
	granted, _ := token.Extra("scope").(string)
	if token.RefreshToken == "" || (p.scope != "" && !strings.Contains(" "+granted+" ", " "+p.scope+" ")) {
		return ErrNoConsent
	}
	access, refresh, err := s.seal(token)
	if err != nil {
		return err
	}
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO org_meeting_connections (org_id, provider, access_token_enc, refresh_token_enc, expires_at, connected_by, is_default)
			 VALUES ($1, $2, $3, $4, $5, $6, NOT EXISTS (SELECT 1 FROM org_meeting_connections WHERE org_id = $1))
			 ON CONFLICT (org_id, provider) DO UPDATE SET access_token_enc = EXCLUDED.access_token_enc,
			   refresh_token_enc = EXCLUDED.refresh_token_enc, expires_at = EXCLUDED.expires_at, status = 'active',
			   connected_by = EXCLUDED.connected_by, connected_at = now(), updated_at = now()`,
			orgID, p.name, access, refresh, token.Expiry, sessionUserID); err != nil {
			return fmt.Errorf("save connection: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE mentor_sessions SET link_status = 'pending', link_error = '', link_attempts = 0, link_next_at = now()
			 WHERE org_id = $1 AND meeting_provider = $2 AND link_status = 'failed'
			   AND (status = 'cancelled' OR status = 'scheduled') AND starts_at > now()`, orgID, p.name); err != nil {
			return fmt.Errorf("requeue links: %w", err)
		}
		return audit(ctx, tx, orgID, sessionUserID, "meeting_provider.connected", p.name)
	})
}

func (s *Service) Disconnect(ctx context.Context, orgID, userID, name string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM org_meeting_connections WHERE org_id = $1 AND provider = $2`, orgID, name)
		if err != nil {
			return fmt.Errorf("delete connection: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotConnected
		}
		return audit(ctx, tx, orgID, userID, "meeting_provider.disconnected", name)
	})
}

func (s *Service) SetDefault(ctx context.Context, orgID, userID, name string) error {
	return s.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE org_meeting_connections SET is_default = false, updated_at = now() WHERE org_id = $1 AND is_default`, orgID); err != nil {
			return fmt.Errorf("clear default: %w", err)
		}
		if name == "" {
			return audit(ctx, tx, orgID, userID, "meeting_provider.default_changed", "manual")
		}
		tag, err := tx.Exec(ctx, `UPDATE org_meeting_connections SET is_default = true, updated_at = now() WHERE org_id = $1 AND provider = $2`, orgID, name)
		if err != nil {
			return fmt.Errorf("set default: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotConnected
		}
		return audit(ctx, tx, orgID, userID, "meeting_provider.default_changed", name)
	})
}

func (s *Service) RequestLinkTx(ctx context.Context, tx pgx.Tx, orgID, sessionID string) (string, error) {
	if s == nil || len(s.providers) == 0 {
		return "", nil
	}
	var name string
	err := tx.QueryRow(ctx,
		`UPDATE mentor_sessions ms SET meeting_provider = c.provider, link_status = 'pending', link_next_at = now()
		 FROM org_meeting_connections c
		 WHERE ms.id = $2 AND ms.org_id = $1 AND c.org_id = $1 AND c.is_default AND c.provider = ANY($3)
		 RETURNING c.provider`, orgID, sessionID, s.configured()).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("meetings: request link: %w", err)
	}
	return name, nil
}

func (s *Service) seal(token *oauth2.Token) (access, refresh []byte, err error) {
	if access, err = s.vault.Encrypt([]byte(token.AccessToken)); err != nil {
		return nil, nil, fmt.Errorf("meetings: encrypt access token: %w", err)
	}
	if refresh, err = s.vault.Encrypt([]byte(token.RefreshToken)); err != nil {
		return nil, nil, fmt.Errorf("meetings: encrypt refresh token: %w", err)
	}
	return access, refresh, nil
}

func (s *Service) accessToken(ctx context.Context, orgID string, p provider) (string, error) {
	token, expired := "", false
	err := s.tx(ctx, func(tx pgx.Tx) error {
		var accessEnc, refreshEnc []byte
		var expiresAt time.Time
		var status string
		err := tx.QueryRow(ctx,
			`SELECT access_token_enc, refresh_token_enc, expires_at, status FROM org_meeting_connections
			 WHERE org_id = $1 AND provider = $2 FOR UPDATE`, orgID, p.name).Scan(&accessEnc, &refreshEnc, &expiresAt, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotConnected
		}
		if err != nil {
			return fmt.Errorf("read connection: %w", err)
		}
		if status != statusActive {
			return errReconnect
		}
		if time.Until(expiresAt) > refreshMargin {
			plain, err := s.vault.Decrypt(accessEnc)
			if err != nil {
				return fmt.Errorf("decrypt access token: %w", err)
			}
			token = string(plain)
			return nil
		}
		plain, err := s.vault.Decrypt(refreshEnc)
		if err != nil {
			return fmt.Errorf("decrypt refresh token: %w", err)
		}
		fresh, err := p.oauth.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, s.client), &oauth2.Token{RefreshToken: string(plain)}).Token()
		var refused *oauth2.RetrieveError
		if errors.As(err, &refused) && (refused.ErrorCode == "invalid_grant" || refused.ErrorCode == "invalid_token") {
			expired = true
			if _, err := tx.Exec(ctx, `UPDATE org_meeting_connections SET status = 'expired', updated_at = now() WHERE org_id = $1 AND provider = $2`, orgID, p.name); err != nil {
				return fmt.Errorf("mark connection expired: %w", err)
			}
			return nil
		}
		if err != nil {
			return errors.New("refresh token: the provider did not answer")
		}
		access, refresh, err := s.seal(fresh)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE org_meeting_connections SET access_token_enc = $3, refresh_token_enc = $4, expires_at = $5, updated_at = now()
			 WHERE org_id = $1 AND provider = $2`, orgID, p.name, access, refresh, fresh.Expiry); err != nil {
			return fmt.Errorf("save refreshed token: %w", err)
		}
		token = fresh.AccessToken
		return nil
	})
	if err != nil {
		return "", err
	}
	if expired {
		slog.WarnContext(ctx, "meetings: connection expired, the organization must reconnect", "org", orgID, "provider", p.name)
		return "", errReconnect
	}
	return token, nil
}

func (s *Service) dropAccessToken(ctx context.Context, orgID, name string) {
	if _, err := s.pool.Exec(ctx, `UPDATE org_meeting_connections SET expires_at = now() WHERE org_id = $1 AND provider = $2`, orgID, name); err != nil {
		slog.ErrorContext(ctx, "meetings: drop refused token", "org", orgID, "provider", name, "error", err)
	}
}
