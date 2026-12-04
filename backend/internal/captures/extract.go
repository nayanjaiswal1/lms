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

	"github.com/nayanjaiswal1/kit/netguard"
)

const pdftotextTimeout = 30 * time.Second

const maxExtractBytes = 5 << 20

const maxPDFErrorBytes = 4 << 10

type cappedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.buf.Write(p[:min(len(p), c.limit-c.buf.Len())])
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	return strings.ToValidUTF8(c.buf.String(), "")
}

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

var skipTextTags = map[string]bool{
	"script": true, "style": true, "nav": true, "footer": true, "header": true,
	"noscript": true, "svg": true, "form": true, "button": true, "aside": true,
}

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
