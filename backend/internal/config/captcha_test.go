package config

import "testing"

func TestResolveCaptcha(t *testing.T) {
	cases := []struct {
		name           string
		prod, disabled bool
		site, secret   string
		on, wantErr    bool
	}{
		{"on", true, false, "site", "secret", true, false},
		{"switched off in prod", true, true, "site", "secret", false, false},
		{"prod without site key", true, false, "", "secret", false, true},
		{"prod without secret", true, false, "site", "", false, true},
		{"dev half configured stays off", false, false, "", "secret", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			site, secret, err := resolveCaptcha(tc.prod, tc.disabled, tc.site, tc.secret)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if (site != "") != tc.on || (secret != "") != tc.on {
				t.Fatalf("site=%q secret=%q, want on=%v", site, secret, tc.on)
			}
		})
	}
}
