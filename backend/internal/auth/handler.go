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
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/secrets"
	"github.com/mindforge/backend/internal/session"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// emailSendHandler mirrors handlers.HandlerEmailSend (internal/jobs/handlers),
// and emailPriorityHigh mirrors jobs.PriorityHigh — both duplicated as
// literals rather than importing those packages. jobs/handlers imports this
// auth package already (to call SendVerification/SendPasswordReset from its
// own "auth_verify"/"password_reset" job cases); internal/jobs itself is
// imported by internal/middleware, which auth's own HTTP layer depends on —
// so either import back from here would cycle. MUST stay in sync with
// handlers.HandlerEmailSend ("email.send") and jobs.PriorityHigh (2).
const (
	emailSendHandler  = "email.send"
	emailPriorityHigh = 2

	// EmailHandler types for the account-security notices (mirror
	// handlers.emailTypeDuplicateRegistration / emailTypePasskeyCloneAlert /
	// emailTypeSessionEvicted).
	emailTypeDuplicateRegistration = "duplicate_registration"
	emailTypePasskeyCloneAlert     = "passkey_clone_alert"
	emailTypeSessionEvicted        = "session_evicted"
)

var emailRE = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Credential size limits, checked before any DB or bcrypt work. The frontend
// mirrors them in lib/validation/auth.ts.
const (
	MaxEmailLen    = 254 // RFC 5321 path limit
	minPasswordLen = 8
	MaxPasswordLen = 72 // bcrypt ignores everything past 72 bytes

	passwordLenMsg = "Password must be between 8 and 72 characters."
	invalidLogin   = "Invalid email or password."
)

// IsValidEmail is the address format every sign-up path accepts.
func IsValidEmail(email string) bool {
	return len(email) <= MaxEmailLen && emailRE.MatchString(email)
}

// validPasswordLen reports whether a new password is within the allowed size.
func validPasswordLen(p string) bool {
	return len(p) >= minPasswordLen && len(p) <= MaxPasswordLen
}

// dummyBcryptHash is a syntactically valid cost-12 bcrypt hash used to equalize
// response timing when no real password hash is available (unknown email, or an
// account without a password). It must parse so that CompareHashAndPassword runs
// the full cost-12 key derivation; the checksum does not correspond to any
// password. The cost MUST match the cost used by GenerateFromPassword elsewhere.
const dummyBcryptHash = "$2a$12$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

type Handler struct {
	cfg     *config.Config
	pool    *pgxpool.Pool
	cache   *session.Cache
	rdb     *redis.Client
	wa      *webauthn.WebAuthn
	limiter *ratelimit.Limiter
	vault   *secrets.Vault
}

// NewHandler constructs a Handler with the given config, DB pool, session cache,
// and Redis client (used for passkey in-flight challenge storage and for the
// account-scoped rate limiter).
func NewHandler(cfg *config.Config, pool *pgxpool.Pool, cache *session.Cache, rdb *redis.Client, vault *secrets.Vault) *Handler {
	wa, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.WebAuthnRPID,
		RPDisplayName: cfg.WebAuthnRPDisplayName,
		RPOrigins:     []string{cfg.WebAuthnRPOrigin},
	})
	if err != nil {
		// FrontendURL is validated at config load, so RPID/RPOrigin are always
		// well-formed here — this only trips on a config bug, and the passkey
		// endpoints degrade to a clear 503 rather than panicking the server.
		slog.Error("auth: webauthn config invalid — passkey endpoints will 503", "error", err)
	}
	return &Handler{cfg: cfg, pool: pool, cache: cache, rdb: rdb, wa: wa, limiter: ratelimit.New(rdb), vault: vault}
}

// enqueueAuthEmail queues an "auth_verify" or "password_reset" email as an
// email.send background job instead of sending it inline on the request
// path. Register/resend-verification/forgot-password used to call
// SendVerification/SendPasswordReset synchronously: an SMTP outage or a slow
// relay blocked the HTTP response on the send, and a failed send was only
// ever logged once with no retry and no record for support to find later.
// Routing through the job queue picks up its existing retry/backoff and
// dead-letter handling (see jobs.Fail, and the dead-letter hook registered
// for HandlerEmailSend in cmd/server/main.go) for free.
//
// idempKey is derived from the token hash so a client retry (or a double
// submit) never queues the same email twice.
func (h *Handler) enqueueAuthEmail(ctx context.Context, emailType, to, token, idempKey string) error {
	return h.enqueueEmailJob(ctx, emailType, to, map[string]any{"token": token}, idempKey)
}

// enqueueVerificationEmail queues the "auth_verify" email carrying both the
// one-tap link token and the typeable 6-digit code.
func (h *Handler) enqueueVerificationEmail(ctx context.Context, to, token, code, idempKey string) error {
	return h.enqueueEmailJob(ctx, "auth_verify", to, map[string]any{"token": token, "code": code}, idempKey)
}

func (h *Handler) enqueueEmailJob(ctx context.Context, emailType, to string, templateData map[string]any, idempKey string) error {
	payload, err := json.Marshal(map[string]any{
		"type":          emailType,
		"to":            to,
		"template_data": templateData,
	})
	if err != nil {
		return fmt.Errorf("auth: marshal %s email payload: %w", emailType, err)
	}
	if _, err := h.pool.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 VALUES ($1, 'queued', $2, $3, $4)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		emailSendHandler, emailPriorityHigh, payload, idempKey,
	); err != nil {
		return fmt.Errorf("auth: enqueue %s email (to=%s): %w", emailType, to, err)
	}
	return nil
}

// limitByAccount applies a rate limit keyed on the account being acted upon,
// independent of the per-IP limit the RateLimit middleware already applied.
//
// The IP limit cannot carry this load on its own: every browser-facing auth
// call reaches this service from the Next.js server rather than from the user's
// browser, so one address fronts the entire user base. Keyed on IP alone, ten
// bad passwords from one person would lock every user out of login, while an
// attacker working through a password list against a single account would never
// be singled out. Keying on the account fixes both directions.
//
// action namespaces the key so login attempts and password-reset requests do
// not consume each other's budget. Returns true when the caller should stop.
func (h *Handler) limitByAccount(w http.ResponseWriter, r *http.Request, action, account string) bool {
	if account == "" {
		return false
	}
	// Hashed so the key does not put a plaintext email address into Redis.
	key := "rl:acct:" + action + ":" + HashToken(account)
	allowed, retryAfter := h.limiter.Allow(r.Context(), key, h.cfg.AuthRateLimitMax, h.cfg.AuthRateLimitWindow)
	if allowed {
		return false
	}
	w.Header().Set("Retry-After", fmt.Sprintf("%d", ratelimit.RetryAfterSeconds(retryAfter)))
	httputil.WriteError(w, http.StatusTooManyRequests, "Too many requests. Please try again later.")
	return true
}

// Failed-login throttling (M-04). Locks are keyed by (email, client IP), so a
// remote attacker who fails against a victim's address only locks their own
// address out, never the victim. Only failures count; a success never spends
// budget. A separate per-email counter across all IPs can only add delay, so a
// distributed attack is slowed without ever denying the real owner.
const (
	maxLoginBackoff = 24 * time.Hour
	// emailFailWindow is how long failures across all IPs are remembered.
	emailFailWindow = 15 * time.Minute
	// emailDelayFactor scales AuthRateLimitMax into the per-email failure count
	// beyond which responses start to be delayed.
	emailDelayFactor = 5
	emailDelayStep   = 500 * time.Millisecond
	emailDelayMax    = 3 * time.Second
)

// remoteHost is the client address RealIP middleware resolved, without port.
func remoteHost(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// loginFailKey is the Redis counter of failed logins for one (email, IP).
func loginFailKey(email, ip string) string {
	return "rl:loginfail:" + HashToken(email+"|"+ip)
}

func loginEmailFailKey(email string) string {
	return "rl:loginfail:email:" + HashToken(email)
}

// loginBackoff returns how long login for (email, ip) is locked, or zero.
func (h *Handler) loginBackoff(ctx context.Context, email, ip string) time.Duration {
	key := loginFailKey(email, ip)
	n, err := h.rdb.Get(ctx, key).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		// Redis is down: the limiter keeps a per-replica in-process window, so
		// throttling degrades instead of switching off.
		_, wait := h.limiter.Allow(ctx, "rl:loginfallback:"+HashToken(email+"|"+ip), h.cfg.AuthRateLimitMax, h.cfg.AuthRateLimitWindow)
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

// recordLoginFailure counts a failed login against the (email, IP) lock, whose
// window doubles per failure past the limit, and against the per-email delay
// counter.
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

// loginDelayFor is the response delay once failures across all IPs for one
// email pass the delay threshold.
func loginDelayFor(failures, max int) time.Duration {
	over := failures - max*emailDelayFactor
	if over <= 0 {
		return 0
	}
	return min(time.Duration(over)*emailDelayStep, emailDelayMax)
}

// delayForEmail sleeps (honouring cancellation) when the email is under a
// distributed guessing attack.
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

// loginLockWindow is the counter lifetime after the failures-th failure: the
// base window until max is reached, then doubling per extra failure, capped.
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

// Account statuses, mirrored from the users.status CHECK constraint.
const (
	StatusActive      = "active"
	StatusSuspended   = "suspended"
	StatusDeactivated = "deactivated"
)

// registrationLegalVersion is the Terms/Privacy version stamped on the
// acceptance rows written at registration. Must match
// legal.CurrentVersion(legal.DocTerms) / (legal.DocPrivacy) — kept as a
// literal here rather than imported to avoid an auth<->legal import cycle.
const registrationLegalVersion = "2026-10-28"

// accountLockedMessage returns the message to show for a non-active account, or
// "" when the account may sign in.
//
// Deliberately vague about which of the two locked states applies. The
// distinction matters to operators, not to whoever is at the keyboard, and
// spelling it out would tell an attacker probing an address whether the account
// was banned or closed by its owner.
func accountLockedMessage(status string) string {
	if status == StatusActive {
		return ""
	}
	return "This account is not available. Contact support if you think this is a mistake."
}

// ─── request / response types ─────────────────────────────────────────────────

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

// verifyEmailRequest carries either the emailed link token, or the address plus
// the 6-digit code from the same email.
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
	// Timezone is null until the student (or their device, via the app shell) sets it.
	Timezone *string `json:"timezone"`
}

type orgResponse struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// ─── HandleRegister ───────────────────────────────────────────────────────────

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

	// Before the duplicate check, so a closed deployment answers the same for
	// registered and unregistered emails (no enumeration oracle).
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

	// Runs after the length/format checks so an obviously-invalid request never
	// reaches the breach lookup, and after the rate limit so the endpoint cannot
	// be used to drive traffic at a third party.
	if rej := ValidatePassword(r.Context(), h.cfg, req.Password, req.Email, req.Name); rej != nil {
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
		// Equalize timing with the new-email path, which pays for a cost-12 bcrypt.
		_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte(req.Password))
		// Anti-enumeration: never reveal that the email is already registered.
		// Respond exactly as a fresh registration would and notify the existing
		// account holder out-of-band. This is unconditional — the previous
		// version returned a plain 409 outside production, which turned a
		// mis-set ENV into an account-enumeration oracle.
		// Hour-bucketed key: repeated attempts within the hour send one notice
		// (no mail-bombing the account holder), later attempts notify again.
		if err := h.enqueueAuthEmail(r.Context(), emailTypeDuplicateRegistration, req.Email, "",
			"dup_reg:"+HashToken(req.Email)+":"+time.Now().UTC().Format("2006010215")); err != nil {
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
	// Brand-new user ID, so no permission cache entry can exist to invalidate.
	if err := sysrole.Sync(r.Context(), tx, h.cfg.DefaultOrgID, userID, "learner", ""); err != nil {
		slog.Error("auth: register sync member role", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	// Records consent to both documents at once, since the registration form
	// has a single "I agree to the Terms and Privacy Policy" checkbox.
	// Version literals must match legal.CurrentVersion(legal.DocTerms) /
	// (legal.DocPrivacy) — duplicated here rather than imported to avoid an
	// auth<->legal import cycle (legal's handler imports auth for RequireClaims).
	if _, err := tx.Exec(r.Context(),
		`INSERT INTO legal_acceptances (user_id, doc_type, version, ip)
		 VALUES ($1, 'terms', $2, $3), ($1, 'privacy', $2, $3)`,
		userID, registrationLegalVersion, authevents.TruncateIP(r.RemoteAddr),
	); err != nil {
		slog.Error("auth: register insert legal_acceptances", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	emailToken, emailCode, err := issueEmailVerification(r.Context(), tx, userID, h.cfg.EmailVerificationTTL)
	if err != nil {
		slog.Error("auth: register issue email verification", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		slog.Error("auth: register commit tx", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Registration failed.")
		return
	}

	// The queued email.send job (handled by EmailHandler's "auth_verify" case)
	// itself decides between SMTP and a stdout log based on the environment.
	// The token is never returned in the response body: it used to be echoed
	// as "dev_token" outside production, which meant a mis-set ENV handed
	// anyone a verification token for an address they do not own — i.e.
	// account takeover by registering as someone else. On a local stack the
	// token is in the server log, which is where a developer already looks.
	if err := h.enqueueVerificationEmail(r.Context(), req.Email, emailToken, emailCode, "auth_verify:"+HashToken(emailToken)); err != nil {
		slog.Error("auth: register enqueue verification email", "error", err)
	}

	httputil.WriteJSON(w, http.StatusCreated, map[string]string{
		"message": "Check your email to verify your account.",
	})
}

// ─── HandleLogin ──────────────────────────────────────────────────────────────

func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// No stored credential can exceed these, so reject before backoff, DB and
	// bcrypt spend anything on it.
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
			// A database fault is not a wrong password: do not count it against the account.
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

	// Checked only after the password matched: an unauthenticated caller must
	// not be able to probe which addresses are locked.
	if msg := accountLockedMessage(u.Status); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	if !u.EmailVerified {
		httputil.WriteError(w, http.StatusForbidden, "Please verify your email before signing in.")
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

// ─── HandleRefresh ────────────────────────────────────────────────────────────

// withinReuseGrace reports whether a token rotated at rotatedAt was rotated
// recently enough that a second presentation is a multi-tab race, not theft.
// A never-rotated token (nil) is never in grace.
func withinReuseGrace(rotatedAt *time.Time, now time.Time, grace time.Duration) bool {
	return rotatedAt != nil && now.Sub(*rotatedAt) <= grace
}

// The 401 bodies for a consumed refresh token.
const (
	sessionEndedMessage = "Your session has ended. Please sign in again."
	sessionReuseMessage = "Session reuse detected. This session was signed out. Please sign in again."
)

// replayAction is what HandleRefresh does with an already-consumed token.
type replayAction int

const (
	// replayRevokeFamily: rotated, and outside the grace window — treat as theft.
	replayRevokeFamily replayAction = iota
	// replayReissueSuccessor: inside the window and the successor this token
	// rotated into is still live — answer exactly as the winning request did.
	replayReissueSuccessor
	// replayReject: inside the window but the successor is gone (logged out,
	// family revoked, or already rotated on). Refuse without revoking, so a
	// chain that legitimately moved on is left intact.
	replayReject
	// replaySessionEnded: revoked without ever being rotated, so the session
	// was ended on purpose and the token was never used twice.
	replaySessionEnded
)

// classifyReplay decides how to answer a refresh token that was already
// rotated or revoked. successorLive reports whether the token derived from it
// by successorRefreshToken still exists unrevoked and unexpired.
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

// refreshUser is the identity HandleRefresh mints the new access token for.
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

	tokenHash := HashToken(cookie.Value)

	// Claim the token and rotate it in a single statement. Splitting this into a
	// SELECT that checks rotated_at/revoked_at followed by a later UPDATE let two
	// concurrent refreshes both pass the check and both rotate; the loser then
	// issued a token descending from an already-rotated parent, whose next use
	// tripped the theft detection below and revoked the entire family — signing
	// the user out of everything. That race is not theoretical: the Next.js edge
	// middleware fires this endpoint on any protected navigation with an expired
	// access token, and parallel navigations and prefetches overlap by design.
	//
	// Because the UPDATE carries the predicates, only one caller can ever match.
	// It runs in the same transaction as the replacement INSERT so that a failure
	// to issue the new token rolls the rotation back, rather than burning the
	// user's only refresh token; a concurrent caller blocks on the row lock and
	// then matches zero rows, which is exactly the intended outcome.
	rawRefresh, refreshHash := successorRefreshToken(h.cfg, cookie.Value)

	// Rotate the old token, insert its replacement, and load the user + org
	// role in a single round trip instead of six (BEGIN, UPDATE, INSERT,
	// COMMIT, user SELECT, org-role SELECT). This endpoint fires on every
	// protected navigation once the access token expires, so each extra
	// round trip to the DB is latency every such navigation pays. Chaining
	// the writes through CTEs keeps the same all-or-nothing guarantee an
	// explicit transaction gave — a single statement is always atomic in
	// Postgres — without paying for separate BEGIN/COMMIT round trips.
	// `inserted` only fires when `rotated` actually produced a row (its
	// SELECT source is `rotated`), so the original race safety holds: a
	// concurrent refresh against the same token hits the same UPDATE
	// predicate, the row lock serializes the two attempts, and the loser's
	// UPDATE matches zero rows — same outcome as before, just without a
	// manual transaction to express it.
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

		// No row claimed. Either the token never existed or simply aged out —
		// both unremarkable — or it was already consumed, which is either the
		// theft signal or a benign race: the Next.js proxy fires this endpoint
		// on any protected navigation with an expired access token, so parallel
		// navigations/prefetches legitimately submit the same stale cookie
		// moments after a sibling request rotated it, and a client can lose the
		// winning response entirely (aborted navigation). rotated_at/revoked_at
		// are set together at rotation time (see the UPDATE above), so a
		// rotated_at within the grace window identifies that race rather than
		// reuse of a stolen or independently-revoked token.
		var familyID, userID string
		var rotatedAt *time.Time
		var successorLive bool
		if lookupErr := h.pool.QueryRow(r.Context(),
			`SELECT p.family_id, p.user_id, p.rotated_at,
			        EXISTS (SELECT 1 FROM refresh_tokens s
			                WHERE s.token_hash = $2 AND s.revoked_at IS NULL AND s.expires_at > now())
			 FROM refresh_tokens p
			 WHERE p.token_hash = $1 AND (p.rotated_at IS NOT NULL OR p.revoked_at IS NOT NULL)`,
			tokenHash, refreshHash,
		).Scan(&familyID, &userID, &rotatedAt, &successorLive); lookupErr != nil {
			if !errors.Is(lookupErr, pgx.ErrNoRows) {
				slog.Error("auth: refresh replay lookup", "error", fmt.Errorf("lookup consumed refresh token: %w", lookupErr))
				httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
				return
			}
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		}

		u.FamilyID = familyID
		switch classifyReplay(rotatedAt, time.Now(), h.cfg.RefreshReuseGrace, successorLive) {
		case replayReject:
			// No clearCookies: the browser may already hold the live successor,
			// and expiring it here would sign the user out for nothing.
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid or expired refresh token.")
			return
		case replaySessionEnded:
			// Signed out, evicted by the session limit or revoked: revoking
			// already covered the whole family, so there is nothing to protect.
			clearCookies(w, h.cfg)
			httputil.WriteError(w, http.StatusUnauthorized, sessionEndedMessage)
			return
		case replayRevokeFamily:
			// A token that has already been rotated must never be accepted
			// again. Revoke the whole family so neither the legitimate user
			// nor the attacker keeps a live session.
			if _, revokeErr := h.endSession(r.Context(), userID, familyID); revokeErr != nil {
				slog.Error("auth: refresh revoke family", "error", fmt.Errorf("revoke family %s: %w", familyID, revokeErr))
				httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
				return
			}
			clearCookies(w, h.cfg)
			httputil.WriteError(w, http.StatusUnauthorized, sessionReuseMessage)
			return
		case replayReissueSuccessor:
			// Fall through to the normal response below with the same derived
			// successor the winning request issued, so every racing response
			// sets an identical refresh_token and the browser converges on it
			// whichever arrives last (or if the winner's never arrived at all).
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

	// A locked account must not be able to extend its session. The status
	// writer also bumps session_version, so live access tokens are already
	// dead; this closes the refresh path behind them.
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

	csrfToken, err := CreateCSRFToken(h.cfg)
	if err != nil {
		slog.Error("auth: refresh generate csrf token", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Refresh failed.")
		return
	}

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

// ─── HandleLogout ─────────────────────────────────────────────────────────────

func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("refresh_token"); err == nil {
		if err := h.endSessionOfToken(r.Context(), HashToken(cookie.Value)); err != nil {
			// Cookies stay so the client can retry; clearing them would orphan a live refresh token.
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

// ─── HandleLogoutAll ─────────────────────────────────────────────────────────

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

// revokeAllSessions revokes the user's refresh tokens and bumps session_version
// in one transaction, so a partial failure cannot leave refresh tokens revoked
// while access tokens stay valid.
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
	if err := revokeMCPConnections(ctx, tx, userID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("auth: commit logout-all tx: %w", err)
	}
	return nil
}

// ─── HandleVerifyEmail ────────────────────────────────────────────────────────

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
	evID, userID, ok, err := checkVerifyCode(r.Context(), h.pool, email, code)
	if err != nil {
		slog.Error("auth: verify-email code", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, invalidVerifyCode)
		return
	}
	if err := h.completeEmailVerification(r.Context(), evID, userID); err != nil {
		slog.Error("auth: verify-email code complete", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Email verified. You can now sign in.",
	})
}

func (h *Handler) verifyEmailByToken(w http.ResponseWriter, r *http.Request, token string) {
	tokenHash := HashToken(token)

	var evID, userID string
	err := h.pool.QueryRow(r.Context(),
		`SELECT id, user_id FROM auth_tokens
		 WHERE purpose = 'email_verify' AND token_hash = $1 AND consumed_at IS NULL AND expires_at > now()`,
		tokenHash,
	).Scan(&evID, &userID)
	if err != nil {
		// A reused link (refresh, double click) for an already-verified account is
		// success, not an error. The token hash is secret, so this leaks nothing.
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

	if err := h.completeEmailVerification(r.Context(), evID, userID); err != nil {
		slog.Error("auth: verify-email complete", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Verification failed.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{
		"message": "Email verified. You can now sign in.",
	})
}

// completeEmailVerification consumes the verification row and flips
// email_verified in one transaction. It is the only place that does so, for
// both the link and the code.
func (h *Handler) completeEmailVerification(ctx context.Context, evID, userID string) error {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `UPDATE auth_tokens SET consumed_at = now() WHERE id = $1`, evID); err != nil {
		return fmt.Errorf("consume token: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET email_verified = true WHERE id = $1`, userID); err != nil {
		return fmt.Errorf("mark verified: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// ─── HandleResendVerification ─────────────────────────────────────────────────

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

	// Account-scoped so this endpoint cannot be used to mail-bomb one address,
	// nor to keep re-issuing verification links for an account someone else
	// registered under a victim's address.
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

	emailToken, emailCode, err := issueEmailVerification(r.Context(), h.pool, userID, h.cfg.EmailVerificationTTL)
	if err != nil {
		slog.Error("auth: resend-verification issue token", "error", err)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	// The queued job already logs instead of mailing on a local stack; a
	// duplicate branch here would log the token a second time and, more to
	// the point, decide that with its own copy of the environment check.
	if err := h.enqueueVerificationEmail(r.Context(), req.Email, emailToken, emailCode, "auth_verify:"+HashToken(emailToken)); err != nil {
		slog.Error("auth: resend-verification enqueue email", "error", err)
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
}

// ─── HandleForgotPassword ─────────────────────────────────────────────────────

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

	// Account-scoped so one address cannot be mail-bombed with reset links.
	if h.limitByAccount(w, r, "forgot-password", req.Email) {
		return
	}

	// Burn a fixed bcrypt's worth of time on every path so the response time does
	// not distinguish a known address from an unknown one.
	_ = bcrypt.CompareHashAndPassword([]byte(dummyBcryptHash), []byte("dummy"))

	var userID string
	if err := h.pool.QueryRow(r.Context(),
		`SELECT id FROM users WHERE email = $1`, req.Email,
	).Scan(&userID); err != nil {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	// Supersede any reset token still outstanding for this account. Without
	// this, every unused link ever requested stays live until it ages out, so a
	// link that leaked from an inbox or a proxy log keeps working even after the
	// user has requested a fresh one.
	if _, err := h.pool.Exec(r.Context(),
		`UPDATE auth_tokens SET consumed_at = now()
		 WHERE purpose = 'password_reset' AND user_id = $1 AND consumed_at IS NULL`,
		userID,
	); err != nil {
		slog.Error("auth: forgot-password supersede outstanding tokens", "error", err)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

	rawToken, tokenHash, err := CreateRefreshToken()
	if err != nil {
		slog.Error("auth: forgot-password generate token", "error", err)
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": msg})
		return
	}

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

// notifySecurityChange emails the account owner about a credential change in
// the background; delivery failure is logged, never surfaced to the request.
func (h *Handler) notifySecurityChange(email, change string) {
	go func() {
		if err := SendSecurityNotice(h.cfg, email, change); err != nil {
			slog.Error("auth: security notice email", "error", err)
		}
	}()
}

// ─── HandleResetPassword ─────────────────────────────────────────────────────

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

	tokenHash := HashToken(req.Token)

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

	// A reset must not reactivate or extend a suspended/deactivated account.
	if msg := accountLockedMessage(userStatus); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	// The same policy registration applies — a reset must not be a way around it.
	if rej := ValidatePassword(r.Context(), h.cfg, req.NewPassword, userEmail, userName); rej != nil {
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

	// email_verified is set here too. Following a reset link proves control of
	// the mailbox just as the signup verification link does, so leaving the flag
	// alone stranded anyone who reset before verifying: they held a valid
	// password and still got "Please verify your email" at login, with the
	// verification mail sitting in the same inbox they had just proven they own.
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

	// Consume every outstanding reset token for the account, not just the one
	// presented, so a second link mailed earlier cannot be redeemed afterwards.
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
	if err := revokeMCPConnections(r.Context(), tx, userID); err != nil {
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

// ─── HandleMe ────────────────────────────────────────────────────────────────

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

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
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
	})
}

// ─── HandleCSRFToken ─────────────────────────────────────────────────────────

// HandleCSRFToken issues a fresh CSRF token for unauthenticated page loads.
func (h *Handler) HandleCSRFToken(w http.ResponseWriter, r *http.Request) {
	// Reuse the existing cookie only if it carries a valid signature — never echo
	// back an unsigned or attacker-injected value, which would defeat the guard.
	if cookie, err := r.Cookie("csrf_token"); err == nil && ValidCSRFToken(h.cfg, cookie.Value) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"csrf_token": cookie.Value})
		return
	}

	token, err := CreateCSRFToken(h.cfg)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to generate CSRF token.")
		return
	}

	setCSRFCookie(w, h.cfg, token)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"csrf_token": token})
}

// ─── shared helpers ───────────────────────────────────────────────────────────

func (h *Handler) queryUserOrgs(ctx context.Context, userID string) ([]orgResponse, error) {
	rows, err := h.pool.Query(ctx,
		`SELECT o.id, o.slug, o.name, om.role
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
		if err := rows.Scan(&org.ID, &org.Slug, &org.Name, &org.Role); err != nil {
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

// ─── session minting ──────────────────────────────────────────────────────────

// sessionSubject is the verified user every sign-in path has loaded and
// cleared (password match / authenticator response / provider vouching, plus
// the account-lock check) before it mints a session.
type sessionSubject struct {
	ID             string
	Name           string
	Email          string
	AvatarURL      *string
	SessionVersion int
}

// sessionBody is the JSON body every sign-in endpoint returns.
type sessionBody struct {
	User                userResponse  `json:"user"`
	Orgs                []orgResponse `json:"orgs"`
	OnboardingCompleted bool          `json:"onboarding_completed"`
}

// mintSession is the tail shared by password, passkey and social sign-in:
// cap the number of live session families, resolve the default-org role, mint
// the access/refresh/CSRF triple, persist the refresh row, set the three
// cookies and assemble the sign-in response.
//
// It exists because the same ~80 lines were copied into each sign-in path, so
// a fix to any one of them (a new claim, a cookie attribute, the session cap)
// had to be repeated everywhere and drifted where it was not.
//
// op labels the caller in the error log ("login", "webauthn login finish", ...)
// and failMsg is the message written with a 500. onboardingOverride supplies a
// value the caller already knows (social carries it across the one-time
// exchange token); nil makes the helper read it from the database.
//
// Returns ok=false with the response already written on failure.
func (h *Handler) mintSession(w http.ResponseWriter, r *http.Request, sub sessionSubject, authMethod, op, failMsg string, onboardingOverride *bool) (sessionBody, bool) {
	fail := func() (sessionBody, bool) {
		httputil.WriteError(w, http.StatusInternalServerError, failMsg)
		return sessionBody{}, false
	}

	rawRefresh, refreshHash, err := CreateRefreshToken()
	if err != nil {
		slog.Error("auth: "+op+" create refresh token", "error", err)
		return fail()
	}

	// The canonical form, as family_id::text returns it: it becomes the access
	// token's sid.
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

// activeOrg resolves the org a fresh access token is scoped to: the org the
// user last switched to, else the default org, when the membership is still
// active.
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

// setSessionCookies mints the access token for the user's active org and sets
// the access/refresh/CSRF triple. Sign-in and account switching share it so the
// cookie set cannot drift between them.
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
	csrfToken, err := CreateCSRFToken(h.cfg)
	if err != nil {
		return fmt.Errorf("create csrf token: %w", err)
	}
	SetAccessCookie(w, h.cfg, accessToken)
	setRefreshCookie(w, h.cfg, rawRefresh)
	setCSRFCookie(w, h.cfg, csrfToken)
	return nil
}

// ─── cookie helpers ───────────────────────────────────────────────────────────

// Cookie lifetimes derive from the configured token TTLs rather than being
// written out as literals, so the cookie and the JWT cannot drift apart.
//
// Exported because org-switch (internal/orgs) re-issues the access cookie too;
// every caller must go through here so the cookie and the token cannot pick up
// different lifetimes again.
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

// setCSRFCookie sets a readable (non-HttpOnly) cookie so the browser can read
// the value and echo it back via the X-CSRF-Token header on each mutation.
//
// It is scoped to the refresh TTL, not the access TTL: /api/auth/refresh now
// requires a CSRF token, and that call happens precisely when the access token
// has expired. A CSRF cookie that died alongside the access token would make
// every silent refresh fail and force a fresh login every ACCESS_TOKEN_TTL.
// The value is a signed random nonce, not a credential — its lifetime carries
// no secrecy requirement of its own.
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

// clearCookies expires all three auth cookies. Secure must match the attribute
// they were set with: browsers key a cookie on (name, domain, path) and ignore
// Secure when matching, so deletion worked either way, but an intermediary that
// does inspect the attribute should see a consistent pair.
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

// ─── string helpers ───────────────────────────────────────────────────────────

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
