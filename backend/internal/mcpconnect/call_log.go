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
	// repeatWindow is how long an identical user+tool+args call counts as a repeat.
	repeatWindow = 10 * time.Minute
	// argsHashLen is the hex length kept of the sha256: enough to compare calls, too short to brute-force content.
	argsHashLen = 12

	callCodeOK         = "ok"
	callCodeScope      = "missing_scope"
	callCodePermission = "missing_permission"
	callCodeFeatureOff = "feature_disabled"
	callCodeConfirm    = "confirmation_required"
	callCodeToolError  = "tool_error"
)

// argsHash is a short sha256 of the arguments in canonical form. json.Marshal
// writes map keys sorted at every depth, so equal arguments hash equally
// regardless of the client's key order. Only the hash is ever logged.
func argsHash(args map[string]any) string {
	b, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:argsHashLen]
}

// callCode maps a tool error to a stable, content-free code for log queries.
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

// isRepeat reports whether this user already made the identical call within
// repeatWindow. Uses the shared Redis-backed limiter (one slot per window), so
// it holds across replicas; a nil limiter reports false.
// ponytail: a repeat is not recorded, so the window anchors on the first call, not the latest.
func (rt *Router) isRepeat(ctx context.Context, userID, tool, hash string) bool {
	if rt.limiter == nil {
		return false
	}
	allowed, _ := rt.limiter.Allow(ctx, "mcp:repeat:"+userID+":"+tool+":"+hash, 1, repeatWindow)
	return !allowed
}

// logCall emits the one structured line per tools/call: no arguments, no results, no tokens.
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
