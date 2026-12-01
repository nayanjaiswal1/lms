package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxAPIErrorLen bounds an upstream error message kept on a job row.
const maxAPIErrorLen = 500

// statusOverloaded is Anthropic's non-standard "overloaded" status.
const statusOverloaded = 529

// APIError is a non-200 answer from an LLM provider.
type APIError struct {
	StatusCode int
	Message    string
	RetryAfter time.Duration // from the Retry-After header; 0 when absent
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ai: api error (status %d): %s", e.StatusCode, e.Message)
}

// Throttled reports whether the same request can succeed later: rate limit,
// exhausted quota, or a provider or gateway that is temporarily unavailable.
func (e *APIError) Throttled() bool {
	switch e.StatusCode {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable,
		http.StatusGatewayTimeout, statusOverloaded:
		return true
	}
	return false
}

type apiErrorBody struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// newAPIError reads the provider's message from body. Gemini's OpenAI-compatible
// endpoint wraps errors in an array, so both shapes are accepted; anything else
// (a proxy's HTML page) is kept as raw text.
func newAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	var one apiErrorBody
	var many []apiErrorBody
	switch {
	case json.Unmarshal(body, &one) == nil && one.Error.Message != "":
		e.Message = one.Error.Message
	case json.Unmarshal(body, &many) == nil && len(many) > 0 && many[0].Error.Message != "":
		e.Message = many[0].Error.Message
	default:
		e.Message = strings.TrimSpace(string(body))
	}
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	if len(e.Message) > maxAPIErrorLen {
		e.Message = e.Message[:maxAPIErrorLen]
	}
	// The message is stored in a text column, which rejects invalid UTF-8 and NUL.
	e.Message = strings.ReplaceAll(strings.ToValidUTF8(e.Message, ""), "\x00", "")
	return e
}

// parseRetryAfter accepts both header forms: delay seconds and an HTTP date.
func parseRetryAfter(header string) time.Duration {
	if secs, err := strconv.Atoi(header); err == nil {
		return max(time.Duration(secs)*time.Second, 0)
	}
	if at, err := http.ParseTime(header); err == nil {
		return max(time.Until(at), 0)
	}
	return 0
}
