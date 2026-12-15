package config

import "testing"

func TestResolveCaptcha(t *testing.T) {
	cases := []struct {
		name           string
		env            string
		prod, disabled bool
		site, secret   string
		on, wantErr    bool
	}{
		{"on", "production", true, false, "site", "secret", true, false},
		{"switched off outside production", "staging", true, true, "site", "secret", false, false},
		{"switched off in production is refused", "production", true, true, "site", "secret", false, true},
		{"prod without site key", "production", true, false, "", "secret", false, true},
		{"prod without secret", "production", true, false, "site", "", false, true},
		{"dev half configured stays off", "development", false, false, "", "secret", false, false},
		{"prod test site key", "production", true, false, "1x00000000000000000000AA", "secret", false, true},
		{"prod test secret", "production", true, false, "site", "1x0000000000000000000000000000000AA", false, true},
		{"dev test keys allowed", "development", false, false, "1x00000000000000000000AA", "1x0000000000000000000000000000000AA", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			site, secret, err := resolveCaptcha(tc.env, tc.prod, tc.disabled, tc.site, tc.secret)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if (site != "") != tc.on || (secret != "") != tc.on {
				t.Fatalf("site=%q secret=%q, want on=%v", site, secret, tc.on)
			}
		})
	}
}
