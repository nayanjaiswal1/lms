package assessment

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The bodies are what Piston returns: a timeout and a crash both fail without a clean exit,
// and only its status field tells them apart.
func TestPistonStatusMapping(t *testing.T) {
	cases := map[string]struct{ run, want string }{
		"timeout": {`{"signal":"SIGKILL","code":null,"status":"TO"}`, "tle"},
		"killed":  {`{"signal":"SIGKILL","code":null,"status":"SG"}`, "runtime_error"},
		"crash":   {`{"signal":null,"code":1,"status":"RE"}`, "runtime_error"},
		"wrong":   {`{"signal":null,"code":0,"stdout":"2\\n"}`, "wrong_answer"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"run":` + tc.run + `}`))
			}))
			defer srv.Close()
			exec := &pistonExecutor{baseURL: srv.URL, client: srv.Client()}
			res, err := exec.Run(context.Background(), "python", "x", CodingContent{TestCases: []TestCase{{ID: "a", Expected: "1"}}})
			if err != nil {
				t.Fatal(err)
			}
			if got := res.Cases[0].Status; got != tc.want {
				t.Fatalf("status = %q, want %q", got, tc.want)
			}
		})
	}
}
