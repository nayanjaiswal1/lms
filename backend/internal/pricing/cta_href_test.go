package pricing

import "testing"

func TestSafeCTAHref(t *testing.T) {
	for h, want := range map[string]bool{
		"/billing": true, "https://example.com/x": true, "HTTP://example.com": true,
		"//evil.example": false, "/\\evil.example": false, "javascript:alert(1)": false, "data:text/html,x": false, "mailto:a@b.c": false,
	} {
		if got := safeCTAHref(h); got != want {
			t.Errorf("safeCTAHref(%q) = %v, want %v", h, got, want)
		}
	}
}
