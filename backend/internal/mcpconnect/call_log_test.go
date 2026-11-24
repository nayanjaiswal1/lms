package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/ratelimit"
)

func TestArgsHashIgnoresKeyOrderAndHidesContent(t *testing.T) {
	a := map[string]any{"b": []any{map[string]any{"y": 1, "x": 2}}, "a": "secret-text"}
	b := map[string]any{"a": "secret-text", "b": []any{map[string]any{"x": 2, "y": 1}}}
	if argsHash(a) != argsHash(b) {
		t.Fatal("hash must not depend on key order")
	}
	if argsHash(a) == argsHash(map[string]any{"a": "other"}) {
		t.Fatal("different args must hash differently")
	}
	if got := argsHash(nil); len(got) != argsHashLen {
		t.Fatalf("hash length = %d, want %d", len(got), argsHashLen)
	}
}

func TestCallCode(t *testing.T) {
	if callCode(nil) != callCodeOK || callCode(fmt.Errorf("w: %w", errMissingScope)) != callCodeScope ||
		callCode(errors.New("boom")) != callCodeToolError {
		t.Fatal("unexpected code mapping")
	}
}

func TestIsRepeat(t *testing.T) {
	// Unreachable Redis makes the limiter use its in-process fallback.
	rt := &Router{limiter: ratelimit.New(redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1}))}
	ctx := context.Background()
	if rt.isRepeat(ctx, "u1", "t", "h") {
		t.Fatal("first call is not a repeat")
	}
	if !rt.isRepeat(ctx, "u1", "t", "h") {
		t.Fatal("identical second call is a repeat")
	}
	if rt.isRepeat(ctx, "u2", "t", "h") || rt.isRepeat(ctx, "u1", "t", "h2") {
		t.Fatal("other user or args is not a repeat")
	}
	if (&Router{}).isRepeat(ctx, "u1", "t", "h") {
		t.Fatal("nil limiter never reports repeat")
	}
}
