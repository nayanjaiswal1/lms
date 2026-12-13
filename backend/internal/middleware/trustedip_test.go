package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustedClientIPHeader(t *testing.T) {
	cases := []struct {
		name, header, peer, value, want string
	}{
		{"trusted proxy forwards the edge's client ip", "CF-Connecting-IP", "10.42.0.7:51000", "203.0.113.9", "203.0.113.9"},
		{"untrusted peer cannot spoof", "CF-Connecting-IP", "198.51.100.4:51000", "203.0.113.9", "198.51.100.4:51000"},
		{"garbage value ignored", "CF-Connecting-IP", "10.42.0.7:51000", "203.0.113.9, 10.0.0.1", "10.42.0.7:51000"},
		{"unset header name leaves the request alone", "", "10.42.0.7:51000", "203.0.113.9", "10.42.0.7:51000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mw, err := TrustedClientIPHeader(tc.header, []string{"10.0.0.0/8"})
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			var got string
			h := mw(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("CF-Connecting-IP", tc.value)
			h.ServeHTTP(httptest.NewRecorder(), req)
			if got != tc.want {
				t.Fatalf("RemoteAddr = %q, want %q", got, tc.want)
			}
		})
	}
}
