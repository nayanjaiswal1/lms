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

// Message headers and footer making the digest one-click unsubscribable
// (RFC 8058).
const (
	HeaderListUnsubscribe     = "List-Unsubscribe"
	HeaderListUnsubscribePost = "List-Unsubscribe-Post"
	ListUnsubscribePostValue  = "List-Unsubscribe=One-Click"
	unsubscribeFooterPrefix   = "Unsubscribe: "
	unsubscribedHTML          = "<!doctype html><meta charset=utf-8><p>You are unsubscribed from the daily learning recap</p>"
	tokenSignedPrefix         = "revision_digest:"
)

// Token returns the unsubscribe token for userID: base64url(userID "." hex
// HMAC-SHA256). No expiry and no table: it can only switch the digest off, and
// the secret is the only thing that can mint one.
func Token(secret, userID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(userID + "." + sign(secret, userID)))
}

// Verify returns the user a token was minted for, or ok=false if it is
// malformed or its signature does not match.
func Verify(secret, token string) (userID string, ok bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", false
	}
	id, sig, found := strings.Cut(string(raw), ".")
	if !found || id == "" {
		return "", false
	}
	if !hmac.Equal([]byte(sig), []byte(sign(secret, id))) {
		return "", false
	}
	return id, true
}

func sign(secret, userID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(tokenSignedPrefix + userID))
	return hex.EncodeToString(mac.Sum(nil))
}

// UnsubscribeURL is the absolute link for userID, built on the backend's
// public base URL (the endpoint is served by the backend, not the frontend).
func UnsubscribeURL(backendURL, secret, userID string) string {
	return strings.TrimRight(backendURL, "/") + UnsubscribePath + "?t=" + url.QueryEscape(Token(secret, userID))
}

// WithUnsubscribe appends the footer link to body and returns the headers that
// make mail clients show their own one-click unsubscribe button.
func WithUnsubscribe(body, link string) (string, map[string]string) {
	return body + "\n\n" + unsubscribeFooterPrefix + link, map[string]string{
		HeaderListUnsubscribe:     "<" + link + ">",
		HeaderListUnsubscribePost: ListUnsubscribePostValue,
	}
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
		userID, ok := Verify(h.secret, r.URL.Query().Get("t"))
		if !ok {
			httputil.WriteError(w, http.StatusBadRequest, "invalid unsubscribe link")
			return
		}
		if err := h.optOut(r.Context(), userID); err != nil {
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

// optOut flips notifications.revision_digest off, creating the profile row if
// the user never had one. A token for a deleted user inserts nothing.
func (h *UnsubscribeHandler) optOut(ctx context.Context, userID string) error {
	_, err := h.pool.Exec(ctx,
		`INSERT INTO user_profiles (user_id, notifications)
		 SELECT id, '{"revision_digest": false}'::jsonb FROM users WHERE id = $1
		 ON CONFLICT (user_id) DO UPDATE
		 SET notifications = jsonb_set(coalesce(user_profiles.notifications,'{}'::jsonb),'{revision_digest}','false'::jsonb),
		     updated_at = now()`, userID)
	if err != nil {
		return fmt.Errorf("digest: unsubscribe user %s: %w", userID, err)
	}
	return nil
}
