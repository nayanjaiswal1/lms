package labs

import (
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

func TestTaskSnapshot_VerifyTimeout(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, DefaultVerifyTimeoutSeconds}, {-5, DefaultVerifyTimeoutSeconds},
		{45, 45}, {MaxVerifyTimeoutSeconds, MaxVerifyTimeoutSeconds}, {9999, MaxVerifyTimeoutSeconds},
	} {
		if got := (&TaskSnapshot{VerifyTimeoutSeconds: tc.in}).VerifyTimeout(); got != tc.want {
			t.Errorf("VerifyTimeout(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestVerifyTimeoutCapMatchesCanonical(t *testing.T) {
	if canonical.MaxVerifyTimeoutSeconds != MaxVerifyTimeoutSeconds {
		t.Fatalf("canonical cap %d != labs cap %d", canonical.MaxVerifyTimeoutSeconds, MaxVerifyTimeoutSeconds)
	}
}
