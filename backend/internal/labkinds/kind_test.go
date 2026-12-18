package labkinds

import "testing"

func TestIssueCheckPrefixRoundTrip(t *testing.T) {
	if got := IssueCheckPrefix(0, 1); got != "" {
		t.Fatalf("single issue prefix = %q, want empty", got)
	}
	for i := 0; i < 5; i++ {
		if got := IssueOfCheck(IssueCheckPrefix(i, 5) + "Port open"); got != i {
			t.Fatalf("issue %d round-tripped to %d", i, got)
		}
	}
	if got := IssueOfCheck("Port open"); got != 0 {
		t.Fatalf("unprefixed check = %d, want 0", got)
	}
}
