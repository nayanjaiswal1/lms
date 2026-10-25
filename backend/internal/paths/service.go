package paths

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
)

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify produces a URL-safe, collision-resistant slug from arbitrary text —
// used for both path slugs and item topic_tags created by users (system
// seed data ships its own hand-picked topic_tags/slugs). Exported so
// mcpconnect's path-tracker tools can mint the same slug shape the HTTP
// handlers do instead of duplicating this.
func Slugify(s string) string {
	base := slugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "path"
	}
	if len(base) > 60 {
		base = base[:60]
	}
	return base + "-" + randomHex(4)
}

var leetcodeSlugRe = regexp.MustCompile(`(?i)^https?://(?:www\.)?leetcode\.com/problems/([a-z0-9-]+)`)

// TopicTag is the key an item's progress is stored under, shared by every path that holds the same problem:
// the LeetCode slug when the URL is a LeetCode problem (what the system lists use), else the plain title slug.
// Unlike Slugify it is deterministic, so a custom "Two Sum" lines up with Grind 169's "two-sum".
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

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand.Read only fails if the OS entropy source is
		// unavailable, which would already be a fatal environment problem
		// elsewhere in the process; a fixed fallback keeps slug generation
		// from panicking in that scenario.
		return "0000"
	}
	return hex.EncodeToString(buf)
}
