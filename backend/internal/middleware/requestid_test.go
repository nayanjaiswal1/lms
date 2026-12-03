package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/require"
)

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = chimw.GetReqID(r.Context()) }))

	cases := map[string]struct{ in, want string }{
		"keeps a well-formed id": {in: "abc-123.X_y", want: "abc-123.X_y"},
		"replaces log injection": {in: "a\nb forged", want: ""},
		"replaces oversize id":   {in: string(make([]byte, 65)), want: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(RequestIDHeader, c.in)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			got := rec.Header().Get(RequestIDHeader)
			require.NotEmpty(t, got)
			require.Equal(t, got, seen)
			if c.want != "" {
				require.Equal(t, c.want, got)
			} else {
				require.NotEqual(t, c.in, got)
			}
		})
	}
}
