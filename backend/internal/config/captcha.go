package config

import "errors"

func resolveCaptcha(prod, disabled bool, siteKey, secretKey string) (site, secret string, err error) {
	switch {
	case disabled:
		return "", "", nil
	case siteKey != "" && secretKey != "":
		return siteKey, secretKey, nil
	case prod:
		return "", "", errors.New("TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY are both required outside development (or set CAPTCHA_DISABLED=true)")
	default:
		return "", "", nil
	}
}
