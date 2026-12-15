package orgs

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeTitle(t *testing.T) {
	if got, err := normalizeTitle("   "); err != nil || got != nil {
		t.Fatalf("blank: got %v, %v; want nil, nil", got, err)
	}
	if got, err := normalizeTitle("  Head of Data  "); err != nil || got == nil || *got != "Head of Data" {
		t.Fatalf("trim: got %v, %v", got, err)
	}
	if got, err := normalizeTitle(strings.Repeat("é", 100)); err != nil || got == nil {
		t.Fatalf("100 runes must pass: %v", err)
	}
	if _, err := normalizeTitle(strings.Repeat("a", 101)); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("101 runes: err = %v, want ErrInvalidTitle", err)
	}
}
