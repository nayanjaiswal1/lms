package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
)

// sessionResponse is one signed-in device. ID is the refresh-token family_id:
// it is stable across rotations, which is what makes it addressable.
type sessionResponse struct {
	ID           string    `json:"id"`
	DeviceHint   *string   `json:"device_hint"`
	IP           *string   `json:"ip"`
	StartedAt    time.Time `json:"started_at"`
	LastActiveAt time.Time `json:"last_active_at"`
	Current      bool      `json:"current"`
}

// currentFamilyID returns the family of the request's refresh cookie, or ""
// when the cookie is absent or unknown.
func (h *Handler) currentFamilyID(r *http.Request) string {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		return ""
	}
	var familyID string
	if err := h.pool.QueryRow(r.Context(),
		`SELECT family_id::text FROM refresh_tokens WHERE token_hash = $1`,
		authtoken.Hash(cookie.Value),
	).Scan(&familyID); err != nil {
		return ""
	}
	return familyID
}

// HandleSessionsList lists the caller's live sessions, newest activity first.
// A family is live while its latest token is unrevoked and unexpired; each
// rotation revokes the previous token, so that row's created_at is the last
// refresh.
func (h *Handler) HandleSessionsList(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}

	rows, err := h.pool.Query(r.Context(),
		`SELECT t.family_id::text, t.device_hint, t.ip, t.created_at,
		        (SELECT MIN(f.created_at) FROM refresh_tokens f WHERE f.family_id = t.family_id)
		 FROM refresh_tokens t
		 WHERE t.user_id = $1 AND t.revoked_at IS NULL AND t.expires_at > now()
		 ORDER BY t.created_at DESC`,
		claims.UserID,
	)
	if err != nil {
		slog.Error("auth: sessions list", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load sessions.")
		return
	}
	defer rows.Close()

	current := h.currentFamilyID(r)
	sessions := []sessionResponse{}
	for rows.Next() {
		var s sessionResponse
		if err := rows.Scan(&s.ID, &s.DeviceHint, &s.IP, &s.LastActiveAt, &s.StartedAt); err != nil {
			slog.Error("auth: sessions scan", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load sessions.")
			return
		}
		s.Current = s.ID == current
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		slog.Error("auth: sessions rows", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load sessions.")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

// endSession revokes one session family and drops its account-chooser entry,
// then ends its access tokens. It reports false when the user has no live
// session by that id. Every single-session sign-out goes through it.
func (h *Handler) endSession(ctx context.Context, userID, familyID string) (bool, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("end session: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	revoked, err := session.RevokeFamilies(ctx, tx, userID, []string{familyID})
	if err != nil {
		return false, fmt.Errorf("end session: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM device_accounts WHERE family_id = $1 AND user_id = $2`, familyID, userID,
	); err != nil {
		return false, fmt.Errorf("end session: unlink: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("end session: commit: %w", err)
	}
	h.cache.EndFamilies(ctx, revoked...)
	return len(revoked) > 0, nil
}

// endSessionOfToken signs out the whole session a refresh token belongs to. The
// token may already be rotated (a stale cookie, or a refresh racing the
// logout), so revoking only its own row could leave the session alive.
func (h *Handler) endSessionOfToken(ctx context.Context, tokenHash string) error {
	var userID, familyID string
	err := h.pool.QueryRow(ctx,
		`SELECT user_id::text, family_id::text FROM refresh_tokens WHERE token_hash = $1`, tokenHash,
	).Scan(&userID, &familyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find session: %w", err)
	}
	_, err = h.endSession(ctx, userID, familyID)
	return err
}

// HandleSessionRevoke signs out one device: it can no longer refresh, and its
// access tokens are refused from the next request. Revoking the caller's own
// session behaves like logout.
func (h *Handler) HandleSessionRevoke(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}

	familyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Session not found.")
		return
	}

	isCurrent := h.currentFamilyID(r) == familyID.String()

	revoked, err := h.endSession(r.Context(), claims.UserID, familyID.String())
	if err != nil {
		slog.Error("auth: session revoke", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not revoke session.")
		return
	}
	if !revoked {
		httputil.WriteError(w, http.StatusNotFound, "Session not found.")
		return
	}

	authevents.Emit(r.Context(), h.pool, r, claims.UserID, authevents.SessionRevoked)

	if isCurrent {
		h.blockCurrentAccessToken(r, claims)
		clearCookies(w, h.cfg)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked_current": isCurrent})
}

// blockCurrentAccessToken blocklists the caller's access-token JTI, the same
// way HandleLogout does, so signing out the current device is immediate.
func (h *Handler) blockCurrentAccessToken(r *http.Request, claims *Claims) {
	if err := h.cache.RevokeJTI(r.Context(), claims.ID, claims.UserID, claims.ExpiresAt.Time, "session_revoked"); err != nil {
		slog.Error("auth: session revoke blocklist jti", "error", err)
	}
}
