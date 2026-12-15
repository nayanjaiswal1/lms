package mcpconnect

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"regexp"
)

var (
	codeChallengePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43,128}$`)
	codeVerifierPattern  = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)
)

func validCodeChallenge(challenge string) bool {
	return codeChallengePattern.MatchString(challenge)
}

func verifyPKCE(codeVerifier, codeChallenge string) bool {
	if !codeVerifierPattern.MatchString(codeVerifier) || !validCodeChallenge(codeChallenge) {
		return false
	}
	sum := sha256.Sum256([]byte(codeVerifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(codeChallenge)) == 1
}
