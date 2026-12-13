package mcpconnect

import (
	"errors"
	"fmt"
	"os/exec"
	"path"
	"strings"
	"testing"
)

func TestClientErrorTextHidesInternalPrefixes(t *testing.T) {
	notFound := errors.New("qbank: not found")
	cases := []struct {
		err  error
		want string
	}{
		{fmt.Errorf("mcpconnect.callTool: %w", notFound), "not_found: nothing matches the id or slug you sent."},
		{fmt.Errorf("no path with slug %q: %w", "x", errors.New("paths: not found")), `no path with slug "x": not found`},
		{fmt.Errorf("mcpconnect.callTool: %w", errors.New("knowledge: invalid: level must be 0-4")), "level must be 0-4"},
		{errors.New("send 1 to 50 ops"), "send 1 to 50 ops"},
		{fmt.Errorf("knowledge.Apply: %w", errors.New("note: body is empty")), "note: body is empty"},
	}
	for _, tc := range cases {
		if got := clientErrorText(tc.err); got != tc.want {
			t.Errorf("clientErrorText(%q) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestClientErrorTextKnowsEveryInternalPackage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skipf("go list: %v", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		_, rest, ok := strings.Cut(line, "mindforge/backend/internal/")
		if !ok {
			continue
		}
		name := path.Base(rest)
		if !internalPrefixes[name] {
			t.Errorf("internal package %s can wrap errors that reach MCP clients; add it to internalPrefixes", name)
		}
	}
}
