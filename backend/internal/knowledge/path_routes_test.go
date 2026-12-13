package knowledge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestPathTopicRoutesCoexistWithPathRoutes(t *testing.T) {
	var got string
	r := chi.NewRouter()
	r.Get("/api/paths/{id}/daily-log", func(w http.ResponseWriter, r *http.Request) { got = "log:" + chi.URLParam(r, "id") })
	r.Get("/api/paths/{pid}/topics/{key}", func(w http.ResponseWriter, r *http.Request) {
		got = "topic:" + chi.URLParam(r, "pid") + "/" + chi.URLParam(r, "key")
	})
	for path, want := range map[string]string{"/api/paths/p1/daily-log": "log:p1", "/api/paths/p1/topics/go-maps": "topic:p1/go-maps"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		if got != want {
			t.Fatalf("%s: got %q want %q", path, got, want)
		}
	}
}
