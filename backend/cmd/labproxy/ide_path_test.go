package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAllowRewrittenInlineScripts(t *testing.T) {
	h := http.Header{}
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'sha256-old'")
	doc := `<script>var a=1</script><script>var u='/p/x/stable-1'</script>`
	allowRewrittenInlineScripts(h, doc, "/p/x")
	got := h.Get("Content-Security-Policy")
	if strings.Count(got, "'sha256-") != 2 { // old + exactly one new (only the rewritten script)
		t.Fatalf("want one added hash, got %q", got)
	}
}

func TestServeIDEPath_DisabledByDefault(t *testing.T) {
	const path = "/ide/11111111-1111-1111-1111-111111111111/8443/?t=anything"
	h := &ProxyHandler{}
	rec := httptest.NewRecorder()
	h.ServeIDEPath(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("path mode off: status = %d, want 404", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("path mode off must not set a cookie")
	}
}
