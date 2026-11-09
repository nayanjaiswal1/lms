package mailer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Brand palette of the HTML layout.
const (
	colorAccent = "#9D3F02"
	colorInk    = "#2A1A10"
	colorMuted  = "#7A6552"
	colorRule   = "#F6DFC3"
	colorPage   = "#FFF7EC"
	colorCard   = "#FFFFFF"
	colorTrack  = "#F3E6D3"
)

// Plain-text conventions htmlBody turns into markup. The text part stays the
// source of truth, so these are what bodies are written in.
const (
	headingPrefix = "## "
	// UnsubscribeFooterPrefix starts the footer line that carries the
	// one-click unsubscribe link; the HTML shows it as a short muted link.
	UnsubscribeFooterPrefix = "Unsubscribe: "
	unsubscribeText         = "Unsubscribe"
	bulletPrefix            = "- "
	noteIndent              = "    "
	checkOpen               = "[ ] "
	checkDone               = "[x] "
	glyphOpen               = "&#9744;"
	glyphDone               = "&#9745;"
)

var (
	linkRE      = regexp.MustCompile(`https?://[^\s<>"]+`)
	labelLinkRE = regexp.MustCompile(`^(.+?): (https?://[^\s<>"]+)$`)
	codeRE      = regexp.MustCompile("`([^`]+)`")
	// progressRE matches the "Day N: X of Y planned items done today." line.
	progressRE = regexp.MustCompile(`^(Day \d+): (\d+) of (\d+) planned items done today\.$`)
)

// logoURL is the public address of the brand mark shown in every email header
// (empty = text-only header). Set once at startup from FRONTEND_URL.
var logoURL string

// SetLogoURL points the email header at <frontendURL>/email-logo.png. Called
// once from main before any send; mail clients block inline SVG, hence a PNG.
func SetLogoURL(frontendURL string) {
	logoURL = strings.TrimRight(frontendURL, "/") + "/email-logo.png"
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// inline escapes s, then styles `code` spans and bare URLs.
func inline(s string) string {
	s = htmlEscaper.Replace(s)
	s = codeRE.ReplaceAllString(s, `<code style="background:`+colorPage+`;padding:1px 5px;border-radius:4px;font-family:Consolas,Menlo,monospace;font-size:13px">$1</code>`)
	return linkRE.ReplaceAllString(s, `<a href="$0" style="color:`+colorAccent+`;word-break:break-all">$0</a>`)
}

// htmlBody wraps the plain-text body in a branded card layout: "## " lines
// become section headings, "- " lines lists (with "[ ]"/"[x]" checkboxes),
// "Label: URL" lines buttons, a trailing "Unsubscribe: URL" a muted footer.
func htmlBody(brand, body string) string {
	var out strings.Builder
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n")), "\n")
	sectioned := strings.Contains(body, "\n"+headingPrefix) || strings.HasPrefix(body, headingPrefix)

	footer := ""
	if n := len(lines); n > 0 && strings.HasPrefix(lines[n-1], UnsubscribeFooterPrefix) {
		footer = strings.TrimPrefix(lines[n-1], UnsubscribeFooterPrefix)
		lines = lines[:n-1]
	}

	var para []string // consecutive plain lines, flushed as one paragraph
	inList, first := false, true
	flushPara := func() {
		if len(para) == 0 {
			return
		}
		style := "margin:0 0 12px;"
		if first && sectioned {
			style = "margin:0 0 20px;font-size:20px;line-height:1.35;font-weight:700;"
		}
		out.WriteString(`<p style="` + style + `">` + strings.Join(para, "<br>") + `</p>`)
		para, first = nil, false
	}
	closeList := func() {
		if inList {
			out.WriteString("</ul>")
			inList = false
		}
	}
	listItem := func(content string) {
		if !inList {
			out.WriteString(`<ul style="margin:0 0 12px;padding:0;list-style:none">`)
			inList = true
		}
		out.WriteString(`<li style="margin:0 0 6px;padding:0 0 0 20px;position:relative">` + content + `</li>`)
	}

	for i, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		switch {
		case line == "":
			flushPara()
			closeList()
		case strings.HasPrefix(line, headingPrefix):
			flushPara()
			closeList()
			spacing := "margin:28px 0 10px;padding-top:20px;border-top:1px solid " + colorRule + ";"
			if i == 0 {
				spacing = "margin:0 0 10px;"
			}
			out.WriteString(`<h2 style="` + spacing + `font-size:13px;letter-spacing:.06em;text-transform:uppercase;color:` + colorAccent + `">` + inline(strings.TrimPrefix(line, headingPrefix)) + `</h2>`)
			first = false
		case strings.HasPrefix(line, noteIndent):
			// Indented continuation of the previous list item (the student's note).
			flushPara()
			out.WriteString(`<div style="margin:-2px 0 8px 20px;font-size:13px;color:` + colorMuted + `;font-style:italic">` + inline(strings.TrimSpace(line)) + `</div>`)
		case strings.HasPrefix(line, bulletPrefix):
			flushPara()
			listItem(bullet(strings.TrimPrefix(line, bulletPrefix)))
		case progressRE.MatchString(line):
			flushPara()
			closeList()
			out.WriteString(progress(progressRE.FindStringSubmatch(line)))
		case labelLinkRE.MatchString(line):
			flushPara()
			closeList()
			m := labelLinkRE.FindStringSubmatch(line)
			out.WriteString(button(m[1], m[2]))
		case strings.HasSuffix(line, ":") && !strings.Contains(line, "://"):
			flushPara()
			closeList()
			out.WriteString(`<div style="margin:14px 0 6px;font-size:13px;font-weight:700;color:` + colorMuted + `">` + inline(line) + `</div>`)
		case strings.HasSuffix(line, "?"):
			flushPara()
			closeList()
			out.WriteString(`<div style="margin:0 0 12px;padding:10px 14px;border-left:4px solid ` + colorAccent + `;background:` + colorPage + `;border-radius:0 8px 8px 0;font-size:16px">` + inline(line) + `</div>`)
		default:
			closeList()
			para = append(para, inline(line))
		}
	}
	flushPara()
	closeList()

	header := `<span style="font-size:22px;font-weight:700;color:` + colorAccent + `;vertical-align:middle">` + htmlEscaper.Replace(brand) + `</span>`
	if logoURL != "" {
		header = `<img src="` + logoURL + `" width="44" height="44" alt="" style="vertical-align:middle;margin-right:12px;border-radius:10px">` + header
	}
	foot := ""
	if footer != "" {
		foot = `<div style="margin-top:24px;padding-top:16px;border-top:1px solid ` + colorRule + `;font-size:12px;line-height:1.5;color:` + colorMuted + `">` +
			`You are receiving this because you turned on this email in ` + htmlEscaper.Replace(brand) + `. ` +
			`<a href="` + htmlEscaper.Replace(footer) + `" style="color:` + colorMuted + `;text-decoration:underline">` + unsubscribeText + `</a></div>`
	}
	return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head>` +
		`<body style="margin:0;background:` + colorPage + `;font-family:Arial,Helvetica,sans-serif">` +
		`<div style="max-width:560px;margin:0 auto;padding:16px">` +
		`<div style="padding:8px 4px 16px">` + header + `</div>` +
		`<div style="background:` + colorCard + `;border:1px solid ` + colorRule + `;border-radius:14px;padding:24px 20px;font-size:15px;line-height:1.6;color:` + colorInk + `">` +
		out.String() + foot + `</div></div></body></html>`
}

// bullet renders a list item body: a leading "[ ]"/"[x]" becomes a checkbox glyph.
func bullet(s string) string {
	switch {
	case strings.HasPrefix(s, checkOpen):
		return checkbox(glyphOpen, colorMuted) + inline(strings.TrimPrefix(s, checkOpen))
	case strings.HasPrefix(s, checkDone):
		return checkbox(glyphDone, colorAccent) + inline(strings.TrimPrefix(s, checkDone))
	}
	return `<span style="position:absolute;left:4px;color:` + colorAccent + `">&bull;</span>` + inline(s)
}

func checkbox(glyph, color string) string {
	return `<span style="position:absolute;left:0;color:` + color + `;font-size:16px">` + glyph + `</span>`
}

// progress renders "Day N: X of Y planned items done today." as a label with a bar.
func progress(m []string) string {
	done, _ := strconv.Atoi(m[2])
	total, _ := strconv.Atoi(m[3])
	pct := 0
	if total > 0 {
		pct = done * 100 / total
	}
	return fmt.Sprintf(`<div style="margin:0 0 10px"><div style="font-size:14px;margin-bottom:6px"><b>%s</b> &middot; %d of %d planned items done today</div>`+
		`<div style="height:8px;background:%s;border-radius:4px"><div style="width:%d%%;height:8px;background:%s;border-radius:4px"></div></div></div>`,
		htmlEscaper.Replace(m[1]), done, total, colorTrack, pct, colorAccent)
}

// button renders a "Label: URL" line as a call-to-action button.
func button(label, url string) string {
	return `<p style="margin:0 0 14px"><a href="` + htmlEscaper.Replace(url) + `" style="display:inline-block;padding:10px 18px;background:` + colorAccent +
		`;color:#FFFFFF;text-decoration:none;border-radius:8px;font-weight:700;font-size:14px">` + inline(label) + `</a></p>`
}
