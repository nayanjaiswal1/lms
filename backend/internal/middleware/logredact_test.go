package middleware

import "testing"

func TestRedactedURI(t *testing.T) {
	cases := map[string]string{
		"/api/p/abc/result/SECRET":                  "/api/p/abc/result/REDACTED",
		"/api/p/abc/submit/SECRET":                  "/api/p/abc/submit/REDACTED",
		"/api/calendar/invites/SECRET/accept":       "/api/calendar/invites/REDACTED/accept",
		"/api/calendar/events.ics?token=SECRET&a=1": "/api/calendar/events.ics?a=1&token=REDACTED",
		"/api/p/abc":              "/api/p/abc",
		"/preview/x?t=SECRET&a=1": "/preview/REDACTED?a=1&t=REDACTED",

		"/api/invitations/preview/SECRET":          "/api/invitations/preview/REDACTED",
		"/api/public/workspaces/SECRET":            "/api/public/workspaces/REDACTED",
		"/api/auth/google/callback?code=C&state=S": "/api/auth/google/callback?code=REDACTED&state=REDACTED",
		"/api/gitlab/callback?code=C&state=S&x=1":  "/api/gitlab/callback?code=REDACTED&state=REDACTED&x=1",
	}
	for in, want := range cases {
		if got := RedactedURI(in); got != want {
			t.Errorf("RedactedURI(%q) = %q, want %q", in, got, want)
		}
	}
}
