package paths

import (
	"encoding/json"
	"testing"
)

func TestPatchDecoding(t *testing.T) {
	cases := []struct {
		name, body string
		set, clear bool
		want       int
	}{
		{"absent", `{}`, false, false, 0},
		{"null", `{"day_offset":null}`, true, true, 0},
		{"value", `{"day_offset":7}`, true, false, 7},
		{"zero is a value", `{"day_offset":0}`, true, false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var req UpdateItemRequest
			if err := json.Unmarshal([]byte(c.body), &req); err != nil {
				t.Fatal(err)
			}
			p := req.DayOffset
			if p.Set != c.set || p.Clear() != c.clear {
				t.Fatalf("Set=%v Clear=%v, want %v %v", p.Set, p.Clear(), c.set, c.clear)
			}
			if !c.clear && p.Set && *p.Value != c.want {
				t.Fatalf("value = %d, want %d", *p.Value, c.want)
			}
		})
	}
}
