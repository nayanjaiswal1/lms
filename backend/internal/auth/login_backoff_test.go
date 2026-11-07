package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLoginLockWindow(t *testing.T) {
	base := time.Minute
	cases := []struct {
		failures int
		want     time.Duration
	}{
		{1, base}, {10, base}, {11, 2 * base}, {12, 4 * base}, {100, maxLoginBackoff},
	}
	for _, c := range cases {
		if got := loginLockWindow(base, c.failures, 10); got != c.want {
			t.Errorf("failures=%d: got %v want %v", c.failures, got, c.want)
		}
	}
}

func TestLoginDelayFor(t *testing.T) {
	max := 10
	threshold := max * emailDelayFactor
	cases := []struct {
		failures int
		want     time.Duration
	}{
		{0, 0}, {threshold, 0}, {threshold + 1, emailDelayStep}, {threshold + 4, 4 * emailDelayStep}, {threshold + 1000, emailDelayMax},
	}
	for _, c := range cases {
		if got := loginDelayFor(c.failures, max); got != c.want {
			t.Errorf("failures=%d: got %v want %v", c.failures, got, c.want)
		}
	}
}

func TestLoginRejectsOversizedCredentialsBeforeAnyWork(t *testing.T) {
	// A zero Handler has no pool or Redis: reaching either would panic, so a
	// clean 401 proves the length check runs first.
	h := &Handler{}
	for name, body := range map[string]string{
		"email":    `{"email":"` + strings.Repeat("a", MaxEmailLen) + `@x.io","password":"p"}`,
		"password": `{"email":"a@x.io","password":"` + strings.Repeat("p", MaxPasswordLen+1) + `"}`,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
		h.HandleLogin(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", name, rec.Code)
		}
	}
}
