package assessment

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPublicAttemptJSONHidesSessionToken(t *testing.T) {
	raw, err := json.Marshal(PublicAttempt{ID: "a", SessionToken: "secret-token"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "secret-token") {
		t.Fatalf("session token leaked: %s", raw)
	}
}
