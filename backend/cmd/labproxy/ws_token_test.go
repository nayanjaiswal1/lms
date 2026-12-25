package main

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidateWSToken(t *testing.T) {
	const secret, issuer = "test-secret-at-least-32-characters", "mindforge"
	sign := func(method jwt.SigningMethod, key any, iss, typ string, ttl time.Duration) string {
		s, err := jwt.NewWithClaims(method, wsClaims{
			SessionID: "s", UserID: "u", Type: typ,
			RegisteredClaims: jwt.RegisteredClaims{Issuer: iss, ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl))},
		}).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	hs := jwt.SigningMethodHS256
	for name, tc := range map[string]struct {
		token string
		ok    bool
	}{
		"valid":           {sign(hs, []byte(secret), issuer, wsTokenType, time.Minute), true},
		"expired":         {sign(hs, []byte(secret), issuer, wsTokenType, -time.Minute), false},
		"other secret":    {sign(hs, []byte("another-secret"), issuer, wsTokenType, time.Minute), false},
		"other issuer":    {sign(hs, []byte(secret), "someone", wsTokenType, time.Minute), false},
		"access token":    {sign(hs, []byte(secret), issuer, "access", time.Minute), false},
		"unsigned (none)": {sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, issuer, wsTokenType, time.Minute), false},
	} {
		claims, err := validateWSToken(tc.token, secret, issuer)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v", name, err)
		}
		if tc.ok && (claims.SessionID != "s" || claims.UserID != "u") {
			t.Errorf("%s: claims = %+v", name, claims)
		}
	}
}
