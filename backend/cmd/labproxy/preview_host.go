package main

import (
	"net/http"
	"strings"
)

const previewRefreshOKPath = "/__mf/ok"

const previewTokenCookieName = "__Host-mf_preview_token"

const localPreviewDomain = "localhost"

func previewCookieSameSite(previewDomain string) http.SameSite {
	if previewDomain == localPreviewDomain {
		return http.SameSiteNoneMode
	}
	return http.SameSiteLaxMode
}

func (h *ProxyHandler) ServePreviewAuth(w http.ResponseWriter, r *http.Request, port int, sessionID string) {
	if h.rejectIfDraining(w) {
		return
	}

	token := r.URL.Query().Get("t")
	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing token")
		return
	}
	next := r.URL.Query().Get("next")
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		writeJSONError(w, http.StatusBadRequest, "invalid redirect target")
		return
	}

	_, _, _, _, status, msg := h.previewTarget(r, token, port, sessionID)
	if status != 0 {
		writeJSONError(w, status, msg)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     previewTokenCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: previewCookieSameSite(h.previewDomain),
	})

	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, next, http.StatusFound)
}

func (h *ProxyHandler) ServePreviewPassthrough(w http.ResponseWriter, r *http.Request, port int, sessionID string) {
	if h.rejectIfDraining(w) {
		return
	}

	if r.URL.Path == previewRefreshOKPath {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	cookie, err := r.Cookie(previewTokenCookieName)
	if err != nil || cookie.Value == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing preview session — reload the preview")
		return
	}

	target, _, _, ideToken, status, msg := h.previewTarget(r, cookie.Value, port, sessionID)
	if status != 0 {
		writeJSONError(w, status, msg)
		return
	}

	h.proxyPreview(w, r, target, r.URL.Path, r.URL.Path == "/", ideToken)
}
