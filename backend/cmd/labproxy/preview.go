package main

import (
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

const ttydPort = 7681

func splitEntryPort(path string) (int, string) {
	seg, rest, _ := strings.Cut(path, "/")
	port, err := strconv.Atoi(seg)
	if err != nil || seg == "" || port <= 0 {
		return 0, path
	}
	return port, rest
}

func validPreviewPort(port int) bool {
	return port >= 1 && port <= 65535 && port != ttydPort
}

func (h *ProxyHandler) previewTarget(r *http.Request, tokenStr string, reqPort int, wantSessionID string) (target *url.URL, resolvedPort int, sessionID string, ideToken string, status int, msg string) {
	claims, err := validateWSToken(tokenStr, h.jwtSecret, h.jwtIssuer)
	if err != nil {
		return nil, 0, "", "", http.StatusUnauthorized, "unauthorized"
	}
	if !h.tokenIsLive(r.Context(), tokenStr) {
		return nil, 0, "", "", http.StatusUnauthorized, "token revoked or expired"
	}
	if wantSessionID != "" && claims.SessionID != wantSessionID {
		return nil, 0, "", "", http.StatusForbidden, "token session mismatch"
	}

	var sess labSession
	var previewPort, idePort int

	err = h.pool.QueryRow(r.Context(),
		`SELECT s.id, s.user_id, s.status, s.container_host, tv.preview_port,
		        COALESCE(v.ide_port, 0)
		 FROM lab_sessions s
		 JOIN lab_definitions l ON l.id = s.lab_id
		 JOIN lab_task_versions tv ON tv.id = s.task_version_id
		 LEFT JOIN lab_build_variants v ON v.build_id = l.build_id AND v.variant_key = s.variant_key
		 WHERE s.id=$1`,
		claims.SessionID,
	).Scan(&sess.ID, &sess.UserID, &sess.Status, &sess.ContainerHost, &previewPort, &idePort)
	if err != nil {
		return nil, 0, "", "", http.StatusNotFound, "session not found"
	}

	if sess.UserID != claims.UserID {
		return nil, 0, "", "", http.StatusForbidden, "forbidden"
	}
	port := previewPort
	if reqPort > 0 {
		if !validPreviewPort(reqPort) {
			return nil, 0, "", "", http.StatusBadRequest, "invalid preview port"
		}
		port = reqPort
	} else if previewPort <= 0 {
		return nil, 0, "", "", http.StatusNotFound, "lab has no app preview"
	}

	if sess.Status != "running" {
		return nil, 0, "", "", http.StatusConflict, "session not running — mint a fresh preview token"
	}
	if sess.ContainerHost == nil || *sess.ContainerHost == "" {
		return nil, 0, "", "", http.StatusServiceUnavailable, "container not ready"
	}

	host, _, found := strings.Cut(*sess.ContainerHost, ":")
	if !found || host == "" {
		return nil, 0, "", "", http.StatusServiceUnavailable, "container host malformed"
	}

	h.heartbeatPreview(r.Context(), sess.ID)

	if idePort > 0 && port == idePort {
		ideToken = deriveIDECredential(h.jwtSecret, sess.ID)
	}

	return &url.URL{Scheme: "http", Host: fmt.Sprintf("%s:%d", host, port)}, port, claims.SessionID, ideToken, 0, ""
}

const maxWrappedJSONBytes = 1 << 20

func shouldWrapJSONDocument(isDocRoot bool, contentType string, status int) bool {
	if !isDocRoot {
		return false
	}
	if status < 200 || status >= 300 {
		return false
	}
	return strings.HasPrefix(contentType, "application/json")
}

func (h *ProxyHandler) proxyPreview(w http.ResponseWriter, r *http.Request, target *url.URL, path string, isDocRoot bool, ideToken string) {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = path
			pr.Out.Host = target.Host
			if ideToken != "" {
				injectIDEToken(pr.Out, ideToken)
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			stripSetCookieDomain(resp)

			resp.Header.Del("X-Frame-Options")
			if ideToken != "" {
				adaptIDEResponse(resp, previewCookieSameSite(h.previewDomain))
			}
			if isDocRoot {
				resp.Header.Set("Cache-Control", "no-store")
			}
			if !shouldWrapJSONDocument(
				isDocRoot,
				resp.Header.Get("Content-Type"),
				resp.StatusCode,
			) {
				return nil
			}
			body, err := io.ReadAll(io.LimitReader(resp.Body, maxWrappedJSONBytes))
			if err != nil {
				return fmt.Errorf("labproxy: read json document body: %w", err)
			}
			_ = resp.Body.Close()
			text := string(body)
			if len(body) == maxWrappedJSONBytes {
				text += "\n… (truncated)"
			}
			page := `<!doctype html><meta charset="utf-8"><pre style="white-space:pre-wrap;word-break:break-word;font:13px/1.6 monospace;margin:16px">` +
				html.EscapeString(text) + `</pre>`
			resp.Body = io.NopCloser(strings.NewReader(page))
			resp.ContentLength = int64(len(page))
			resp.Header.Set("Content-Length", strconv.Itoa(len(page)))
			resp.Header.Set("Content-Type", "text/html; charset=utf-8")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Warn("labproxy: preview upstream error", "target", target.Host, "error", err)
			writeJSONError(w, http.StatusBadGateway, "app not reachable — is it still starting?")
		},
	}
	proxy.ServeHTTP(w, r)
}

func stripSetCookieDomain(resp *http.Response) {
	rewriteSetCookies(resp, func(raw string) string {
		attrs := strings.Split(raw, ";")
		kept := attrs[:1]
		for _, attr := range attrs[1:] {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(attr)), "domain=") {
				continue
			}
			kept = append(kept, attr)
		}
		return strings.Join(kept, ";")
	})
}

func rewriteSetCookies(resp *http.Response, rewrite func(raw string) string) {
	cookies := resp.Header.Values("Set-Cookie")
	if len(cookies) == 0 {
		return
	}
	resp.Header.Del("Set-Cookie")
	for _, raw := range cookies {
		resp.Header.Add("Set-Cookie", rewrite(raw))
	}
}

func (h *ProxyHandler) ServePreview(w http.ResponseWriter, r *http.Request) {
	if h.rejectIfDraining(w) {
		return
	}

	rest := strings.TrimPrefix(r.URL.Path, "/preview/")
	token, path, _ := strings.Cut(rest, "/")
	if token == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing token")
		return
	}
	reqPort, path := splitEntryPort(path)

	_, resolvedPort, sessionID, _, status, msg := h.previewTarget(r, token, reqPort, "")
	if status != 0 {
		writeJSONError(w, status, msg)
		return
	}

	scheme := "https"
	if r.Header.Get("X-Forwarded-Proto") == "http" {
		scheme = "http"
	}

	next := "/" + path
	target := url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("p%d-%s.%s", resolvedPort, sessionID, h.previewDomain),
		Path:   "/__mf/preview-auth",
		RawQuery: url.Values{
			"t":    {token},
			"next": {next},
		}.Encode(),
	}
	http.Redirect(w, r, target.String(), http.StatusFound)
}

const (
	vscodeTokenCookie = "vscode-tkn"
	vscodeTokenQuery  = "tkn"
)

func injectIDEToken(out *http.Request, token string) {
	q := out.URL.Query()
	q.Del(vscodeTokenQuery)
	if strings.EqualFold(out.Header.Get("Upgrade"), "websocket") {
		q.Set(vscodeTokenQuery, token)
	}
	out.URL.RawQuery = q.Encode()

	var kept []string
	for _, c := range out.Cookies() {
		if c.Name != vscodeTokenCookie {
			kept = append(kept, c.Name+"="+c.Value)
		}
	}
	kept = append(kept, vscodeTokenCookie+"="+token)
	out.Header.Set("Cookie", strings.Join(kept, "; "))
}

func adaptIDEResponse(resp *http.Response, sameSite http.SameSite) {
	if loc := resp.Header.Get("Location"); loc != "" {
		if u, err := url.Parse(loc); err == nil && u.Query().Has(vscodeTokenQuery) {
			q := u.Query()
			q.Del(vscodeTokenQuery)
			u.RawQuery = q.Encode()
			resp.Header.Set("Location", u.String())
		}
	}
	if sameSite != http.SameSiteNoneMode {
		return
	}
	rewriteSetCookies(resp, func(raw string) string {
		if strings.HasPrefix(strings.TrimSpace(raw), vscodeTokenCookie+"=") {
			return noneSameSite(raw)
		}
		return raw
	})
}

func noneSameSite(raw string) string {
	var kept []string
	for _, attr := range strings.Split(raw, ";") {
		name := strings.ToLower(strings.TrimSpace(attr))
		if strings.HasPrefix(name, "samesite") || name == "secure" {
			continue
		}
		kept = append(kept, strings.TrimSpace(attr))
	}
	return strings.Join(append(kept, "SameSite=None", "Secure"), "; ")
}
