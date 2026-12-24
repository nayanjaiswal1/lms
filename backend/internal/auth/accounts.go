package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/authevents"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	deviceCookie = "device_id"

	MaxDeviceAccounts = 5

	deviceCookieTTL = 400 * 24 * time.Hour

	authMethodSwitch = "account_switch"
)

const liveFamilySQL = `EXISTS (SELECT 1 FROM refresh_tokens t
	WHERE t.family_id = da.family_id AND t.user_id = da.user_id
	  AND t.revoked_at IS NULL AND t.expires_at > now())`

type deviceAccount struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar_url"`
	Current   bool    `json:"current"`
}

func requestDeviceHash(r *http.Request) string {
	c, err := r.Cookie(deviceCookie)
	if err != nil || c.Value == "" {
		return ""
	}
	return authtoken.Hash(c.Value)
}

func (h *Handler) ensureDevice(w http.ResponseWriter, r *http.Request) (string, error) {
	if hash := requestDeviceHash(r); hash != "" {
		return hash, nil
	}
	raw := authtoken.RandomHex(32)
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookie,
		Value:    raw,
		Path:     "/",
		MaxAge:   int(deviceCookieTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.cfg.IsProd(),
	})
	return authtoken.Hash(raw), nil
}

func (h *Handler) clearDeviceCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     deviceCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   h.cfg.IsProd(),
	})
}

func (h *Handler) linkDevice(ctx context.Context, deviceHash, userID, familyID string) (bool, error) {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("link device: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var inserted bool
	if err := tx.QueryRow(ctx,
		`INSERT INTO device_accounts (device_hash, user_id, family_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (device_hash, user_id)
		 DO UPDATE SET family_id = EXCLUDED.family_id, last_used_at = now()
		 RETURNING (xmax = 0)`,
		deviceHash, userID, familyID,
	).Scan(&inserted); err != nil {
		return false, fmt.Errorf("link device: upsert: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM device_accounts
		 WHERE device_hash = $1 AND user_id IN (
		   SELECT user_id FROM device_accounts WHERE device_hash = $1
		   ORDER BY last_used_at DESC, created_at DESC OFFSET $2)`,
		deviceHash, MaxDeviceAccounts,
	); err != nil {
		return false, fmt.Errorf("link device: evict: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("link device: commit: %w", err)
	}
	return inserted, nil
}

func (h *Handler) linkAccountToDevice(w http.ResponseWriter, r *http.Request, userID, familyID string) {
	ctx := r.Context()
	deviceHash, err := h.ensureDevice(w, r)
	if err != nil {
		slog.Error("auth: link account: device", "error", err)
		return
	}

	adopted := false
	if c, cerr := r.Cookie("refresh_token"); cerr == nil {
		var prevUser, prevFamily string
		if qerr := h.pool.QueryRow(ctx,
			`SELECT user_id::text, family_id::text FROM refresh_tokens
			 WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()`,
			authtoken.Hash(c.Value),
		).Scan(&prevUser, &prevFamily); qerr == nil && prevUser != userID {
			if _, lerr := h.linkDevice(ctx, deviceHash, prevUser, prevFamily); lerr != nil {
				slog.Error("auth: link account: adopt previous", "error", lerr)
			} else {
				adopted = true
			}
		} else if qerr != nil && !errors.Is(qerr, pgx.ErrNoRows) {
			slog.Error("auth: link account: previous session", "error", qerr)
		}
	}

	inserted, err := h.linkDevice(ctx, deviceHash, userID, familyID)
	if err != nil {
		slog.Error("auth: link account", "error", err)
		return
	}
	if inserted && adopted {
		authevents.Emit(ctx, h.pool, r, userID, authevents.AccountLinked)
	}
}

func (h *Handler) listDeviceAccounts(ctx context.Context, deviceHash, currentID string) ([]deviceAccount, error) {
	rows, err := h.pool.Query(ctx,
		`SELECT u.id::text, u.name, u.email, u.avatar_url
		 FROM device_accounts da
		 JOIN users u ON u.id = da.user_id
		 WHERE da.device_hash = $1 AND u.status = $2 AND `+liveFamilySQL+`
		 ORDER BY da.last_used_at DESC`,
		deviceHash, StatusActive,
	)
	if err != nil {
		return nil, fmt.Errorf("list device accounts: %w", err)
	}
	defer rows.Close()
	accounts := []deviceAccount{}
	for rows.Next() {
		var a deviceAccount
		if err := rows.Scan(&a.ID, &a.Name, &a.Email, &a.AvatarURL); err != nil {
			return nil, fmt.Errorf("list device accounts: scan: %w", err)
		}
		a.Current = a.ID == currentID
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (h *Handler) HandleAccountsList(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}
	accounts, err := h.listDeviceAccounts(r.Context(), requestDeviceHash(r), claims.UserID)
	if err != nil {
		slog.Error("auth: accounts list", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load accounts.")
		return
	}
	hasSelf := false
	for _, a := range accounts {
		hasSelf = hasSelf || a.Current
	}
	if !hasSelf {
		self := deviceAccount{ID: claims.UserID, Current: true}
		if err := h.pool.QueryRow(r.Context(),
			`SELECT name, email, avatar_url FROM users WHERE id = $1`, claims.UserID,
		).Scan(&self.Name, &self.Email, &self.AvatarURL); err != nil {
			slog.Error("auth: accounts list self", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load accounts.")
			return
		}
		accounts = append([]deviceAccount{self}, accounts...)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"accounts": accounts,
		"can_add":  len(accounts) < MaxDeviceAccounts,
	})
}

func (h *Handler) HandleDeviceAccounts(w http.ResponseWriter, r *http.Request) {
	hash := requestDeviceHash(r)
	accounts := []deviceAccount{}
	if hash != "" {
		current := ""
		if claims, ok := GetClaims(r.Context()); ok {
			current = claims.UserID
		}
		var err error
		if accounts, err = h.listDeviceAccounts(r.Context(), hash, current); err != nil {
			slog.Error("auth: device accounts", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Could not load accounts.")
			return
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"accounts": accounts})
}

type switchAccountRequest struct {
	UserID string `json:"user_id"`
}

func (h *Handler) rotateIntoFamily(ctx context.Context, familyID, userID, refreshHash string) (bool, error) {
	for range 2 {
		tag, err := h.pool.Exec(ctx,
			`WITH retired AS (
			   UPDATE refresh_tokens SET rotated_at = now(), revoked_at = now()
			   WHERE family_id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > now()
			   RETURNING device_hint, ip, created_at
			 )
			 INSERT INTO refresh_tokens (user_id, token_hash, expires_at, family_id, device_hint, ip)
			 SELECT $2, $3, $4, $1, device_hint, ip FROM retired ORDER BY created_at DESC LIMIT 1`,
			familyID, userID, refreshHash, time.Now().Add(h.cfg.RefreshTokenTTL),
		)
		if err != nil {
			return false, fmt.Errorf("rotate into family: %w", err)
		}
		if tag.RowsAffected() > 0 {
			return true, nil
		}
	}
	return false, nil
}

func (h *Handler) HandleAccountSwitch(w http.ResponseWriter, r *http.Request) {
	_, ok := RequireClaims(w, r)
	if !ok {
		return
	}
	var req switchAccountRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	target, err := uuid.Parse(req.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid account.")
		return
	}
	notFound := func() {
		httputil.WriteError(w, http.StatusNotFound, "That account is no longer signed in on this browser. Sign in again to add it.")
	}
	deviceHash := requestDeviceHash(r)
	if deviceHash == "" {
		notFound()
		return
	}

	var familyID, status string
	var sessionVersion int
	err = h.pool.QueryRow(r.Context(),
		`SELECT da.family_id::text, u.status, u.session_version
		 FROM device_accounts da JOIN users u ON u.id = da.user_id
		 WHERE da.device_hash = $1 AND da.user_id = $2`,
		deviceHash, target,
	).Scan(&familyID, &status, &sessionVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound()
		return
	}
	if err != nil {
		slog.Error("auth: account switch lookup", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	if msg := accountLockedMessage(status); msg != "" {
		httputil.WriteError(w, http.StatusForbidden, msg)
		return
	}

	rawRefresh, refreshHash := authtoken.New()
	live, err := h.rotateIntoFamily(r.Context(), familyID, target.String(), refreshHash)
	if err != nil {
		slog.Error("auth: account switch mint", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	if !live {
		notFound()
		return
	}

	if err := h.setSessionCookies(w, r.Context(), req.UserID, familyID, sessionVersion, authMethodSwitch, rawRefresh); err != nil {
		slog.Error("auth: account switch cookies", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	if _, err := h.pool.Exec(r.Context(),
		`UPDATE device_accounts SET last_used_at = now() WHERE device_hash = $1 AND user_id = $2`,
		deviceHash, target,
	); err != nil {
		slog.Error("auth: account switch touch", "error", err)
	}
	authevents.Emit(r.Context(), h.pool, r, req.UserID, authevents.AccountSwitched)

	orgs, err := h.queryUserOrgs(r.Context(), req.UserID)
	if err != nil {
		slog.Error("auth: account switch orgs", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	onboarding, err := h.checkOnboardingCompleted(r.Context(), req.UserID)
	if err != nil {
		slog.Error("auth: account switch onboarding", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	var u userResponse
	u.ID = req.UserID
	if err := h.pool.QueryRow(r.Context(),
		`SELECT name, email, avatar_url FROM users WHERE id = $1`, req.UserID,
	).Scan(&u.Name, &u.Email, &u.AvatarURL); err != nil {
		slog.Error("auth: account switch user", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not switch account.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sessionBody{User: u, Orgs: orgs, OnboardingCompleted: onboarding})
}

func (h *Handler) HandleAccountRemove(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}
	target, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Account not found.")
		return
	}
	deviceHash := requestDeviceHash(r)
	var familyID string
	if deviceHash != "" {
		err = h.pool.QueryRow(r.Context(),
			`DELETE FROM device_accounts WHERE device_hash = $1 AND user_id = $2 RETURNING family_id::text`,
			deviceHash, target,
		).Scan(&familyID)
	} else {
		err = pgx.ErrNoRows
	}
	if errors.Is(err, pgx.ErrNoRows) {
		httputil.WriteError(w, http.StatusNotFound, "Account not found.")
		return
	}
	if err != nil {
		slog.Error("auth: account remove", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not remove account.")
		return
	}
	if _, err := h.endSession(r.Context(), target.String(), familyID); err != nil {
		slog.Error("auth: account remove revoke", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not remove account.")
		return
	}
	authevents.Emit(r.Context(), h.pool, r, target.String(), authevents.AccountUnlinked)

	isCurrent := target.String() == claims.UserID
	if isCurrent {
		h.blockCurrentAccessToken(r, claims)
		clearCookies(w, h.cfg)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"removed_current": isCurrent})
}

func (h *Handler) HandleAccountsSignOutAll(w http.ResponseWriter, r *http.Request) {
	claims, ok := RequireClaims(w, r)
	if !ok {
		return
	}
	deviceHash := requestDeviceHash(r)
	current := h.currentFamilyID(r)

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		slog.Error("auth: sign out all begin", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
		return
	}
	defer tx.Rollback(r.Context()) //nolint:errcheck // no-op after commit

	rows, err := tx.Query(r.Context(),
		`DELETE FROM device_accounts WHERE device_hash = $1 RETURNING user_id::text, family_id::text`,
		deviceHash,
	)
	if err != nil {
		slog.Error("auth: sign out all unlink", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
		return
	}
	linked := map[string]string{}
	for rows.Next() {
		var uid, fid string
		if err := rows.Scan(&uid, &fid); err != nil {
			rows.Close()
			slog.Error("auth: sign out all scan", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
			return
		}
		linked[uid] = fid
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		slog.Error("auth: sign out all rows", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
		return
	}
	if current != "" {
		linked[claims.UserID] = current
	}
	var ended []string

	for _, uid := range slices.Sorted(maps.Keys(linked)) {
		revoked, err := session.RevokeFamilies(r.Context(), tx, uid, []string{linked[uid]})
		if err != nil {
			slog.Error("auth: sign out all revoke", "error", err)
			httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
			return
		}
		ended = append(ended, revoked...)
	}
	if err := tx.Commit(r.Context()); err != nil {
		slog.Error("auth: sign out all commit", "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not sign out.")
		return
	}
	h.cache.EndFamilies(r.Context(), ended...)
	for uid := range linked {
		authevents.Emit(r.Context(), h.pool, r, uid, authevents.AccountUnlinked)
	}
	h.blockCurrentAccessToken(r, claims)
	clearCookies(w, h.cfg)
	h.clearDeviceCookie(w)
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Signed out of all accounts."})
}
