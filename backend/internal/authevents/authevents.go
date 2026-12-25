package authevents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	Login                  = "login"
	LoginFailed            = "login_failed"
	PasswordReset          = "password_reset"
	PasswordChanged        = "password_changed"
	PasskeyAdded           = "passkey_added"
	PasskeyRemoved         = "passkey_removed"
	LogoutAll              = "logout_all"
	SessionRevoked         = "session_revoked"
	SessionEvicted         = "session_evicted"
	MCPConnected           = "mcp_connected"
	MCPRevoked             = "mcp_revoked"
	DataExport             = "data_export"
	AccountDeletion        = "account_deletion"
	MFAEnabled             = "mfa_enabled"
	MFADisabled            = "mfa_disabled"
	MFAVerified            = "mfa_verified"
	PasskeyCloneWarning    = "passkey_clone_warning"
	MFAFailed              = "mfa_failed"
	MFARecoveryUsed        = "mfa_recovery_used"
	MFARecoveryRegenerated = "mfa_recovery_regenerated"
	AccountLinked          = "account_linked"
	AccountSwitched        = "account_switched"
	AccountUnlinked        = "account_unlinked"
	SSOLogin               = "sso_login"
	SSOCreated             = "sso_jit_create"
	SSOLinked              = "sso_link"
	SSORejected            = "sso_reject"
	emitWriteTimeout       = 5 * time.Second
)

func TruncateIP(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return host
	}
	if v4 := ip.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.%d", v4[0], v4[1], v4[2])
	}
	return ip.Mask(net.CIDRMask(48, 128)).String()
}

func UAHash(userAgent string) string {
	sum := sha256.Sum256([]byte(userAgent))
	return hex.EncodeToString(sum[:8])
}

func Emit(ctx context.Context, pool *pgxpool.Pool, r *http.Request, userID, event string) {
	var uid any
	if userID != "" {
		uid = userID
	}
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), emitWriteTimeout)
	defer cancel()
	if _, err := pool.Exec(wctx,
		`INSERT INTO auth_events (user_id, event, ip, ua_hash) VALUES ($1, $2, $3, $4)`,
		uid, event, TruncateIP(r.RemoteAddr), UAHash(r.Header.Get("User-Agent")),
	); err != nil {
		slog.ErrorContext(ctx, "authevents: write failed", "event", event, "user_id", userID, "error", err)
	}
}
