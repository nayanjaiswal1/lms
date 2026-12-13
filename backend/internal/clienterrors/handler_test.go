package clienterrors

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/opsalert"
	"github.com/stretchr/testify/require"
)

func TestCleanStripsIdentifiers(t *testing.T) {
	rep, ok := Clean(Report{
		Message: "Failed for jane.doe@example.com token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9 at https://x.io/a?session=abc&u=1",
		Stack:   "at f (https://x.io/_next/chunk.js?v=9:1:2)\n" + strings.Repeat("x ", 5000),
		Route:   "/courses/0b9f5d3a-1111-4222-8333-444455556666/lessons/42?token=secret#h",
		Digest:  "1234567890",
		Release: "abc123",
	})
	require.True(t, ok)
	for _, bad := range []string{"jane.doe", "eyJ", "session=abc", "token=secret", "0b9f5d3a", "?v=9"} {
		require.NotContains(t, rep.Message+rep.Stack+rep.Route, bad)
	}
	require.Equal(t, "/courses/:id/lessons/:id", rep.Route)
	require.LessOrEqual(t, len([]rune(rep.Stack)), maxStack)
}

func TestCleanDescribesMinifiedReactErrors(t *testing.T) {
	rep, ok := Clean(Report{Message: "Minified React error #418; visit https://react.dev/errors/418?args[]=text&args[]= for the full message or use the non-minified dev environment for full errors and additional helpful warnings."})
	require.True(t, ok)
	require.Equal(t, "React error #418 (hydration mismatch: the server HTML did not match the first client render)", rep.Message)
}

func TestCleanRejectsBadInput(t *testing.T) {
	_, ok := Clean(Report{Message: "  "})
	require.False(t, ok)
	rep, _ := Clean(Report{Message: "boom", Digest: "x\ninjected line"})
	require.Empty(t, rep.Digest, "a digest that is not a plain id is dropped")
}

type fakeAlerter struct {
	rule  opsalert.Rule
	sent  []opsalert.Alert
	allow bool
}

func (f *fakeAlerter) Rule(context.Context, string) (opsalert.Rule, error) { return f.rule, nil }
func (f *fakeAlerter) NotifyPlatformAdmins(_ context.Context, a opsalert.Alert) error {
	f.sent = append(f.sent, a)
	return nil
}
func (f *fakeAlerter) Allow(context.Context, string, int, time.Duration) (bool, time.Duration) {
	return f.allow, 0
}

func submit(t *testing.T, f *fakeAlerter, body string) int {
	t.Helper()
	h := NewHandler(f, f)
	rec := httptest.NewRecorder()
	h.Submit(rec, httptest.NewRequest(http.MethodPost, "/api/client-errors", strings.NewReader(body)))
	return rec.Code
}

func TestSubmitAlerts(t *testing.T) {
	rule := opsalert.Rule{Enabled: true, Severity: opsalert.SeverityNormal, DedupeWindowMinutes: 30}
	body := `{"message":"boom","route":"/x","digest":"123"}`

	f := &fakeAlerter{rule: rule, allow: true}
	require.Equal(t, http.StatusNoContent, submit(t, f, body))
	require.Len(t, f.sent, 1)
	require.Equal(t, AlertType, f.sent[0].Type)

	f = &fakeAlerter{rule: rule, allow: false}
	require.Equal(t, http.StatusNoContent, submit(t, f, body))
	require.Empty(t, f.sent, "global alert cap suppresses the alert but still accepts the report")

	rule.Enabled = false
	f = &fakeAlerter{rule: rule, allow: true}
	require.Equal(t, http.StatusNoContent, submit(t, f, body))
	require.Empty(t, f.sent)

	require.Equal(t, http.StatusBadRequest, submit(t, &fakeAlerter{rule: rule, allow: true}, `{"message":""}`))
}
