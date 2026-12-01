package config

import "errors"

// resolveCaptcha returns the Turnstile key pair in force. Both keys come back
// set (CAPTCHA on: the frontend renders the widget and the API demands a token)
// or both empty (off: neither does), so the two can never disagree. Outside
// development a missing key is a startup error unless CAPTCHA_DISABLED=true.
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
