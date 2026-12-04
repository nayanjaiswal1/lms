package mcpconnect

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

const (
	repeatWindow = 10 * time.Minute

	argsHashLen = 12

	callCodeOK         = "ok"
	callCodeScope      = "missing_scope"
	callCodePermission = "missing_permission"
	callCodeFeatureOff = "feature_disabled"
	callCodeConfirm    = "confirmation_required"
	callCodeToolError  = "tool_error"
)

func argsHash(args map[string]any) string {
	b, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:argsHashLen]
}

func callCode(err error) string {
	switch {
	case err == nil:
		return callCodeOK
	case errors.Is(err, errMissingScope):
		return callCodeScope
	case errors.Is(err, errMissingPermission), errors.Is(err, errNotOrgMember):
		return callCodePermission
	case errors.Is(err, errFeatureDisabled):
		return callCodeFeatureOff
	case errors.Is(err, errConfirmationRequired):
		return callCodeConfirm
	}
	return callCodeToolError
}

func (rt *Router) isRepeat(ctx context.Context, userID, tool, hash string) bool {
	if rt.limiter == nil {
		return false
	}
	allowed, _ := rt.limiter.Allow(ctx, "mcp:repeat:"+userID+":"+tool+":"+hash, 1, repeatWindow)
	return !allowed
}

func (rt *Router) logCall(ctx context.Context, id mcpIdentity, tool, hash string, start time.Time, err error) {
	level, status := slog.LevelInfo, "ok"
	if err != nil {
		level, status = slog.LevelWarn, "error"
	}
	slog.Log(ctx, level, "mcpconnect: tool call",
		"tool", tool, "user_id", id.UserID, "status", status, "code", callCode(err),
		"duration_ms", time.Since(start).Milliseconds(), "args_hash", hash,
		"repeat", rt.isRepeat(ctx, id.UserID, tool, hash))
}
