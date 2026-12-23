package jobs

import (
	"encoding/json"
	"testing"
)

func TestRedactPayloadHidesPersonalStringsKeepsIDs(t *testing.T) {
	in := json.RawMessage(`{"user_id":"u1","email":"a@b.c","name":"Asha","week":3,"send":true,"recap":{"body":"I felt stuck","course_ids":["c1"]},"tags":["x"]}`)
	var got map[string]any
	if err := json.Unmarshal(redactPayload(in), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"user_id": "u1", "email": redactedValue, "name": redactedValue, "week": float64(3), "send": true,
		"recap": map[string]any{"body": redactedValue, "course_ids": []any{"c1"}},
		"tags":  []any{redactedValue},
	}
	gotJSON, _ := json.Marshal(got)
	wantJSON, _ := json.Marshal(want)
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("redactPayload = %s, want %s", gotJSON, wantJSON)
	}
	if got := string(redactPayload(json.RawMessage(`"plain"`))); got != `"[redacted]"` {
		t.Errorf("top-level string = %s", got)
	}
}

func TestRedactJobHidesRecipientInErrors(t *testing.T) {
	msg := "handlers.email: send notification (to=asha.k@example.co.in): 550 rejected"
	j := Job{LastError: &msg}
	redactJob(&j)
	runs := redactRuns([]JobRun{{Error: &msg}, {}})
	want := "handlers.email: send notification (to=[redacted]): 550 rejected"
	if *j.LastError != want || *runs[0].Error != want || runs[1].Error != nil {
		t.Errorf("redacted errors = %q, %v", *j.LastError, runs)
	}
}
