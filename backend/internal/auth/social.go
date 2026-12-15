package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/platformsettings"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/linkedin"
)

const (
	googleUserInfoURL   = "https://www.googleapis.com/oauth2/v3/userinfo"
	linkedInUserInfoURL = "https://api.linkedin.com/v2/userinfo"
)

func oauthStateCookie(provider string) string { return "oauth_state_" + provider }

func oauthAgeCookie(provider string) string { return "oauth_age_" + provider }

const oauthNonceCookie = "oauth_nonce"

var errAgeDeclarationRequired = errors.New("age declaration required")

func (h *Handler) setOAuthCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.cfg.IsProd(),
	})
}

type providerUser struct {
	ProviderUID   string
	Email         string
	EmailVerified bool
	Name          string
	AvatarURL     string
}

func (h *Handler) oauthConfig(provider string) (*oauth2.Config, error) {
	switch provider {
	case "google":
		return &oauth2.Config{
			ClientID:     h.cfg.GoogleClientID,
			ClientSecret: h.cfg.GoogleClientSecret,
			RedirectURL:  h.cfg.BackendURL + "/api/auth/google/callback",
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}, nil
	case "github":
		return &oauth2.Config{
			ClientID:     h.cfg.GitHubClientID,
			ClientSecret: h.cfg.GitHubClientSecret,
			RedirectURL:  h.cfg.BackendURL + "/api/auth/github/callback",
			Scopes:       []string{"user:email"},
			Endpoint:     github.Endpoint,
		}, nil
	case "linkedin":
		return &oauth2.Config{
			ClientID:     h.cfg.LinkedInClientID,
			ClientSecret: h.cfg.LinkedInClientSecret,
			RedirectURL:  h.cfg.BackendURL + "/api/auth/linkedin/callback",
			Scopes:       []string{"openid", "profile", "email"},
			Endpoint:     linkedin.Endpoint,
		}, nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}

func (h *Handler) HandleOAuthRedirect(provider string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg, err := h.oauthConfig(provider)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "Unknown provider.")
			return
		}
		if cfg.ClientID == "" {
			httputil.WriteError(w, http.StatusNotFound, "This sign-in method isn't enabled.")
			return
		}

		state := authtoken.RandomHex(16)

		h.setOAuthCookie(w, oauthStateCookie(provider), state, 300)
		nonce := authtoken.RandomHex(16)
		h.setOAuthCookie(w, oauthNonceCookie, nonce, 300)
		if r.URL.Query().Get("age_declared") == "1" {
			h.setOAuthCookie(w, oauthAgeCookie(provider), "1", 300)
		}

		opts := []oauth2.AuthCodeOption{oauth2.AccessTypeOnline}
		if r.URL.Query().Get("add") == "1" {
			opts = append(opts, oauth2.SetAuthURLParam("prompt", "select_account"))
		}
		http.Redirect(w, r, cfg.AuthCodeURL(state, opts...), http.StatusTemporaryRedirect)
	}
}

func (h *Handler) HandleOAuthCallback(provider string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")

		errRedirect := func(code string) {
			http.Redirect(w, r, h.cfg.FrontendURL+"/login?error="+code, http.StatusTemporaryRedirect)
		}

		stateCookie, err := r.Cookie(oauthStateCookie(provider))
		if err != nil || stateCookie.Value == "" ||
			subtle.ConstantTimeCompare([]byte(stateCookie.Value), []byte(r.URL.Query().Get("state"))) != 1 {
			errRedirect("state_mismatch")
			return
		}

		h.setOAuthCookie(w, oauthStateCookie(provider), "", -1)
		nonceCookie, err := r.Cookie(oauthNonceCookie)
		if err != nil || nonceCookie.Value == "" {
			errRedirect("state_mismatch")
			return
		}

		ageCookie, _ := r.Cookie(oauthAgeCookie(provider))
		ageDeclared := ageCookie != nil && ageCookie.Value == "1"
		h.setOAuthCookie(w, oauthAgeCookie(provider), "", -1)

		code := r.URL.Query().Get("code")
		if code == "" {
			errRedirect("missing_code")
			return
		}

		oauthCfg, err := h.oauthConfig(provider)
		if err != nil {
			errRedirect("unknown_provider")
			return
		}

		token, err := oauthCfg.Exchange(r.Context(), code)
		if err != nil {
			slog.Error("auth: oauth callback exchange", "provider", provider, "error", err)
			errRedirect("exchange_failed")
			return
		}

		pUser, err := h.getProviderUser(r.Context(), provider, oauthCfg, token)
		if err != nil {
			slog.Error("auth: oauth callback get user", "provider", provider, "error", err)
			errRedirect("userinfo_failed")
			return
		}

		userID, onboardingCompleted, err := h.findOrCreateSocialUser(r.Context(), provider, pUser, ageDeclared)
		if errors.Is(err, errAgeDeclarationRequired) {
			errRedirect("age_required")
			return
		}
		if errors.Is(err, errSignupClosed) {
			errRedirect("signup_closed")
			return
		}
		if err != nil {
			slog.Error("auth: oauth callback find/create user", "provider", provider, "error", err)
			errRedirect("account_error")
			return
		}

		exchangeToken := authtoken.RandomHex(32)

		payload, err := json.Marshal(map[string]any{
			"onboarding_completed": onboardingCompleted,
			"nonce_hash":           authtoken.Hash(nonceCookie.Value),
		})
		if err != nil {
			slog.Error("auth: oauth callback marshal payload", "error", err)
			errRedirect("server_error")
			return
		}
		if _, err := h.pool.Exec(r.Context(),
			`INSERT INTO auth_tokens (purpose, token_hash, user_id, payload, expires_at)
			 VALUES ('oauth_exchange', $1, $2, $3, $4)`,
			authtoken.Hash(exchangeToken), userID, payload,
			time.Now().Add(2*time.Minute),
		); err != nil {
			slog.Error("auth: oauth callback insert exchange", "error", err)
			errRedirect("server_error")
			return
		}

		http.Redirect(w, r,
			h.cfg.FrontendURL+"/auth/callback?token="+exchangeToken,
			http.StatusTemporaryRedirect,
		)
	}
}

func (h *Handler) HandleSocialExchange(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
		Nonce string `json:"nonce"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" || req.Nonce == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Token is required.")
		return
	}

	userID, payload, err := consumeAuthToken(r.Context(), h.pool, "oauth_exchange", authtoken.Hash(req.Token))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired exchange token.")
			return
		}
		slog.Error("auth: social exchange consume token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Exchange failed.")
		return
	}
	var payloadFields struct {
		OnboardingCompleted bool   `json:"onboarding_completed"`
		NonceHash           string `json:"nonce_hash"`
	}
	if err := json.Unmarshal(payload, &payloadFields); err != nil {
		slog.Error("auth: social exchange unmarshal payload", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Exchange failed.")
		return
	}
	if subtle.ConstantTimeCompare([]byte(payloadFields.NonceHash), []byte(authtoken.Hash(req.Nonce))) != 1 {
		httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired exchange token.")
		return
	}
	onboardingCompleted := payloadFields.OnboardingCompleted

	type userRow struct {
		ID             string
		Name           string
		Email          string
		AvatarURL      *string
		SessionVersion int
		Status         string
	}
	var u userRow
	if err := h.pool.QueryRow(r.Context(),
		`SELECT id, name, email, avatar_url, session_version, status FROM users WHERE id = $1`, userID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL, &u.SessionVersion, &u.Status); err != nil {
		slog.Error("auth: social exchange get user", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Exchange failed.")
		return
	}

	if msg := accountLockedMessage(u.Status); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	if !h.mfaGate(w, r, u.ID, "social", &onboardingCompleted) {
		return
	}

	body, ok := h.mintSession(w, r, sessionSubject{
		ID:             u.ID,
		Name:           u.Name,
		Email:          u.Email,
		AvatarURL:      u.AvatarURL,
		SessionVersion: u.SessionVersion,
	}, "social", "social exchange", "Exchange failed.", &onboardingCompleted)
	if !ok {
		return
	}

	httputil.WriteJSON(w, http.StatusOK, body)
}

func (h *Handler) getProviderUser(ctx context.Context, provider string, cfg *oauth2.Config, token *oauth2.Token) (*providerUser, error) {
	client := cfg.Client(ctx, token)
	switch provider {
	case "google":
		return getOIDCUser(ctx, client, "google", googleUserInfoURL)
	case "linkedin":
		return getOIDCUser(ctx, client, "linkedin", linkedInUserInfoURL)
	case "github":
		return getGitHubUser(ctx, client)
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}

func getOIDCUser(ctx context.Context, client *http.Client, provider, userInfoURL string) (*providerUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%s userinfo request: %w", provider, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s userinfo: %w", provider, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s userinfo: status %d", provider, resp.StatusCode)
	}

	var g struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil {
		return nil, fmt.Errorf("%s userinfo decode: %w", provider, err)
	}
	if g.Sub == "" {
		return nil, fmt.Errorf("%s userinfo: empty sub", provider)
	}

	return &providerUser{
		ProviderUID:   g.Sub,
		Email:         g.Email,
		EmailVerified: g.EmailVerified,
		Name:          g.Name,
		AvatarURL:     g.Picture,
	}, nil
}

func getGitHubUser(ctx context.Context, client *http.Client) (*providerUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("github user request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github user: %w", err)
	}
	defer resp.Body.Close()

	var g struct {
		ID        int    `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
		Email     string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil {
		return nil, fmt.Errorf("github user decode: %w", err)
	}
	if g.ID == 0 {
		return nil, fmt.Errorf("github user: empty id")
	}

	name := g.Name
	if name == "" {
		name = g.Login
	}

	email, err := getGitHubPrimaryEmail(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("auth.getGitHubUser: %w", err)
	}

	return &providerUser{
		ProviderUID:   fmt.Sprintf("%d", g.ID),
		Email:         email,
		EmailVerified: email != "",
		Name:          name,
		AvatarURL:     g.AvatarURL,
	}, nil
}

func getGitHubPrimaryEmail(ctx context.Context, client *http.Client) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", fmt.Errorf("github emails request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("github emails: %w", err)
	}
	defer resp.Body.Close()

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", fmt.Errorf("github emails decode: %w", err)
	}

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}
	return "", nil
}

func (h *Handler) findOrCreateSocialUser(ctx context.Context, provider string, p *providerUser, ageDeclared bool) (userID string, onboardingCompleted bool, err error) {
	err = h.pool.QueryRow(ctx,
		`SELECT user_id FROM social_accounts WHERE provider = $1 AND provider_uid = $2`,
		provider, p.ProviderUID,
	).Scan(&userID)
	if err == nil {
		h.backfillAvatarFromProvider(ctx, userID, p.AvatarURL)
		onboardingCompleted, err = h.checkOnboardingCompleted(ctx, userID)
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", false, fmt.Errorf("lookup social account: %w", err)
	}

	if p.Email != "" && p.EmailVerified {
		var localVerified bool
		err = h.pool.QueryRow(ctx,
			`SELECT id, email_verified FROM users WHERE email = $1`, p.Email,
		).Scan(&userID, &localVerified)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return "", false, fmt.Errorf("lookup user by email: %w", err)
		}
		if err == nil {
			tx, txErr := h.pool.Begin(ctx)
			if txErr != nil {
				return "", false, fmt.Errorf("link social account: begin tx: %w", txErr)
			}
			defer tx.Rollback(ctx) //nolint:errcheck

			if !localVerified {
				if _, err = tx.Exec(ctx,
					`UPDATE users
					 SET password_hash = NULL,
					     email_verified = true,
					     session_version = session_version + 1,
					     updated_at = now()
					 WHERE id = $1`,
					userID,
				); err != nil {
					return "", false, fmt.Errorf("reclaim unverified account: %w", err)
				}
				if err = session.RevokeAllTokens(ctx, tx, userID); err != nil {
					return "", false, fmt.Errorf("revoke unverified account sessions: %w", err)
				}
			}

			if _, err = tx.Exec(ctx,
				`INSERT INTO social_accounts (user_id, provider, provider_uid, email)
				 VALUES ($1, $2, $3, $4)
				 ON CONFLICT (provider, provider_uid) DO NOTHING`,
				userID, provider, p.ProviderUID, p.Email,
			); err != nil {
				return "", false, fmt.Errorf("link social account: %w", err)
			}

			if err = tx.Commit(ctx); err != nil {
				return "", false, fmt.Errorf("link social account: commit: %w", err)
			}

			if !localVerified {
				h.cache.InvalidateVersionCache(ctx, userID)
			}

			h.backfillAvatarFromProvider(ctx, userID, p.AvatarURL)
			onboardingCompleted, err = h.checkOnboardingCompleted(ctx, userID)
			return
		}
	}

	closed, err := platformsettings.SignupClosed(ctx, h.pool, h.cfg.SignupMode)
	if err != nil {
		return "", false, fmt.Errorf("signup mode: %w", err)
	}
	allowed := !closed
	if !allowed && p.EmailVerified {
		if allowed, err = CanCreateAccount(ctx, h.pool, h.cfg, p.Email); err != nil {
			return "", false, err
		}
	}
	if !allowed {
		return "", false, errSignupClosed
	}
	if !ageDeclared {
		return "", false, errAgeDeclarationRequired
	}
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return "", false, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	email := p.Email
	if email == "" {
		email = fmt.Sprintf("%s+%s@noreply.invalid", provider, p.ProviderUID)
	}

	avatarURL := &p.AvatarURL
	if p.AvatarURL == "" {
		avatarURL = nil
	}

	if err = tx.QueryRow(ctx,
		`INSERT INTO users (email, name, avatar_url, email_verified, age_declared_at)
		 VALUES ($1, $2, $3, $4, now())
		 RETURNING id`,
		email, p.Name, avatarURL, p.EmailVerified,
	).Scan(&userID); err != nil {
		return "", false, fmt.Errorf("insert user: %w", err)
	}

	if _, err = tx.Exec(ctx,
		`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner')`,
		h.cfg.DefaultOrgID, userID,
	); err != nil {
		return "", false, fmt.Errorf("insert org_member: %w", err)
	}

	if err = sysrole.Sync(ctx, tx, h.cfg.DefaultOrgID, userID, "learner", ""); err != nil {
		return "", false, fmt.Errorf("social user: %w", err)
	}

	if _, err = tx.Exec(ctx,
		`INSERT INTO social_accounts (user_id, provider, provider_uid, email)
		 VALUES ($1, $2, $3, $4)`,
		userID, provider, p.ProviderUID, p.Email,
	); err != nil {
		return "", false, fmt.Errorf("insert social_account: %w", err)
	}

	if _, err = tx.Exec(ctx,
		`INSERT INTO legal_acceptances (user_id, doc_type, version)
		 VALUES ($1, 'terms', $2), ($1, 'privacy', $2)`,
		userID, registrationLegalVersion,
	); err != nil {
		return "", false, fmt.Errorf("insert legal_acceptances: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return "", false, fmt.Errorf("commit tx: %w", err)
	}

	return userID, false, nil
}

func (h *Handler) backfillAvatarFromProvider(ctx context.Context, userID, providerAvatarURL string) {
	if providerAvatarURL == "" {
		return
	}
	if _, err := h.pool.Exec(ctx,
		`UPDATE users SET avatar_url = $1, updated_at = now()
		 WHERE id = $2 AND (avatar_url IS NULL OR avatar_url = '')`,
		providerAvatarURL, userID,
	); err != nil {
		slog.Error("backfill avatar from provider", "error", err, "user_id", userID)
	}
}
