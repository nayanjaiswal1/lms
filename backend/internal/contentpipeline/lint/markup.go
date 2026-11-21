package lint

import (
	"net/url"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// imageHosts is the explicit allowlist of external image hosts. Relative
// paths and data: images are always fine; any other external image is a
// tracking/exfiltration channel (it leaks the reader's IP and timing).
var imageHosts = map[string]bool{
	"raw.githubusercontent.com":         true,
	"user-images.githubusercontent.com": true,
	"upload.wikimedia.org":              true,
	"img.shields.io":                    true,
}

var (
	// Raw HTML elements that execute code, load remote content or capture input.
	reDangerousTag = regexp.MustCompile(`(?i)<\s*/?\s*(script|iframe|object|embed|style|form|link|meta|base)\b`)
	// An svg that smuggles script or foreign HTML.
	reSVGActive = regexp.MustCompile(`(?is)<\s*svg\b.*?(<\s*script|<\s*foreignobject)`)
	// on*= handler inside an opening tag.
	reEventHandler = regexp.MustCompile(`(?i)<[a-z][^<>]*[\s"'/]on[a-z]+\s*=`)
	// javascript:/vbscript:/data:text/html as a link target, reference
	// definition or href/src-style attribute value.
	reDangerousURL = regexp.MustCompile(`(?i)(?:\]\(\s*<?|\]:\s*|\b(?:href|src|action|formaction|xlink:href)\s*=\s*["']?)\s*(?:javascript|vbscript|data:\s*text/html)`)

	reMDImage  = regexp.MustCompile(`!\[[^\]]*\]\(\s*<?([^\s)>]+)`)
	reHTMLImg  = regexp.MustCompile(`(?is)<\s*img\b[^>]*>`)
	reImgSrc   = regexp.MustCompile(`(?is)\bsrc\s*=\s*["']?([^"'\s>]+)`)
	reImgTiny  = regexp.MustCompile(`(?i)\b(?:width|height)\s*=\s*["']?1(?:px)?["'\s/>]`)
	reTracking = regexp.MustCompile(`(?i)utm_|track|pixel|beacon|[?&](?:uid|cid|email)=`)

	reInlineCode = regexp.MustCompile("``[^\n]*?``|`[^`\n]*`")
)

// stripCode blanks fenced and inline code so tutorials may show `<script>`.
// Line structure is kept.
func stripCode(s string) string {
	lines := strings.Split(s, "\n")
	inFence := false
	var fence string
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if inFence {
			if strings.HasPrefix(t, fence) {
				inFence = false
			}
			lines[i] = ""
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence, fence = true, t[:3]
			lines[i] = ""
			continue
		}
		lines[i] = reInlineCode.ReplaceAllString(ln, "")
	}
	return strings.Join(lines, "\n")
}

func checkMarkup(path, raw string) []Finding {
	s := stripCode(raw)
	var out []Finding
	add := func(rule, msg string) { out = append(out, Finding{path, rule, msg}) }

	for _, m := range reDangerousTag.FindAllStringSubmatch(s, -1) {
		add("html-tag", "raw <"+strings.ToLower(m[1])+"> element is not allowed")
	}
	if reSVGActive.MatchString(s) {
		add("html-tag", "inline <svg> with script or foreignObject is not allowed")
	}
	if reEventHandler.MatchString(s) {
		add("html-event-handler", "inline on*= event-handler attribute is not allowed")
	}
	if m := reDangerousURL.FindString(s); m != "" {
		add("dangerous-url", "javascript:, vbscript: and data:text/html URLs are not allowed")
	}

	for _, m := range reMDImage.FindAllStringSubmatch(s, -1) {
		out = append(out, checkImage(path, m[1], "")...)
	}
	for _, tag := range reHTMLImg.FindAllString(s, -1) {
		if m := reImgSrc.FindStringSubmatch(tag); m != nil {
			out = append(out, checkImage(path, m[1], tag)...)
		}
	}
	return out
}

// checkImage flags external images off the allowlist, and tracker hints on
// allowlisted hosts. tag is the whole <img> element ("" for markdown images).
func checkImage(path, src, tag string) []Finding {
	if !strings.HasPrefix(src, "http://") && !strings.HasPrefix(src, "https://") && !strings.HasPrefix(src, "//") {
		return nil // relative path or data: image
	}
	u, err := url.Parse(src)
	if err != nil || !imageHosts[strings.ToLower(u.Hostname())] {
		return []Finding{{path, "external-image", "external image " + src + " is not on the image host allowlist"}}
	}
	if reTracking.MatchString(u.RawQuery+u.Path) || reImgTiny.MatchString(tag) {
		return []Finding{{path, "tracking-image", "image " + src + " looks like a tracking pixel"}}
	}
	return nil
}

// checkQuiz scans only the text a student sees (prompt, explanation, option
// text). test_cases and starter_code are machine data, never rendered, and
// XSS tutorials legitimately put payloads there.
func checkQuiz(path string, raw []byte) []Finding {
	var q struct {
		Questions []struct {
			Prompt      string `yaml:"prompt"`
			Explanation string `yaml:"explanation"`
			Options     []struct {
				Text string `yaml:"text"`
			} `yaml:"options"`
		} `yaml:"questions"`
	}
	if err := yaml.Unmarshal(raw, &q); err != nil {
		return []Finding{{path, "quiz-yaml", "quiz is not readable yaml"}}
	}
	var out []Finding
	for _, qu := range q.Questions {
		out = append(out, checkMarkup(path, qu.Prompt)...)
		out = append(out, checkMarkup(path, qu.Explanation)...)
		for _, o := range qu.Options {
			out = append(out, checkMarkup(path, o.Text)...)
		}
	}
	return out
}
