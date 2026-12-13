package mcpconnect

import (
	"errors"
	"fmt"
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
	}
	for _, tc := range cases {
		if got := clientErrorText(tc.err); got != tc.want {
			t.Errorf("clientErrorText(%q) = %q, want %q", tc.err, got, tc.want)
		}
	}
}
