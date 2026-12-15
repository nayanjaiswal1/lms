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

func resolveCaptcha(env string, nonDev, disabled bool, siteKey, secretKey string) (site, secret string, err error) {
	switch {
	case disabled && env == "production":
		return "", "", errors.New("CAPTCHA_DISABLED=true is not allowed when ENV=production")
	case disabled:
		return "", "", nil
	case nonDev && (isTurnstileTestKey(siteKey) || isTurnstileTestKey(secretKey)):
		return "", "", errors.New("TURNSTILE_SITE_KEY or TURNSTILE_SECRET_KEY is a Cloudflare test key, which lets every request pass; set the real keys outside development")
	case siteKey != "" && secretKey != "":
		return siteKey, secretKey, nil
	case nonDev:
		return "", "", errors.New("TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY are both required outside development (CAPTCHA_DISABLED=true is allowed only outside production)")
	default:
		return "", "", nil
	}
}
