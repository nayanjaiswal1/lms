package notifications

import "github.com/nayanjaiswal1/kit/mailer"

const (
	HeaderListUnsubscribe     = "List-Unsubscribe"
	HeaderListUnsubscribePost = "List-Unsubscribe-Post"
	ListUnsubscribePostValue  = "List-Unsubscribe=One-Click"
)

func WithUnsubscribe(body, link string) (string, map[string]string) {
	return body + "\n\n" + mailer.UnsubscribeFooterPrefix + link, map[string]string{
		HeaderListUnsubscribe:     "<" + link + ">",
		HeaderListUnsubscribePost: ListUnsubscribePostValue,
	}
}
