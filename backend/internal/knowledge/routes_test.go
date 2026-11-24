package knowledge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// A key is percent-encoded once by the client and decoded once here: "%" and
// "/" inside a key must survive.
func TestConceptKeyDecodesOnce(t *testing.T) {
	for path, want := range map[string]string{
		"/c/100%25%20coverage":      "100% coverage",
		"/c/go%2Fchannels%2Fselect": "go/channels/select",
		"/c/plain":                  "plain",
	} {
		var got string
		r := chi.NewRouter()
		r.Get("/c/{key}", func(w http.ResponseWriter, r *http.Request) {
			got, _ = conceptKey(w, r)
		})
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		if got != want {
			t.Errorf("%s: key = %q, want %q", path, got, want)
		}
	}
}
