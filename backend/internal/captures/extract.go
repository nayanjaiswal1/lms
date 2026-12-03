package captures

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/mindforge/backend/internal/netguard"
)

// pdftotextTimeout bounds a single pdftotext invocation — a pathological PDF
// (huge page count, hostile embedded content) must not hang a job worker
// slot forever.
const pdftotextTimeout = 30 * time.Second

// maxExtractBytes bounds how much of a source (linked page, pdftotext output)
// is kept — a personal capture is one article/document, never a reason to
// buffer an unbounded body. A small PDF can expand to far more text than this.
const maxExtractBytes = 5 << 20 // 5 MB

// maxPDFErrorBytes bounds the pdftotext stderr kept for the error message; a
// malformed PDF can make poppler warn without end.
const maxPDFErrorBytes = 4 << 10

// cappedBuffer keeps the first limit bytes written to it and discards the
// rest. Write always reports success, so the child process is drained and
// exits normally instead of hitting a broken pipe. buf is deliberately not
// embedded: its ReadFrom would let io.Copy bypass Write and the cap.
type cappedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.buf.Write(p[:min(len(p), c.limit-c.buf.Len())])
	return len(p), nil
}

// String returns the kept bytes as valid UTF-8: the cap can split a rune, and
// Postgres rejects invalid UTF-8 in a text column.
func (c *cappedBuffer) String() string {
	return strings.ToValidUTF8(c.buf.String(), "")
}

// ExtractPDFText shells out to poppler-utils' pdftotext (already in the
// backend image — see Dockerfile) to pull plain text out of a PDF. Reading
// via stdin/stdout ("-" for both) avoids writing the upload to a temp file
// just to hand pdftotext a path. Text past maxExtractBytes is dropped.
func ExtractPDFText(ctx context.Context, pdfBytes []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, pdftotextTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-", "-")
	cmd.Stdin = bytes.NewReader(pdfBytes)
	out := &cappedBuffer{limit: maxExtractBytes}
	errOut := &cappedBuffer{limit: maxPDFErrorBytes}
	cmd.Stdout = out
	cmd.Stderr = errOut
	if err := cmd.Run(); err != nil {
		if stderr := strings.TrimSpace(errOut.String()); stderr != "" {
			return "", fmt.Errorf("captures: pdftotext: %s: %w", stderr, err)
		}
		return "", fmt.Errorf("captures: pdftotext: %w", err)
	}
	text := strings.TrimSpace(out.String())
	if text == "" {
		return "", fmt.Errorf("captures: pdftotext produced no text (scanned/image-only PDF?)")
	}
	return text, nil
}

var linkFetchClient = &http.Client{
	Timeout:   15 * time.Second,
	Transport: netguard.GuardedTransport(10 * time.Second),
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("captures: too many redirects")
		}
		if req.URL.Scheme != "https" && via[len(via)-1].URL.Scheme == "https" {
			return errors.New("captures: refusing https to http redirect")
		}
		return nil
	},
}

// FetchLinkText validates rawURL, fetches it through the SSRF-guarded
// client (internal/netguard — the same dial-time defense internal/gitlab
// uses for admin-configured URLs), and extracts its title and visible text.
func FetchLinkText(ctx context.Context, rawURL string) (title, text string, err error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("captures: parse url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", "", fmt.Errorf("captures: url must be http or https")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", "", fmt.Errorf("captures: build request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MindForgeCaptureBot/1.0)")

	resp, err := linkFetchClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("captures: fetch url: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("captures: fetch url: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxExtractBytes+1))
	if err != nil {
		return "", "", fmt.Errorf("captures: read response body: %w", err)
	}

	title, text = extractHTML(bytes.NewReader(body))
	if strings.TrimSpace(text) == "" {
		return "", "", fmt.Errorf("captures: no extractable text on page")
	}
	return title, text, nil
}

// skipTextTags are elements whose text content is never part of the actual
// article — navigation chrome, scripts/styles, and embedded media metadata.
var skipTextTags = map[string]bool{
	"script": true, "style": true, "nav": true, "footer": true, "header": true,
	"noscript": true, "svg": true, "form": true, "button": true, "aside": true,
}

// extractHTML walks the parsed DOM and returns the <title> plus the visible
// text of the body, skipping chrome elements — a minimal, dependency-free
// readability pass (golang.org/x/net/html is already an indirect dependency
// via other packages; this just promotes it to direct rather than adding a
// full readability library for what is, per element, a plain text-node walk).
func extractHTML(r io.Reader) (title, text string) {
	doc, err := html.Parse(r)
	if err != nil {
		return "", ""
	}

	var sb strings.Builder
	var walk func(n *html.Node, skip bool)
	walk = func(n *html.Node, skip bool) {
		if n.Type == html.ElementNode {
			if n.Data == "title" && title == "" {
				if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
					title = strings.TrimSpace(n.FirstChild.Data)
				}
			}
			if skipTextTags[n.Data] {
				skip = true
			}
		}
		if !skip && n.Type == html.TextNode {
			t := strings.TrimSpace(n.Data)
			if t != "" {
				sb.WriteString(t)
				sb.WriteString("\n")
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, skip)
		}
	}
	walk(doc, false)

	text = sb.String()
	if len(text) > maxExtractBytes {
		text = text[:maxExtractBytes]
	}
	return title, text
}
