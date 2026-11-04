package digest

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/httputil"
)

// UnsubscribePath is the public one-click unsubscribe endpoint (POST for mail
// clients' List-Unsubscribe-Post, GET for the footer link). Under /api/public/
// so the public rate limit applies; no auth, since the signed token is the proof.
const UnsubscribePath = "/api/public/digest/unsubscribe"

// Preference keys under user_profiles.notifications that an unsubscribe link
// can switch off. KeyRevisionDigest is the default for links with no key.
const (
	KeyRevisionDigest = "revision_digest"
	KeyPathReminder   = "path_reminder"
	unsubscribeKeyArg = "k"
	unsubscribedHTML  = "<!doctype html><meta charset=utf-8><p>You are unsubscribed from these emails</p>"
)

var unsubscribableKeys = map[string]bool{KeyRevisionDigest: true, KeyPathReminder: true}

// Token returns the digest unsubscribe token for userID.
func Token(secret, userID string) string { return TokenFor(secret, KeyRevisionDigest, userID) }

// TokenFor returns the unsubscribe token for one preference key: base64url(userID
// "." hex HMAC-SHA256 over key:userID). No expiry and no table: it can only
// switch that one email off, and the secret is the only thing that can mint one.
// The digest key signs "revision_digest:<id>", so links already sent stay valid.
func TokenFor(secret, key, userID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(userID + "." + sign(secret, key, userID)))
}

// Verify returns the user a digest token was minted for, or ok=false.
func Verify(secret, token string) (userID string, ok bool) {
	return VerifyFor(secret, KeyRevisionDigest, token)
}

// VerifyFor returns the user a token for key was minted for, or ok=false if it
// is malformed or its signature does not match.
func VerifyFor(secret, key, token string) (userID string, ok bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", false
	}
	id, sig, found := strings.Cut(string(raw), ".")
	if !found || id == "" {
		return "", false
	}
	if !hmac.Equal([]byte(sig), []byte(sign(secret, key, id))) {
		return "", false
	}
	return id, true
}

func sign(secret, key, userID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(key + ":" + userID))
	return hex.EncodeToString(mac.Sum(nil))
}

// UnsubscribeURL is the absolute digest link for userID.
func UnsubscribeURL(backendURL, secret, userID string) string {
	return UnsubscribeURLFor(backendURL, secret, KeyRevisionDigest, userID)
}

// UnsubscribeURLFor is the absolute link that switches key off for userID,
// built on the backend's public base URL (the endpoint is served by the backend).
func UnsubscribeURLFor(backendURL, secret, key, userID string) string {
	return strings.TrimRight(backendURL, "/") + UnsubscribePath + "?t=" + url.QueryEscape(TokenFor(secret, key, userID)) +
		"&" + unsubscribeKeyArg + "=" + url.QueryEscape(key)
}

// UnsubscribeHandler serves UnsubscribePath.
type UnsubscribeHandler struct {
	pool   *pgxpool.Pool
	secret string
}

func NewUnsubscribeHandler(pool *pgxpool.Pool, secret string) *UnsubscribeHandler {
	return &UnsubscribeHandler{pool: pool, secret: secret}
}

// RegisterPublicRoutes mounts the endpoint outside auth and CSRF.
func (h *UnsubscribeHandler) RegisterPublicRoutes(r chi.Router) {
	r.Post(UnsubscribePath, h.handle(false))
	r.Get(UnsubscribePath, h.handle(true))
}

// handle verifies the token before touching the DB. GET (a person clicking the
// footer link) answers with a page; POST (a mail client's one-click) with an
// empty 200. Both perform the same idempotent write.
func (h *UnsubscribeHandler) handle(page bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get(unsubscribeKeyArg)
		if key == "" {
			key = KeyRevisionDigest
		}
		userID, ok := VerifyFor(h.secret, key, r.URL.Query().Get("t"))
		if !ok || !unsubscribableKeys[key] {
			httputil.WriteError(w, http.StatusBadRequest, "invalid unsubscribe link")
			return
		}
		if err := h.optOut(r.Context(), key, userID); err != nil {
			slog.ErrorContext(r.Context(), "digest: unsubscribe failed", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "could not unsubscribe")
			return
		}
		if page {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, unsubscribedHTML)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// optOut flips notifications.<key> off, creating the profile row if the user
// never had one. A token for a deleted user inserts nothing. key is one of
// unsubscribableKeys, never caller text, but it is still bound as a parameter.
func (h *UnsubscribeHandler) optOut(ctx context.Context, key, userID string) error {
	_, err := h.pool.Exec(ctx,
		`INSERT INTO user_profiles (user_id, notifications)
		 SELECT id, jsonb_build_object($2::text, false) FROM users WHERE id = $1
		 ON CONFLICT (user_id) DO UPDATE
		 SET notifications = jsonb_set(coalesce(user_profiles.notifications,'{}'::jsonb), ARRAY[$2::text], 'false'::jsonb),
		     updated_at = now()`, userID, key)
	if err != nil {
		return fmt.Errorf("digest: unsubscribe user %s (%s): %w", userID, key, err)
	}
	return nil
}
