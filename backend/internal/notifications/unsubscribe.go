package notifications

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
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/mailer"
)

const (
	HeaderListUnsubscribe     = "List-Unsubscribe"
	HeaderListUnsubscribePost = "List-Unsubscribe-Post"
	ListUnsubscribePostValue  = "List-Unsubscribe=One-Click"

	UnsubscribePath = "/api/public/digest/unsubscribe"

	KeyRevisionDigest = "revision_digest"
	KeyPathReminder   = "path_reminder"
	KeyWeeklyRecap    = "weekly_recap"
	KeyMonthlyReport  = "monthly_report"

	unsubscribeKeyArg = "k"
	unsubscribedHTML  = "<!doctype html><meta charset=utf-8><p>You are unsubscribed from these emails</p>"
)

func WithUnsubscribe(body, link string) (string, map[string]string) {
	return body + "\n\n" + mailer.UnsubscribeFooterPrefix + link, map[string]string{
		HeaderListUnsubscribe:     "<" + link + ">",
		HeaderListUnsubscribePost: ListUnsubscribePostValue,
	}
}

func unsubscribable(key string) bool {
	if key == KeyRevisionDigest || key == KeyPathReminder || key == KeyWeeklyRecap || key == KeyMonthlyReport {
		return true
	}
	channel, category, _ := strings.Cut(key, ".")
	return channel == ChannelEmail && slices.Contains(Categories, category)
}

func TokenFor(secret, key, userID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(userID + "." + sign(secret, key, userID)))
}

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

func UnsubscribeURLFor(backendURL, secret, key, userID string) string {
	return strings.TrimRight(backendURL, "/") + UnsubscribePath + "?t=" + url.QueryEscape(TokenFor(secret, key, userID)) +
		"&" + unsubscribeKeyArg + "=" + url.QueryEscape(key)
}

type UnsubscribeHandler struct {
	pool   *pgxpool.Pool
	secret string
}

func NewUnsubscribeHandler(pool *pgxpool.Pool, secret string) *UnsubscribeHandler {
	return &UnsubscribeHandler{pool: pool, secret: secret}
}

func (h *UnsubscribeHandler) RegisterPublicRoutes(r chi.Router) {
	r.Post(UnsubscribePath, h.handle(false))
	r.Get(UnsubscribePath, h.handle(true))
}

func (h *UnsubscribeHandler) handle(page bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get(unsubscribeKeyArg)
		if key == "" {
			key = KeyRevisionDigest
		}
		userID, ok := VerifyFor(h.secret, key, r.URL.Query().Get("t"))
		if !ok || !unsubscribable(key) {
			httputil.WriteError(w, http.StatusBadRequest, "invalid unsubscribe link")
			return
		}
		if err := h.optOut(r.Context(), key, userID); err != nil {
			slog.ErrorContext(r.Context(), "notifications: unsubscribe failed", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "could not unsubscribe")
			return
		}
		if page {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = fmt.Fprint(w, unsubscribedHTML)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func (h *UnsubscribeHandler) optOut(ctx context.Context, key, userID string) error {
	_, err := h.pool.Exec(ctx,
		`INSERT INTO user_profiles (user_id, notifications)
		 SELECT id, jsonb_build_object($2::text, false) FROM users WHERE id = $1
		 ON CONFLICT (user_id) DO UPDATE
		 SET notifications = jsonb_set(coalesce(user_profiles.notifications,'{}'::jsonb), ARRAY[$2::text], 'false'::jsonb),
		     updated_at = now()`, userID, key)
	if err != nil {
		return fmt.Errorf("notifications: unsubscribe user %s (%s): %w", userID, key, err)
	}
	return nil
}
