package mcpconnect

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/mindforge/backend/internal/authevents"
)

func (rt *Router) HandleToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Malformed form body.")
		return
	}
	if !rt.validResource(r.FormValue("resource")) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_target", "resource must be "+rt.canonicalResource()+".")
		return
	}

	switch r.FormValue("grant_type") {
	case "authorization_code":
		rt.exchangeAuthorizationCode(w, r)
	case "refresh_token":
		rt.exchangeRefreshToken(w, r)
	default:
		writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "Only authorization_code and refresh_token are supported.")
	}
}

func (rt *Router) exchangeAuthorizationCode(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")
	if code == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "code is required.")
		return
	}

	ac, err := rt.repo.ConsumeAuthCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, ErrExpired) || errors.Is(err, ErrInvalidGrant) {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Authorization code is invalid or expired.")
			return
		}
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "Token exchange failed.")
		return
	}

	if r.FormValue("client_id") != ac.ClientID {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "client_id does not match the authorization request.")
		return
	}
	if r.FormValue("redirect_uri") != ac.RedirectURI {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "redirect_uri does not match the authorization request.")
		return
	}
	if !verifyPKCE(r.FormValue("code_verifier"), ac.CodeChallenge) {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "code_verifier does not match code_challenge.")
		return
	}

	rt.issueTokens(w, r, ac.OrgID, ac.UserID, ac.ClientID, ac.Scopes, "", "")
}

func (rt *Router) exchangeRefreshToken(w http.ResponseWriter, r *http.Request) {
	raw := r.FormValue("refresh_token")
	if raw == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "refresh_token is required.")
		return
	}

	hash := authtoken.Hash(raw)
	conn, err := rt.repo.GetConnectionByRefreshHash(r.Context(), hash)
	if err != nil {
		if revoked, rerr := rt.repo.RevokeOnRefreshReuse(r.Context(), hash); rerr != nil {
			slog.ErrorContext(r.Context(), "mcpconnect: refresh reuse check failed", "err", rerr)
		} else if revoked {
			slog.WarnContext(r.Context(), "mcpconnect: rotated refresh token reused; connection revoked")
		}
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Refresh token is invalid, expired, or revoked.")
		return
	}
	if clientID := r.FormValue("client_id"); clientID != "" && clientID != conn.ClientID {
		writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "client_id does not match this refresh token.")
		return
	}

	rt.issueTokens(w, r, conn.OrgID, conn.UserID, conn.ClientID, conn.Scopes, conn.ID, hash)
}

func (rt *Router) issueTokens(w http.ResponseWriter, r *http.Request, orgID, userID, clientID string, scopes []string, existingConnectionID, oldRefreshHash string) {
	rawAccess, accessHash := authtoken.New()
	rawRefresh, refreshHash := authtoken.New()

	var connectionID string
	if existingConnectionID != "" {
		if err := rt.repo.RotateRefreshToken(r.Context(), existingConnectionID, oldRefreshHash, refreshHash, time.Now().Add(refreshTokenTTL)); err != nil {
			if errors.Is(err, ErrInvalidGrant) {
				writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Refresh token is invalid, expired, or revoked.")
				return
			}
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Token issuance failed.")
			return
		}
		connectionID = existingConnectionID
	} else {
		var err error
		connectionID, err = rt.repo.UpsertConnection(r.Context(), orgID, userID, clientID, scopes, refreshHash, time.Now().Add(refreshTokenTTL))
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Token issuance failed.")
			return
		}
	}

	if err := rt.repo.InsertAccessToken(r.Context(), connectionID, accessHash, time.Now().Add(accessTokenTTL)); err != nil {
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "Token issuance failed.")
		return
	}

	if existingConnectionID == "" {
		authevents.Emit(r.Context(), rt.pool, r, userID, authevents.MCPConnected)
	}

	writeSpecJSON(w, http.StatusOK, map[string]any{
		"access_token":  rawAccess,
		"token_type":    "Bearer",
		"expires_in":    int(accessTokenTTL.Seconds()),
		"refresh_token": rawRefresh,
		"scope":         strings.Join(scopes, " "),
	})
}

func (rt *Router) HandleRevoke(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Malformed form body.")
		return
	}
	raw := r.FormValue("token")
	if raw == "" {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "token is required.")
		return
	}
	if err := rt.repo.RevokeByTokenHash(r.Context(), authtoken.Hash(raw)); err != nil {
		slog.ErrorContext(r.Context(), "mcpconnect: revoke token", "err", err)
		writeOAuthError(w, http.StatusInternalServerError, "server_error", "Revocation failed.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
}
