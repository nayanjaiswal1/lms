package onboarding

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func call(t *testing.T, h http.HandlerFunc, userID, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, "/api/user/onboarding", bytes.NewBufferString(body))
	r = r.WithContext(auth.SetClaims(r.Context(), &auth.Claims{UserID: userID}))
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

// What the appearance dialog saves must come back from GET, partial saves must
// leave the other fields alone, and invalid values must be rejected untouched.
func TestAppearanceSaveRoundTrip(t *testing.T) {
	pool := testdb.New(t)
	h := NewHandler(pool)
	var userID string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, name) VALUES ('appearance@`+testdomain.Domain+`', 'Appearance') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	get := func() map[string]any {
		w := call(t, h.HandleGet, userID, http.MethodGet, "")
		var out struct {
			Data struct{ Profile map[string]any }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode get: %v (%s)", err, w.Body.String())
		}
		return out.Data.Profile
	}

	full := `{"ui_prefs":{"font_size":17,"density":"comfortable","font":"serif","leading":"relaxed","radius":"round","motion":"reduced","accent":"#2563eb","nav":"top"}}`
	if w := call(t, h.HandleSave, userID, http.MethodPost, full); w.Code != http.StatusOK {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	prefs := func() map[string]any {
		m, _ := get()["ui_prefs"].(map[string]any)
		return m
	}
	want := map[string]any{"font_size": float64(17), "density": "comfortable", "font": "serif", "leading": "relaxed",
		"radius": "round", "motion": "reduced", "accent": "#2563eb", "nav": "top"}
	for k, v := range want {
		if prefs()[k] != v {
			t.Errorf("%s = %v, want %v", k, prefs()[k], v)
		}
	}

	if w := call(t, h.HandleSave, userID, http.MethodPost, `{"ui_prefs":{"font":"mono"}}`); w.Code != http.StatusOK {
		t.Fatalf("partial save: %d %s", w.Code, w.Body.String())
	}
	if p := prefs(); p["font"] != "mono" || p["radius"] != "round" || p["font_size"] != float64(17) {
		t.Errorf("partial save changed other fields: %v", p)
	}

	if w := call(t, h.HandleSave, userID, http.MethodPost, `{"ui_prefs":{"font":"comic"}}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("invalid font: status %d, want 422", w.Code)
	}
	if prefs()["font"] != "mono" {
		t.Error("rejected save changed the stored font")
	}
	if w := call(t, h.HandleSave, userID, http.MethodPost, `{"ui_prefs":{"is_admin":true}}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("unregistered key: status %d, want 422", w.Code)
	}
	if _, bad := prefs()["is_admin"]; bad {
		t.Error("unregistered key was stored")
	}
}
