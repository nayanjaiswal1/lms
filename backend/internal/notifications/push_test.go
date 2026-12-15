package notifications

import "testing"

func TestClassifyPush(t *testing.T) {
	for status, want := range map[int]pushOutcome{
		201: pushDelivered, 404: pushGone, 410: pushGone,
		429: pushRetry, 500: pushRetry, 503: pushRetry,
		400: pushRejected, 413: pushRejected,
	} {
		if got := classifyPush(status); got != want {
			t.Errorf("classifyPush(%d) = %v, want %v", status, got, want)
		}
	}
}
