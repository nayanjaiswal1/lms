package notifications

// Message headers and footer making an email one-click unsubscribable (RFC 8058).
const (
	HeaderListUnsubscribe     = "List-Unsubscribe"
	HeaderListUnsubscribePost = "List-Unsubscribe-Post"
	ListUnsubscribePostValue  = "List-Unsubscribe=One-Click"
	unsubscribeFooterPrefix   = "Unsubscribe: "
)

// WithUnsubscribe appends the footer link to body and returns the headers that
// make mail clients show their own one-click unsubscribe button.
func WithUnsubscribe(body, link string) (string, map[string]string) {
	return body + "\n\n" + unsubscribeFooterPrefix + link, map[string]string{
		HeaderListUnsubscribe:     "<" + link + ">",
		HeaderListUnsubscribePost: ListUnsubscribePostValue,
	}
}
