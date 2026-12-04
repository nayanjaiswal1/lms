package paths

import (
	"regexp"
	"strings"

	"github.com/nayanjaiswal1/kit/authtoken"
)

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(s string) string {
	base := slugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "path"
	}
	if len(base) > 60 {
		base = base[:60]
	}
	return base + "-" + authtoken.RandomHex(4)
}

var leetcodeSlugRe = regexp.MustCompile(`(?i)^https?://(?:www\.)?leetcode\.com/problems/([a-z0-9-]+)`)

func TopicTag(title string, externalURL *string) string {
	if externalURL != nil {
		if m := leetcodeSlugRe.FindStringSubmatch(strings.TrimSpace(*externalURL)); m != nil {
			return strings.ToLower(m[1])
		}
	}
	tag := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-"), "-")
	if len(tag) > 80 {
		tag = strings.Trim(tag[:80], "-")
	}
	return tag
}
