package main

import "testing"

func TestRedact(t *testing.T) {
	cases := map[string]string{
		"curl -H 'Authorization: Bearer abc.def'":                                        "curl -H 'Authorization: Bearer [REDACTED]",
		"mysql --password hunter2 db":                                                    "mysql --password [REDACTED] db",
		"mysql -phunter2 db":                                                             "mysql -p[REDACTED] db",
		`export AWS_SECRET_ACCESS_KEY="a b"`:                                             "export AWS_SECRET_ACCESS_KEY=[REDACTED]",
		"git clone https://u" + ":tok" + "123@github.com/x/y":                            "git clone https://u:[REDACTED]@github.com/x/y",
		"id " + "AKIA" + "ABCDEFGHIJKLMNOP":                                              "id [REDACTED]",
		"t " + "ghp" + "_abcdefghijklmnopqrstuvwxyzABCDEFGHIJ":                           "t [REDACTED]",
		"x " + "sk" + "_live_abcdefghijklmnop":                                           "x [REDACTED]",
		"-----BEGIN RSA " + "PRIVATE KEY-----\nabc\n-----END RSA " + "PRIVATE KEY-----":  "[REDACTED]",
		"tok " + "eyJ" + "hbGciOiJI." + "eyJ" + "zdWIiOiIx." + "SflKxwRJS" + "MeKKF2QT4": "tok [REDACTED]",
		"ls -la /workspace":                                                              "ls -la /workspace",
	}
	for in, want := range cases {
		got := redact(in)
		if got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
		if redact(got) != got {
			t.Errorf("redact not idempotent for %q", in)
		}
	}
}
