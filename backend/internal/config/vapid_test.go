package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestValidateVAPID(t *testing.T) {
	pub := base64.RawURLEncoding.EncodeToString(append([]byte{4}, make([]byte, 64)...))
	priv := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	if err := validateVAPID("", "", ""); err != nil {
		t.Fatalf("all unset must mean push off, got %v", err)
	}
	if err := validateVAPID(pub, priv, "mailto:ops@example.test"); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for name, c := range map[string][3]string{
		"partial":      {pub, "", ""},
		"short public": {priv, priv, "mailto:a@b.test"},
		"bad private":  {pub, strings.Repeat("!", 43), "mailto:a@b.test"},
		"bad subject":  {pub, priv, "ops@example.test"},
	} {
		if err := validateVAPID(c[0], c[1], c[2]); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
