package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// brevoAPIURL is Brevo's transactional email endpoint. Reached over HTTPS
// (port 443), unlike SMTPSender's port 587 — needed because some hosts
// (e.g. Render's free web services) block outbound traffic to SMTP ports
// entirely, so a relay that only offers SMTP cannot be reached at all from
// there. See BrevoAPISender.
const brevoAPIURL = "https://api.brevo.com/v3/smtp/email"

// BrevoAPISender delivers email via Brevo's HTTPS transactional email API
// instead of SMTP. Use this (via NewBrevoAPISender) wherever the deploy
// target blocks outbound SMTP ports; SMTPSender still works fine anywhere
// that doesn't (e.g. a local Mailpit relay in dev).
type BrevoAPISender struct {
	apiKey    string
	fromEmail string
	fromName  string
}

// NewBrevoAPISender constructs a BrevoAPISender. fromName may be empty.
func NewBrevoAPISender(apiKey, fromEmail, fromName string) *BrevoAPISender {
	return &BrevoAPISender{apiKey: apiKey, fromEmail: fromEmail, fromName: fromName}
}

func (s *BrevoAPISender) Send(ctx context.Context, to, subject, body string, headers map[string]string) error {
	return sendBrevo(ctx, s.apiKey, s.fromEmail, s.fromName, to, subject, body, headers)
}

// SendViaBrevoAPI delivers one plain-text email through Brevo's transactional
// email API. Mirrors SendRaw's error classification: a 4xx response from
// Brevo (except 429, a ThrottleError) is wrapped as PermanentError (the request itself is malformed or
// rejected — retrying unchanged won't help); a network error or 5xx is left
// as-is so normal retry/backoff applies.
func SendViaBrevoAPI(ctx context.Context, apiKey, fromEmail, fromName, to, subject, body string) error {
	return sendBrevo(ctx, apiKey, fromEmail, fromName, to, subject, body, nil)
}

// sendBrevo is SendViaBrevoAPI plus optional custom message headers
// (List-Unsubscribe, threading), which Brevo accepts as a "headers" object.
func sendBrevo(ctx context.Context, apiKey, fromEmail, fromName, to, subject, body string, headers map[string]string) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
	}

	payload, err := json.Marshal(brevoSendRequest{
		Sender:      brevoContact{Name: fromName, Email: fromEmail},
		To:          []brevoContact{{Email: to}},
		Subject:     subject,
		TextContent: body,
		HTMLContent: htmlBody(fromName, body),
		Headers:     headers,
	})
	if err != nil {
		return fmt.Errorf("mailer: encode brevo request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, brevoAPIURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("mailer: build brevo request: %w", err)
	}
	req.Header.Set("api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("mailer: brevo request to %s: %w", to, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	sendErr := fmt.Errorf("mailer: brevo send to %s: status %d: %s", to, resp.StatusCode, respBody)
	if resp.StatusCode == http.StatusTooManyRequests {
		return &ThrottleError{err: sendErr}
	}
	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		return &PermanentError{err: sendErr}
	}
	return sendErr
}

type brevoContact struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

type brevoSendRequest struct {
	Sender      brevoContact   `json:"sender"`
	To          []brevoContact `json:"to"`
	Subject     string         `json:"subject"`
	TextContent string         `json:"textContent"`
	HTMLContent string         `json:"htmlContent,omitempty"`
	// Headers are extra RFC 5322 headers; the SMTP path writes them raw, here
	// Brevo does.
	Headers map[string]string `json:"headers,omitempty"`
}

// logoURL is the public address of the brand mark shown in every email header
// (empty = text-only header). Set once at startup from FRONTEND_URL.
var logoURL string

// SetLogoURL points the email header at <frontendURL>/email-logo.png. Called
// once from main before any send; mail clients block inline SVG, hence a PNG.
func SetLogoURL(frontendURL string) {
	logoURL = strings.TrimRight(frontendURL, "/") + "/email-logo.png"
}

// headingPrefix marks a plain-text line that htmlBody renders as a heading.
const headingPrefix = "## "

var linkRE = regexp.MustCompile(`https?://[^\s<>"]+`)

// htmlBody wraps the plain-text body in a branded HTML layout. The text part
// stays the source of truth (and the fallback for clients that skip HTML).
func htmlBody(brand, body string) string {
	esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(body)
	esc = linkRE.ReplaceAllString(esc, `<a href="$0" style="color:#9D3F02">$0</a>`)
	esc = strings.ReplaceAll(esc, "\n", "<br>")
	header := `<span style="font-size:20px;font-weight:700;color:#9D3F02">` + brand + `</span>`
	if logoURL != "" {
		header = `<img src="` + logoURL + `" width="40" height="40" alt="" style="vertical-align:middle;margin-right:10px">` + header
	}
	return `<!doctype html><html><body style="margin:0;background:#FFF7EC;font-family:Arial,Helvetica,sans-serif">` +
		`<div style="max-width:560px;margin:0 auto;padding:24px"><div style="padding-bottom:16px;border-bottom:2px solid #F6DFC3">` + header + `</div>` +
		`<div style="padding:20px 0;font-size:15px;line-height:1.6;color:#2A1A10">` + esc + `</div></div></body></html>`
}
