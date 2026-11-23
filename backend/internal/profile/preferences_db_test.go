package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

// The Preferences page saves partial batches with PATCH /api/profile/me: what it
// sends must come back from GET, and a later partial batch must not touch the rest.
func TestPreferencesPatchRoundTrip(t *testing.T) {
	pool := testdb.New(t)
	h := newHandler(NewService(NewRepo(pool), nil, nil, certificates.NewRepo(pool), nil), pool)
	var userID string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ('prefs@`+testdomain.Domain+`', 'Prefs') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	do := func(handler http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/profile/me", bytes.NewBufferString(body))
		r = r.WithContext(auth.SetClaims(r.Context(), &auth.Claims{UserID: userID}))
		w := httptest.NewRecorder()
		handler(w, r)
		return w
	}
	get := func() map[string]any {
		w := do(h.HandleGetMyProfile, http.MethodGet, "")
		var out struct{ Data map[string]any }
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Data == nil {
			t.Fatalf("decode get: %v (%s)", err, w.Body.String())
		}
		return out.Data
	}

	first := `{"experience_level":"intermediate","learning_goal":"get_first_job","topics_interest":["backend","devops"],
		"preferred_learning_style":"hands_on","weekly_goal_hrs":9,"default_landing_page":"/learn","timezone":"Asia/Kolkata","language":"hi",
		"notifications":{"email":true,"push":false,"weekly_recap":true}}`
	if w := do(h.HandleUpdateProfile, http.MethodPatch, first); w.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	p := get()
	for k, want := range map[string]any{"experience_level": "intermediate", "learning_goal": "get_first_job", "preferred_learning_style": "hands_on",
		"weekly_goal_hrs": float64(9), "default_landing_page": "/learn", "timezone": "Asia/Kolkata", "language": "hi"} {
		if p[k] != want {
			t.Errorf("%s = %v, want %v", k, p[k], want)
		}
	}
	if !reflect.DeepEqual(p["topics_interest"], []any{"backend", "devops"}) {
		t.Errorf("topics_interest = %v", p["topics_interest"])
	}
	if n, _ := p["notifications"].(map[string]any); n["email"] != true || n["push"] != false {
		t.Errorf("notifications = %v", p["notifications"])
	}

	if w := do(h.HandleUpdateProfile, http.MethodPatch, `{"weekly_goal_hrs":12,"topics_interest":[]}`); w.Code != http.StatusOK {
		t.Fatalf("partial patch: %d %s", w.Code, w.Body.String())
	}
	p = get()
	if p["weekly_goal_hrs"] != float64(12) || p["timezone"] != "Asia/Kolkata" || p["experience_level"] != "intermediate" {
		t.Errorf("partial patch lost or ignored fields: %v", p)
	}
	if topics, _ := p["topics_interest"].([]any); len(topics) != 0 {
		t.Errorf("clearing every topic did not stick: %v", p["topics_interest"])
	}

	if w := do(h.HandleUpdateProfile, http.MethodPatch, `{"learning":{"daily_review_cap":500}}`); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("out-of-range learning prefs must be rejected, got %d", w.Code)
	}
	if w := do(h.HandleUpdateProfile, http.MethodPatch, `{"learning":{"daily_review_cap":10}}`); w.Code != http.StatusOK {
		t.Fatalf("learning patch: %d %s", w.Code, w.Body.String())
	}
	if w := do(h.HandleUpdateProfile, http.MethodPatch, `{"weekly_goal_hrs":3}`); w.Code != http.StatusOK {
		t.Fatalf("unrelated patch: %d %s", w.Code, w.Body.String())
	}
	if l, _ := get()["learning"].(map[string]any); l["daily_review_cap"] != float64(10) || l["session_targets"] != float64(5) {
		t.Errorf("learning prefs must persist with defaults filled in: %v", l)
	}
}
