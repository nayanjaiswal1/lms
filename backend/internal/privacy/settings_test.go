package privacy

import (
	"strings"
	"testing"
)

func TestNormalizeNominee(t *testing.T) {
	if n, fields := normalizeNominee(nil); n != nil || fields != nil {
		t.Fatalf("nil: got %v, %v", n, fields)
	}
	if n, fields := normalizeNominee(&Nominee{Name: " ", Relationship: "", Contact: ""}); n != nil || fields != nil {
		t.Fatalf("blank should clear: got %v, %v", n, fields)
	}
	n, fields := normalizeNominee(&Nominee{Name: " Asha ", Relationship: "Sister", Contact: "a@b.co"})
	if fields != nil || n.Name != "Asha" {
		t.Fatalf("valid: got %v, %v", n, fields)
	}
	if _, fields := normalizeNominee(&Nominee{Name: "Asha"}); fields["relationship"] == "" || fields["contact"] == "" || fields["name"] != "" {
		t.Fatalf("partial: want relationship and contact errors only, got %v", fields)
	}
	long := strings.Repeat("x", maxNomineeFieldLen+1)
	if _, fields := normalizeNominee(&Nominee{Name: long, Relationship: "a", Contact: "a@b.co"}); fields["name"] == "" {
		t.Fatalf("too long: want name error, got %v", fields)
	}
	if _, fields := normalizeNominee(&Nominee{Name: "Asha", Relationship: "Sister", Contact: "not-an-email"}); fields["contact"] != "Enter an email address or a phone number." {
		t.Fatalf("bad contact: got %v", fields)
	}
	if _, fields := normalizeNominee(&Nominee{Name: "Asha", Relationship: "Sister", Contact: "+91 98765 43210"}); fields != nil {
		t.Fatalf("phone contact: got %v", fields)
	}
}
