package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/nayanjaiswal1/kit/authtoken"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mindforge/backend/internal/config"
)

type Claims struct {
	UserID         string `json:"user_id"`
	OrgID          string `json:"org_id"`
	OrgRole        string `json:"org_role"`
	AuthMethod     string `json:"auth_method"`
	SessionVersion int    `json:"sv"`

	SessionID string `json:"sid,omitempty"`

	ViewAs *ViewAs `json:"-"`
	jwt.RegisteredClaims
}

type ViewAs struct {
	SessionID string
	ActorID   string
	Reason    string
	ExpiresAt time.Time
}

func CreateAccessToken(cfg *config.Config, claims Claims) (string, error) {
	jti := authtoken.RandomHex(16)

	now := time.Now()
	claims.RegisteredClaims = jwt.RegisteredClaims{
		ID:        jti,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(cfg.AccessTokenTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("auth: sign access token: %w", err)
	}
	return signed, nil
}

func ParseToken(cfg *config.Config, tokenStr string) (*Claims, error) {
	claims, token, err := parseWithSecret(cfg.JWTSecret, tokenStr)
	if err != nil && cfg.JWTSecretPrevious != "" && errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		claims, token, err = parseWithSecret(cfg.JWTSecretPrevious, tokenStr)
	}
	if err != nil {
		return nil, fmt.Errorf("auth: parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("auth: invalid token")
	}
	return claims, nil
}

func parseWithSecret(secret, tokenStr string) (*Claims, *jwt.Token, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	return claims, token, err
}
