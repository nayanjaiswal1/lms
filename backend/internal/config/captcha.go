package config

import (
	"errors"
	"strings"
)

var turnstileTestKeyPrefixes = []string{"1x0000000000000000000", "2x0000000000000000000", "3x0000000000000000000"}

func isTurnstileTestKey(key string) bool {
	for _, p := range turnstileTestKeyPrefixes {
		if strings.HasPrefix(key, p) {
			return true
		}
	}
	return false
}

func resolveCaptcha(prod, disabled bool, siteKey, secretKey string) (site, secret string, err error) {
	switch {
	case disabled:
		return "", "", nil
	case prod && (isTurnstileTestKey(siteKey) || isTurnstileTestKey(secretKey)):
		return "", "", errors.New("TURNSTILE_SITE_KEY or TURNSTILE_SECRET_KEY is a Cloudflare test key, which lets every request pass; set the real keys outside development")
	case siteKey != "" && secretKey != "":
		return siteKey, secretKey, nil
	case prod:
		return "", "", errors.New("TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY are both required outside development (or set CAPTCHA_DISABLED=true)")
	default:
		return "", "", nil
	}
}
