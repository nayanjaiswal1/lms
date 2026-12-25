package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/pwpolicy"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
	"github.com/nayanjaiswal1/kit/secrets"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const (
	emailSendHandler  = "email.send"
	emailPriorityHigh = 2

	emailTypeDuplicateRegistration = "duplicate_registration"
	emailTypePasskeyCloneAlert     = "passkey_clone_alert"
	emailTypeSessionEvicted        = "session_evicted"
)

var emailRE = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

const (
	MaxEmailLen    = 254
	minPasswordLen = 8
	MaxPasswordLen = 72

	passwordLenMsg = "Password must be between 8 and 72 characters."
	invalidLogin   = "Invalid email or password."
)

func IsValidEmail(email string) bool {
	return len(email) <= MaxEmailLen && emailRE.MatchString(email)
}

func validPasswordLen(p string) bool {
	return len(p) >= minPasswordLen && len(p) <= MaxPasswordLen
}

const dummyBcryptHash = "$2a$12$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

type Handler struct {
	cfg     *config.Config
	pool    *pgxpool.Pool
	cache   *session.Cache
	rdb     *redis.Client
	wa      *webauthn.WebAuthn
	limiter *ratelimit.Limiter
	vault   *secrets.Vault
	ssoHTTP *http.Client
}

func NewHandler(cfg *config.Config, pool *pgxpool.Pool, cache *session.Cache, rdb *redis.Client, vault *secrets.Vault) *Handler {
	wa, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.WebAuthnRPID,
		RPDisplayName: cfg.WebAuthnRPDisplayName,
		RPOrigins:     []string{cfg.WebAuthnRPOrigin},
	})
	if err != nil {
		slog.Error("auth: webauthn config invalid — passkey endpoints will 503", "error", err)
	}
	return &Handler{cfg: cfg, pool: pool, cache: cache, rdb: rdb, wa: wa, limiter: ratelimit.New(rdb), vault: vault}
}

func (h *Handler) enqueueAuthEmail(ctx context.Context, emailType, to, token, idempKey string) error {
	return enqueueEmailJob(ctx, h.pool, emailType, to, map[string]any{"token": token}, idempKey)
}

func enqueueEmailJob(ctx context.Context, q Execer, emailType, to string, templateData map[string]any, idempKey string) error {
	payload, err := json.Marshal(map[string]any{
		"type":          emailType,
		"to":            to,
		"template_data": templateData,
	})
	if err != nil {
		return fmt.Errorf("auth: marshal %s email payload: %w", emailType, err)
	}
	if _, err := q.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 VALUES ($1, 'queued', $2, $3, $4)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		emailSendHandler, emailPriorityHigh, payload, idempKey,
	); err != nil {
		return fmt.Errorf("auth: enqueue %s email (to=%s): %w", emailType, to, err)
	}
	return nil
}

func (h *Handler) limitByAccount(w http.ResponseWriter, r *http.Request, action, account string) bool {
	if account == "" {
		return false
	}

	key := "rl:acct:" + action + ":" + authtoken.Hash(account)
	allowed, retryAfter := h.limiter.Allow(r.Context(), key, h.cfg.AuthRateLimitMax, h.cfg.AuthRateLimitWindow)
	if allowed {
		return false
	}
	w.Header().Set("Retry-After", fmt.Sprintf("%d", ratelimit.RetryAfterSeconds(retryAfter)))
	httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
	return true
}

const (
	maxLoginBackoff = 24 * time.Hour

	emailFailWindow = 15 * time.Minute

	emailDelayFactor = 5
	emailDelayStep   = 500 * time.Millisecond
	emailDelayMax    = 3 * time.Second
)

func remoteHost(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func loginFailKey(email, ip string) string {
	return "rl:loginfail:" + authtoken.Hash(email+"|"+ip)
}

func loginEmailFailKey(email string) string {
	return "rl:loginfail:email:" + authtoken.Hash(email)
}

func (h *Handler) loginBackoff(ctx context.Context, email, ip string) time.Duration {
	key := loginFailKey(email, ip)
	n, err := h.rdb.Get(ctx, key).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		_, wait := h.limiter.Allow(ctx, "rl:loginfallback:"+authtoken.Hash(email+"|"+ip), h.cfg.AuthRateLimitMax, h.cfg.AuthRateLimitWindow)
		return wait
	}
	if err != nil || n < h.cfg.AuthRateLimitMax {
		return 0
	}
	ttl, err := h.rdb.TTL(ctx, key).Result()
	if err != nil || ttl <= 0 {
		return 0
	}
	return ttl
}

func (h *Handler) recordLoginFailure(ctx context.Context, email, ip string) {
	key := loginFailKey(email, ip)
	n, err := h.rdb.Incr(ctx, key).Result()
	if err != nil {
		slog.WarnContext(ctx, "auth: record login failure", "err", err)
		return
	}
	h.rdb.Expire(ctx, key, loginLockWindow(h.cfg.AuthRateLimitWindow, int(n), h.cfg.AuthRateLimitMax))
	ekey := loginEmailFailKey(email)
	if h.rdb.Incr(ctx, ekey).Err() == nil {
		h.rdb.Expire(ctx, ekey, emailFailWindow)
	}
}

func loginDelayFor(failures, max int) time.Duration {
	over := failures - max*emailDelayFactor
	if over <= 0 {
		return 0
	}
	return min(time.Duration(over)*emailDelayStep, emailDelayMax)
}

func (h *Handler) delayForEmail(ctx context.Context, email string) {
	n, err := h.rdb.Get(ctx, loginEmailFailKey(email)).Int()
	if err != nil {
		return
	}
	if d := loginDelayFor(n, h.cfg.AuthRateLimitMax); d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
		}
	}
}

func loginLockWindow(base time.Duration, failures, max int) time.Duration {
	over := failures - max
	if over <= 0 {
		return base
	}
	return min(base<<min(over, 16), maxLoginBackoff)
}

func (h *Handler) clearLoginFailures(ctx context.Context, email, ip string) {
	h.rdb.Del(ctx, loginFailKey(email, ip))
}

const (
	StatusActive      = "active"
	StatusSuspended   = "suspended"
	StatusDeactivated = "deactivated"
)

const registrationLegalVersion = "2026-10-28"

func accountLockedMessage(status string) string {
	if status == StatusActive {
		return ""
	}
	return "This account is not available. Contact support if you think this is a mistake."
}

type registerRequest struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	AcceptTerms bool   `json:"accept_terms"`
	AgeDeclared bool   `json:"age_declared"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type verifyEmailRequest struct {
	Token string `json:"token"`
	Email string `json:"email"`
	Code  string `json:"code"`
}

type resendVerificationRequest struct {
	Email string `json:"email"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type userResponse struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	AvatarURL          *string `json:"avatar_url"`
	PlatformRole       string  `json:"platform_role"`
	DefaultLandingPage *string `json:"default_landing_page"`
	LastPage           *string `json:"last_page"`

	Timezone *string `json:"timezone"`
}

type orgResponse struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Role string `json:"role"`

	Status string `json:"status"`
}

func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	fields := make(map[string]string)
	if len(req.Name) < 2 || len(req.Name) > 80 {
		fields["name"] = "Name must be between 2 and 80 characters."
	}
	if !IsValidEmail(req.Email) {
		fields["email"] = "Invalid email address."
	}
	if !validPasswordLen(req.Password) {
		fields["password"] = passwordLenMsg
	}
	if !req.AcceptTerms {
		fields["accept_terms"] = "You must agree to the Terms of Service and Privacy Policy."
	}
	if !req.AgeDeclared {
		fields["age_declared"] = "You must confirm that you are 18 years of age or older."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	if h.limitByAccount(w, r, "register", req.Email) {
		return
	}

	allowed, err := CanCreateAccount(r.Context(), h.pool, h.cfg, req.Email)
	if err != nil {
		slog.Error("auth: register signup gate", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, SignupClosedMessage)
		return
	}

	if rej := pwpolicy.Validate(r.Context(), h.cfg.PasswordPolicy(), req.Password, req.Email, req.Name); rej != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"password": rej.Reason,
		})
		return
	}

	var exists bool
	if err := h.pool.QueryRow(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, req.Email,
	).Scan(&exists); err != nil {
		slog.Error("auth: register check duplicate", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}
	if exists {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte(req.Password))

		if err := h.enqueueAuthEmail(r.Context(), emailTypeDuplicateRegistration, req.Email, "",
			"dup_reg:"+authtoken.Hash(req.Email)+":"+time.Now().UTC().Format("2006010215")); err != nil {
			slog.Error("auth: register notify existing account", "error", err)
		}
		httputil.WriteJSON(w, http.StatusCreated, map[string]string{
			"message": "Check your email to verify your account.",
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		slog.Error("auth: register bcrypt", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		slog.Error("auth: register begin tx", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	var userID string
	if err := tx.QueryRow(r.Context(),
		`INSERT INTO users (email, name, password_hash, email_verified, age_declared_at)
		 VALUES ($1, $2, $3, false, now())
		 RETURNING id`,
		req.Email, req.Name, string(hash),
	).Scan(&userID); err != nil {
		slog.Error("auth: register insert user", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if _, err := tx.Exec(r.Context(),
		`INSERT INTO org_members (org_id, user_id, role)
		 VALUES ($1, $2, 'learner')`,
		h.cfg.DefaultOrgID, userID,
	); err != nil {
		slog.Error("auth: register insert org_member", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if err := sysrole.Sync(r.Context(), tx, h.cfg.DefaultOrgID, userID, "learner", ""); err != nil {
		slog.Error("auth: register sync member role", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if _, err := tx.Exec(r.Context(),
		`INSERT INTO legal_acceptances (user_id, doc_type, version, ip)
		 VALUES ($1, 'terms', $2, $3), ($1, 'privacy', $2, $3)`,
		userID, registrationLegalVersion, authevents.TruncateIP(r.RemoteAddr),
	); err != nil {
		slog.Error("auth: register insert legal_acceptances", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if err := QueueVerificationEmail(r.Context(), tx, h.cfg.EmailVerificationTTL, userID, req.Email); err != nil {
		slog.Error("auth: register queue verification email", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		slog.Error("auth: register commit tx", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]string{
		"message": "Check your email to verify your account.",
	})
}

func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if len(req.Email) > MaxEmailLen || len(req.Password) > MaxPasswordLen {
		httputil.WriteError(w, http.StatusUnauthorized, invalidLogin)
		return
	}

	ip := remoteHost(r)
	if wait := h.loginBackoff(r.Context(), req.Email, ip); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many failed attempts. Please try again later.")
		return
	}
	h.delayForEmail(r.Context(), req.Email)

	type userRow struct {
		ID             string
		Name           string
		Email          string
		AvatarURL      *string
		PasswordHash   *string
		EmailVerified  bool
		SessionVersion int
		Status         string
	}

	var u userRow
	err := h.pool.QueryRow(r.Context(),
		`SELECT id, name, email, avatar_url, password_hash, email_verified, session_version, status
		 FROM users WHERE email = $1`,
		req.Email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL, &u.PasswordHash, &u.EmailVerified, &u.SessionVersion, &u.Status)

	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Error("auth: login lookup", "error", err)
			httputil.WriteError(w, http.StatusServiceUnavailable, "Sign-in is temporarily unavailable. Please try again.")
			return
		}
		_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte(req.Password))
		h.recordLoginFailure(r.Context(), req.Email, ip)
		authevents.Emit(r.Context(), h.pool, r, "", authevents.LoginFailed)
		httputil.WriteError(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}

	if u.PasswordHash == nil {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte(req.Password))
		h.recordLoginFailure(r.Context(), req.Email, ip)
		authevents.Emit(r.Context(), h.pool, r, u.ID, authevents.LoginFailed)
		httputil.WriteError(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*u.PasswordHash), []byte(req.Password)); err != nil {
		h.recordLoginFailure(r.Context(), req.Email, ip)
		authevents.Emit(r.Context(), h.pool, r, u.ID, authevents.LoginFailed)
		httputil.WriteError(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}

	h.clearLoginFailures(r.Context(), req.Email, ip)

	if msg := accountLockedMessage(u.Status); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	if !u.EmailVerified {
		httputil.WriteError(w, http.StatusForbidden, "Please verify your email before signing in.")
		return
	}

	if !h.ssoGate(w, r, u.Email) {
		return
	}

	if !h.mfaGate(w, r, u.ID, "password", nil) {
		return
	}

	body, ok := h.mintSession(w, r, sessionSubject{
		ID:             u.ID,
		Name:           u.Name,
		Email:          u.Email,
		AvatarURL:      u.AvatarURL,
		SessionVersion: u.SessionVersion,
	}, "password", "login", "Login failed.", nil)
	if !ok {
		return
	}

	httputil.WriteJSON(w, http.StatusOK, body)
}

func withinReuseGrace(rotatedAt *time.Time, now time.Time, grace time.Duration) bool {
	return rotatedAt != nil && now.Sub(*rotatedAt) <= grace
}

const (
	sessionEndedMessage = "Your session has ended. Please sign in again."
	sessionReuseMessage = "Session reuse detected. This session was signed out. Please sign in again."
)

type replayAction int

const (
	replayRevokeFamily replayAction = iota

	replayReissueSuccessor

	replayReject

	replaySessionEnded
)

const refreshReplayChain = 4

func successorChain(secret, raw string, n int) (raws, hashes []string) {
	raws = make([]string, 0, n)
	hashes = make([]string, 0, n)
	for range n {
		next, hash := authtoken.Successor(secret, raw)
		raws = append(raws, next)
		hashes = append(hashes, hash)
		raw = next
	}
	return raws, hashes
}

func classifyReplay(rotatedAt *time.Time, now time.Time, grace time.Duration, successorLive bool) replayAction {
	if rotatedAt == nil {
		return replaySessionEnded
	}
	if !withinReuseGrace(rotatedAt, now, grace) {
		return replayRevokeFamily
	}
	if successorLive {
		return replayReissueSuccessor
	}
	return replayReject
}

type refreshUser struct {
	ID             string
	Name           string
	Email          string
	AvatarURL      *string
	SessionVersion int
	Status         string
	OrgID          string
	OrgRole        string
	FamilyID       string
}

func (h *Handler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		httputil.WriteError(w, http.StatusUnauthorized, "No refresh token.")
		return
	}

	tokenHash := authtoken.Hash(cookie.Value)

	rawRefresh, refreshHash := authtoken.Successor(h.cfg.CookieSecret, cookie.Value)

	var u refreshUser
	err = h.pool.QueryRow(r.Context(),
		`WITH rotated AS (
			UPDATE refresh_tokens
			SET rotated_at = now(), revoked_at = now()
			WHERE token_hash = $1
			  AND rotated_at IS NULL
			  AND revoked_at IS NULL
			  AND expires_at > now()
			RETURNING user_id, family_id, device_hint, ip
		), inserted AS (
			INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, device_hint, ip)
			SELECT user_id, $2, $3, family_id, device_hint, ip FROM rotated
		)
		SELECT u.id, u.name, u.email, u.avatar_url, u.session_version, u.status,
		       COALESCE(a.org_id::text, $4::text), COALESCE(a.role, om.role, 'learner'), r.family_id::text
		FROM rotated r
		JOIN users u ON u.id = r.user_id
		LEFT JOIN org_members om ON om.org_id = $4 AND om.user_id = u.id
		LEFT JOIN org_members a ON a.org_id = u.active_org_id AND a.user_id = u.id AND a.status = 'active'`,
		tokenHash, refreshHash, time.Now().Add(h.cfg.RefreshTokenTTL), h.cfg.DefaultOrgID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL, &u.SessionVersion, &u.Status, &u.OrgID, &u.OrgRole, &u.FamilyID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Error("auth: refresh rotate", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
			return
		}

		var familyID, userID string
		var rotatedAt *time.Time
		var liveHash *string
		chainRaw, chainHash := successorChain(h.cfg.CookieSecret, cookie.Value, refreshReplayChain)
		if lookupErr := h.pool.QueryRow(r.Context(),
			`SELECT p.family_id, p.user_id, p.rotated_at,
			        (SELECT s.token_hash FROM refresh_tokens s
			          WHERE s.token_hash = ANY($2) AND s.family_id = p.family_id
			            AND s.revoked_at IS NULL AND s.expires_at > now()
			          LIMIT 1)
			 FROM refresh_tokens p
			 WHERE p.token_hash = $1 AND (p.rotated_at IS NOT NULL OR p.revoked_at IS NOT NULL)`,
			tokenHash, chainHash,
		).Scan(&familyID, &userID, &rotatedAt, &liveHash); lookupErr != nil {
			if !errors.Is(lookupErr, pgx.ErrNoRows) {
				slog.Error("auth: refresh replay lookup", "error", fmt.Errorf("lookup consumed refresh token: %w", lookupErr))
				httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
				return
			}
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		}

		u.FamilyID = familyID
		successorLive := false
		if liveHash != nil {
			if i := slices.Index(chainHash, *liveHash); i >= 0 {
				rawRefresh, successorLive = chainRaw[i], true
			}
		}
		switch classifyReplay(rotatedAt, time.Now(), h.cfg.RefreshReuseGrace, successorLive) {
		case replayReject:

			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		case replaySessionEnded:

			clearCookies(w, h.cfg)
			httputil.WriteError(w, http.StatusUnauthorized, sessionEndedMessage)
			return
		case replayRevokeFamily:

			if _, revokeErr := h.endSession(r.Context(), userID, familyID); revokeErr != nil {
				slog.Error("auth: refresh revoke family", "error", fmt.Errorf("revoke family %s: %w", familyID, revokeErr))
				httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
				return
			}
			clearCookies(w, h.cfg)
			httputil.WriteError(w, http.StatusUnauthorized, sessionReuseMessage)
			return
		case replayReissueSuccessor:

			if err := h.pool.QueryRow(r.Context(),
				`SELECT u.id, u.name, u.email, u.avatar_url, u.session_version, u.status,
				        COALESCE(a.org_id::text, $2::text), COALESCE(a.role, om.role, 'learner')
				 FROM users u
				 LEFT JOIN org_members om ON om.org_id = $2 AND om.user_id = u.id
				 LEFT JOIN org_members a ON a.org_id = u.active_org_id AND a.user_id = u.id AND a.status = 'active'
				 WHERE u.id = $1`,
				userID, h.cfg.DefaultOrgID,
			).Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL, &u.SessionVersion, &u.Status, &u.OrgID, &u.OrgRole); err != nil {
				slog.Error("auth: refresh replay user lookup", "error", fmt.Errorf("load user %s: %w", userID, err))
				httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
				return
			}
		}
	}

	if msg := accountLockedMessage(u.Status); msg != "" {
		clearCookies(w, h.cfg)
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	newAccessToken, err := CreateAccessToken(h.cfg, Claims{
		UserID:         u.ID,
		OrgID:          u.OrgID,
		OrgRole:        u.OrgRole,
		AuthMethod:     "refresh",
		SessionVersion: u.SessionVersion,
		SessionID:      u.FamilyID,
	})
	if err != nil {
		slog.Error("auth: refresh create access token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
		return
	}

	csrfToken := authtoken.NewCSRF(h.cfg.CookieSecret)

	SetAccessCookie(w, h.cfg, newAccessToken)
	setRefreshCookie(w, h.cfg, rawRefresh)
	setCSRFCookie(w, h.cfg, csrfToken)

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"user": userResponse{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			AvatarURL: u.AvatarURL,
		},
	})
}

func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("refresh_token"); err == nil {
		if err := h.endSessionOfToken(r.Context(), authtoken.Hash(cookie.Value)); err != nil {
			slog.Error("auth: logout revoke session", "error", err)
			httputil.WriteError(w, http.StatusServiceUnavailable, "Could not sign out. Please try again.")
			return
		}
	}

	if cookie, err := r.Cookie("access_token"); err == nil {
		if claims, err := ParseToken(h.cfg, cookie.Value); err == nil {
			if err := h.cache.RevokeJTI(r.Context(), claims.ID, claims.UserID, claims.ExpiresAt.Time, "logout"); err != nil {
				slog.Error("auth: logout blocklist jti", "error", err)
				httputil.WriteError(w, http.StatusServiceUnavailable, "Could not sign out. Please try again.")
				return
			}
		}
	}

	clearCookies(w, h.cfg)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Signed out."})
}

func (h *Handler) HandleLogoutAll(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}

	if err := revokeAllSessions(r.Context(), h.pool, claims.UserID); err != nil {
		slog.Error("auth: logout-all", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Logout failed.")
		return
	}

	h.cache.InvalidateVersionCache(r.Context(), claims.UserID)
	authevents.Emit(r.Context(), h.pool, r, claims.UserID, authevents.LogoutAll)
	clearCookies(w, h.cfg)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "All sessions revoked."})
}

func revokeAllSessions(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("auth: begin logout-all tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := session.RevokeUserSessions(ctx, tx, userID); err != nil {
		return fmt.Errorf("auth: logout-all: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM device_accounts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("auth: unlink device accounts: %w", err)
	}
	if err := session.RevokeMCPConnections(ctx, tx, userID, ""); err != nil {
		return fmt.Errorf("auth: logout-all: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("auth: commit logout-all tx: %w", err)
	}
	return nil
}

func (h *Handler) HandleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req verifyEmailRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if token := strings.TrimSpace(req.Token); token != "" {
		h.verifyEmailByToken(w, r, token)
		return
	}
	if code := strings.TrimSpace(req.Code); code != "" {
		h.verifyEmailByCode(w, r, strings.TrimSpace(strings.ToLower(req.Email)), code)
		return
	}
	httputil.WriteError(w, http.StatusBadRequest, "Verification code is required.")
}

const invalidVerifyCode = "Invalid or expired code."

func (h *Handler) verifyEmailByCode(w http.ResponseWriter, r *http.Request, email, code string) {
	if len(email) > MaxEmailLen || len(code) != verifyCodeDigits || !IsValidEmail(email) {
		httputil.WriteError(w, http.StatusBadRequest, invalidVerifyCode)
		return
	}
	if h.limitByAccount(w, r, "verify-email-code", email) {
		return
	}
	tokenHash, _, ok, err := checkVerifyCode(r.Context(), h.pool, email, code)
	if err != nil {
		slog.Error("auth: verify-email code", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, invalidVerifyCode)
		return
	}
	err = h.completeEmailVerification(r.Context(), tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		httputil.WriteError(w, http.StatusBadRequest, invalidVerifyCode)
		return
	}
	if err != nil {
		slog.Error("auth: verify-email code complete", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Email verified. You can now sign in.",
	})
}

func (h *Handler) verifyEmailByToken(w http.ResponseWriter, r *http.Request, token string) {
	tokenHash := authtoken.Hash(token)

	err := h.completeEmailVerification(r.Context(), tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		var alreadyVerified bool
		if h.pool.QueryRow(r.Context(),
			`SELECT u.email_verified FROM auth_tokens t JOIN users u ON u.id = t.user_id
			 WHERE t.purpose = 'email_verify' AND t.token_hash = $1 AND t.consumed_at IS NOT NULL`,
			tokenHash,
		).Scan(&alreadyVerified) == nil && alreadyVerified {
			httputil.WriteJSON(w, http.StatusOK, map[string]string{
				"message": "Email already verified. You can sign in.",
			})
			return
		}
		httputil.WriteError(w, http.StatusBadRequest, "Invalid or expired token.")
		return
	}
	if err != nil {
		slog.Error("auth: verify-email complete", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Email verified. You can now sign in.",
	})
}

func (h *Handler) completeEmailVerification(ctx context.Context, tokenHash string) error {
	return pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		userID, _, err := consumeAuthToken(ctx, tx, "email_verify", tokenHash)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET email_verified = true WHERE id = $1`, userID); err != nil {
			return fmt.Errorf("mark verified: %w", err)
		}
		return nil
	})
}

func (h *Handler) HandleResendVerification(w http.ResponseWriter, r *http.Request) {
	var req resendVerificationRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	const msg = "If that email exists, a new verification email was sent."

	if len(req.Email) > MaxEmailLen {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	if h.limitByAccount(w, r, "resend-verification", req.Email) {
		return
	}

	var userID string
	var verified bool
	err := h.pool.QueryRow(r.Context(),
		`SELECT id, email_verified FROM users WHERE email = $1`, req.Email,
	).Scan(&userID, &verified)

	if err != nil || verified {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	if err := pgx.BeginFunc(r.Context(), h.pool, func(tx pgx.Tx) error {
		return QueueVerificationEmail(r.Context(), tx, h.cfg.EmailVerificationTTL, userID, req.Email)
	}); err != nil {
		slog.Error("auth: resend-verification", "error", err)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
}

func (h *Handler) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	const msg = "If that email exists, a reset link was sent."

	if len(req.Email) > MaxEmailLen {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	if h.limitByAccount(w, r, "forgot-password", req.Email) {
		return
	}

	_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte("dummy"))

	var userID string
	if err := h.pool.QueryRow(r.Context(),
		`SELECT id FROM users WHERE email = $1`, req.Email,
	).Scan(&userID); err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	if _, err := h.pool.Exec(r.Context(),
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'password_reset' AND user_id = $1 AND consumed_at IS NULL`,
		userID,
	); err != nil {
		slog.Error("auth: forgot-password supersede outstanding tokens", "error", err)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	rawToken, tokenHash := authtoken.New()

	expires := time.Now().Add(h.cfg.PasswordResetTTL)
	if _, err := h.pool.Exec(r.Context(),
		`INSERT INTO auth_tokens (purpose, token_hash, user_id, expires_at)
		 VALUES ('password_reset', $1, $2, $3)`,
		tokenHash, userID, expires,
	); err != nil {
		slog.Error("auth: forgot-password insert token", "error", err)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	if err := h.enqueueAuthEmail(r.Context(), "password_reset", req.Email, rawToken, "password_reset:"+tokenHash); err != nil {
		slog.Error("auth: forgot-password enqueue email", "error", err)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
}

func (h *Handler) notifySecurityChange(email, change string) {
	go func() {
		if err := SendSecurityNotice(h.cfg, email, change); err != nil {
			slog.Error("auth: security notice email", "error", err)
		}
	}()
}

func (h *Handler) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Token = strings.TrimSpace(req.Token)
	if req.Token == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Token is required.")
		return
	}
	if !validPasswordLen(req.NewPassword) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"new_password": passwordLenMsg,
		})
		return
	}

	tokenHash := authtoken.Hash(req.Token)

	var userID, userEmail, userName, userStatus string
	err := h.pool.QueryRow(r.Context(),
		`SELECT prt.user_id, u.email, u.name, u.status
		 FROM auth_tokens prt
		 JOIN users u ON u.id = prt.user_id
		 WHERE prt.purpose = 'password_reset' AND prt.token_hash = $1 AND prt.consumed_at IS NULL AND prt.expires_at > now()`,
		tokenHash,
	).Scan(&userID, &userEmail, &userName, &userStatus)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid or expired reset token.")
		return
	}

	if msg := accountLockedMessage(userStatus); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	if rej := pwpolicy.Validate(r.Context(), h.cfg.PasswordPolicy(), req.NewPassword, userEmail, userName); rej != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"new_password": rej.Reason,
		})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 12)
	if err != nil {
		slog.Error("auth: reset-password bcrypt", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		slog.Error("auth: reset-password begin tx", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck

	consumedFor, _, err := consumeAuthToken(r.Context(), tx, "password_reset", tokenHash)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && consumedFor != userID) {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid or expired reset token.")
		return
	}
	if err != nil {
		slog.Error("auth: reset-password consume token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	if _, err := tx.Exec(r.Context(),
		`UPDATE users SET password_hash = $1, updated_at = now(),
		                  session_version = session_version + 1,
		                  email_verified = true
		 WHERE id = $2`,
		string(newHash), userID,
	); err != nil {
		slog.Error("auth: reset-password update user", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	if _, err := tx.Exec(r.Context(),
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'password_reset' AND user_id = $1 AND consumed_at IS NULL`, userID,
	); err != nil {
		slog.Error("auth: reset-password mark token used", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	if err := session.RevokeAllTokens(r.Context(), tx, userID); err != nil {
		slog.Error("auth: reset-password revoke refresh tokens", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}
	if err := session.RevokeMCPConnections(r.Context(), tx, userID, ""); err != nil {
		slog.Error("auth: reset-password revoke mcp connections", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		slog.Error("auth: reset-password commit tx", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Password reset failed.")
		return
	}

	h.cache.InvalidateVersionCache(r.Context(), userID)
	authevents.Emit(r.Context(), h.pool, r, userID, authevents.PasswordReset)
	h.notifySecurityChange(userEmail, "your password was reset")

	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Password updated. Please sign in.",
	})
}

func (h *Handler) HandleMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}

	type userRow struct {
		ID                 string
		Name               string
		Email              string
		AvatarURL          *string
		PlatformRole       string
		DefaultLandingPage *string
		LastPage           *string
		Timezone           *string
	}
	var u userRow
	if err := h.pool.QueryRow(r.Context(),
		`SELECT u.id, u.name, u.email, u.avatar_url, u.platform_role, p.default_landing_page, p.last_page, p.timezone
		 FROM users u
		 LEFT JOIN user_profiles p ON p.user_id = u.id
		 WHERE u.id = $1`,
		claims.UserID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL, &u.PlatformRole, &u.DefaultLandingPage, &u.LastPage, &u.Timezone); err != nil {
		httputil.WriteError(w, http.StatusUnauthorized, "User not found.")
		return
	}

	orgs, err := h.queryUserOrgs(r.Context(), u.ID)
	if err != nil {
		slog.Error("auth: me query orgs", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load user.")
		return
	}

	onboardingCompleted, err := h.checkOnboardingCompleted(r.Context(), u.ID)
	if err != nil {
		slog.Error("auth: me check onboarding", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load user.")
		return
	}

	body := map[string]any{
		"user": userResponse{
			ID:                 u.ID,
			Name:               u.Name,
			Email:              u.Email,
			AvatarURL:          u.AvatarURL,
			PlatformRole:       u.PlatformRole,
			DefaultLandingPage: u.DefaultLandingPage,
			LastPage:           u.LastPage,
			Timezone:           u.Timezone,
		},
		"orgs":                 orgs,
		"onboarding_completed": onboardingCompleted,
	}
	if v := claims.ViewAs; v != nil {
		body["view_as"] = map[string]any{"reason": v.Reason, "expires_at": v.ExpiresAt}
	}
	httputil.WriteJSON(w, http.StatusOK, body)
}

func (h *Handler) HandleCSRFToken(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("csrf_token"); err == nil && authtoken.ValidCSRF(h.cfg.CookieSecret, cookie.Value) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"csrf_token": cookie.Value})
		return
	}

	token := authtoken.NewCSRF(h.cfg.CookieSecret)

	setCSRFCookie(w, h.cfg, token)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"csrf_token": token})
}

func (h *Handler) queryUserOrgs(ctx context.Context, userID string) ([]orgResponse, error) {
	rows, err := h.pool.Query(ctx,
		`SELECT o.id, o.slug, o.name, om.role, o.status
		 FROM organizations o
		 JOIN org_members om ON o.id = om.org_id
		 WHERE om.user_id = $1
		 ORDER BY o.name`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("auth.queryUserOrgs: %w", err)
	}
	defer rows.Close()

	var orgs []orgResponse
	for rows.Next() {
		var org orgResponse
		if err := rows.Scan(&org.ID, &org.Slug, &org.Name, &org.Role, &org.Status); err != nil {
			return nil, fmt.Errorf("auth.queryUserOrgs: %w", err)
		}
		orgs = append(orgs, org)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("auth.queryUserOrgs: %w", err)
	}
	if orgs == nil {
		orgs = []orgResponse{}
	}
	return orgs, nil
}

func (h *Handler) checkOnboardingCompleted(ctx context.Context, userID string) (bool, error) {
	var completed bool
	err := h.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM user_profiles
		   WHERE user_id = $1 AND completed_at IS NOT NULL
		 )`,
		userID,
	).Scan(&completed)
	return completed, err
}

type sessionSubject struct {
	ID             string
	Name           string
	Email          string
	AvatarURL      *string
	SessionVersion int
}

type sessionBody struct {
	User                userResponse  `json:"user"`
	Orgs                []orgResponse `json:"orgs"`
	OnboardingCompleted bool          `json:"onboarding_completed"`
}

func (h *Handler) mintSession(w http.ResponseWriter, r *http.Request, sub sessionSubject, authMethod, op, failMsg string, onboardingOverride *bool) (sessionBody, bool) {
	fail := func() (sessionBody, bool) {
		httputil.WriteError(w, http.StatusInternalServerError, failMsg)
		return sessionBody{}, false
	}

	rawRefresh, refreshHash := authtoken.New()

	familyID := uuid.NewString()

	evicted, err := h.createSessionFamily(r.Context(), newSession{
		UserID: sub.ID, TokenHash: refreshHash, FamilyID: familyID,
		DeviceHint: truncate(r.Header.Get("User-Agent"), 200), IP: authevents.TruncateIP(r.RemoteAddr),
		ExpiresAt: time.Now().Add(h.cfg.RefreshTokenTTL),
	})
	if err != nil {
		slog.Error("auth: "+op+" create session", "error", err)
		return fail()
	}
	if len(evicted) > 0 {
		h.cache.EndFamilies(r.Context(), evicted...)
		h.warnSessionsEvicted(r, sub.ID, sub.Email, familyID)
	}

	if err := h.setSessionCookies(w, r.Context(), sub.ID, familyID, sub.SessionVersion, authMethod, rawRefresh); err != nil {
		slog.Error("auth: "+op+" set session cookies", "error", err)
		return fail()
	}

	h.linkAccountToDevice(w, r, sub.ID, familyID)

	orgs, err := h.queryUserOrgs(r.Context(), sub.ID)
	if err != nil {
		slog.Error("auth: "+op+" query orgs", "error", err)
		return fail()
	}

	onboarding := false
	if onboardingOverride != nil {
		onboarding = *onboardingOverride
	} else {
		onboarding, err = h.checkOnboardingCompleted(r.Context(), sub.ID)
		if err != nil {
			slog.Error("auth: "+op+" check onboarding", "error", err)
			return fail()
		}
	}

	authevents.Emit(r.Context(), h.pool, r, sub.ID, authevents.Login)

	return sessionBody{
		User: userResponse{
			ID:        sub.ID,
			Name:      sub.Name,
			Email:     sub.Email,
			AvatarURL: sub.AvatarURL,
		},
		Orgs:                orgs,
		OnboardingCompleted: onboarding,
	}, true
}

func (h *Handler) activeOrg(ctx context.Context, userID string) (orgID, orgRole string) {
	orgID, orgRole = h.cfg.DefaultOrgID, "learner"
	if err := h.pool.QueryRow(ctx,
		`SELECT m.org_id::text, m.role FROM org_members m
		 WHERE m.user_id = $2 AND m.status = 'active'
		   AND m.org_id = COALESCE((SELECT active_org_id FROM users WHERE id = $2 AND EXISTS (
		         SELECT 1 FROM org_members x WHERE x.org_id = users.active_org_id AND x.user_id = users.id AND x.status = 'active')), $1)`,
		h.cfg.DefaultOrgID, userID,
	).Scan(&orgID, &orgRole); err != nil {
		return h.cfg.DefaultOrgID, "learner"
	}
	return orgID, orgRole
}

func (h *Handler) setSessionCookies(w http.ResponseWriter, ctx context.Context, userID, familyID string, sessionVersion int, authMethod, rawRefresh string) error {
	orgID, orgRole := h.activeOrg(ctx, userID)
	accessToken, err := CreateAccessToken(h.cfg, Claims{
		UserID:         userID,
		OrgID:          orgID,
		OrgRole:        orgRole,
		AuthMethod:     authMethod,
		SessionVersion: sessionVersion,
		SessionID:      familyID,
	})
	if err != nil {
		return fmt.Errorf("create access token: %w", err)
	}
	csrfToken := authtoken.NewCSRF(h.cfg.CookieSecret)
	SetAccessCookie(w, h.cfg, accessToken)
	setRefreshCookie(w, h.cfg, rawRefresh)
	setCSRFCookie(w, h.cfg, csrfToken)
	return nil
}

func SetAccessCookie(w http.ResponseWriter, cfg *config.Config, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		MaxAge:   int(cfg.AccessTokenTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.IsProd(),
	})
}

func setRefreshCookie(w http.ResponseWriter, cfg *config.Config, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    token,
		Path:     "/",
		MaxAge:   int(cfg.RefreshTokenTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.IsProd(),
	})
}

func setCSRFCookie(w http.ResponseWriter, cfg *config.Config, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    token,
		Path:     "/",
		MaxAge:   int(cfg.RefreshTokenTTL.Seconds()),
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
		Secure:   cfg.IsProd(),
	})
}

func clearCookies(w http.ResponseWriter, cfg *config.Config) {
	for _, name := range []string{"access_token", "refresh_token", "csrf_token"} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: name != "csrf_token",
			SameSite: http.SameSiteLaxMode,
			Secure:   cfg.IsProd(),
		})
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
