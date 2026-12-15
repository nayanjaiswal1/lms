package geo

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCountryListIsComplete(t *testing.T) {
	if len(countries) != 249 {
		t.Fatalf("got %d ISO 3166-1 alpha-2 codes, want 249", len(countries))
	}
}

func TestNormalizeRules(t *testing.T) {
	got, err := NormalizeRules(Rules{Allowed: []string{" in", "US", "in"}, Blocked: []string{"ru"}})
	if err != nil || len(got.Allowed) != 2 || got.Allowed[0] != "IN" || got.Blocked[0] != "RU" {
		t.Fatalf("got %+v err=%v", got, err)
	}
	for _, bad := range []Rules{{Allowed: []string{"ZZ"}}, {Blocked: []string{"usa"}}, {Allowed: []string{"IN"}, Blocked: []string{"in"}}} {
		if _, err := NormalizeRules(bad); !errors.Is(err, ErrInvalidCode) {
			t.Errorf("%+v: err=%v, want ErrInvalidCode", bad, err)
		}
	}
}

func TestDecide(t *testing.T) {
	allow := Rules{Allowed: []string{"IN", "US"}}
	block := Rules{Blocked: []string{"RU"}}
	cases := []struct {
		name    string
		rules   Rules
		country string
		closed  bool
		want    error
	}{
		{"no rules, unknown, closed", Rules{}, "", true, nil},
		{"allow list hit", allow, "IN", true, nil},
		{"allow list miss", allow, "DE", true, ErrNotAllowed},
		{"block list hit", block, "RU", true, ErrBlocked},
		{"block list miss", block, "DE", true, nil},
		{"unknown closed", block, "", true, ErrUnknownCountry},
		{"unknown open", allow, "", false, nil},
	}
	for _, tc := range cases {
		if err := Decide(tc.rules, tc.country, tc.closed); !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
			t.Errorf("%s: err=%v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestMiddlewareTrustsHeaderOnlyFromProxies(t *testing.T) {
	mw, err := Middleware("CF-IPCountry", []string{"10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}
	var seen string
	h := mw(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = Country(r.Context()) }))
	for _, tc := range []struct{ peer, value, want string }{
		{"10.1.2.3:5000", "in", "IN"},
		{"203.0.113.9:5000", "IN", ""},
		{"10.1.2.3:5000", "XX", ""},
		{"10.1.2.3:5000", "T1", ""},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tc.peer
		req.Header.Set("CF-IPCountry", tc.value)
		h.ServeHTTP(httptest.NewRecorder(), req)
		if seen != tc.want {
			t.Errorf("peer %s value %q: country=%q, want %q", tc.peer, tc.value, seen, tc.want)
		}
	}
}
