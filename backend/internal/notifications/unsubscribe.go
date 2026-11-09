package notifications

import "github.com/mindforge/backend/internal/mailer"

// Message headers making an email one-click unsubscribable (RFC 8058).
const (
	HeaderListUnsubscribe     = "List-Unsubscribe"
	HeaderListUnsubscribePost = "List-Unsubscribe-Post"
	ListUnsubscribePostValue  = "List-Unsubscribe=One-Click"
)

// WithUnsubscribe appends the footer link to body and returns the headers that
// make mail clients show their own one-click unsubscribe button.
func WithUnsubscribe(body, link string) (string, map[string]string) {
	return body + "\n\n" + mailer.UnsubscribeFooterPrefix + link, map[string]string{
		HeaderListUnsubscribe:     "<" + link + ">",
		HeaderListUnsubscribePost: ListUnsubscribePostValue,
	}
}
