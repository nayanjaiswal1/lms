package captures

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// fakePDFToText puts a shell script named pdftotext first on PATH, so the
// output bounds can be tested without crafting a hostile PDF.
func fakePDFToText(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pdftotext"), []byte("#!/bin/sh\ncat >/dev/null\n"+script+"\n"), 0o755); err != nil {
		t.Fatalf("write fake pdftotext: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestExtractPDFTextBoundsOutput(t *testing.T) {
	// Three-byte runes, so the byte cap falls inside one. The script writes far
	// past the cap and must still exit cleanly (set -e fails it on a broken pipe).
	flood := "set -e\nyes '€€€€€€€€' | head -c 12000000"

	t.Run("stdout is truncated to valid UTF-8", func(t *testing.T) {
		fakePDFToText(t, flood)
		text, err := ExtractPDFText(context.Background(), []byte("%PDF-"))
		if err != nil {
			t.Fatalf("ExtractPDFText: %v", err)
		}
		if len(text) > maxExtractBytes || len(text) < maxExtractBytes-64 {
			t.Errorf("len(text) = %d, want just under %d", len(text), maxExtractBytes)
		}
		if !utf8.ValidString(text) {
			t.Error("text is not valid UTF-8")
		}
	})

	t.Run("stderr is truncated in the error", func(t *testing.T) {
		fakePDFToText(t, "("+flood+") >&2\nexit 1")
		_, err := ExtractPDFText(context.Background(), []byte("%PDF-"))
		if err == nil {
			t.Fatal("expected an error")
		}
		if n := len(err.Error()); n > maxPDFErrorBytes+200 {
			t.Errorf("len(err) = %d, want about %d at most", n, maxPDFErrorBytes)
		}
	})
}

func TestExtractHTML(t *testing.T) {
	page := `<html><head><title>  A Great Article  </title>
		<script>trackStuff();</script>
		<style>.x{color:red}</style>
	</head><body>
		<nav>Home About Contact</nav>
		<header>Site Header</header>
		<article><h1>Main Point</h1><p>This is the actual content worth reading.</p></article>
		<footer>Copyright 2024</footer>
	</body></html>`

	title, text := extractHTML(strings.NewReader(page))

	if title != "A Great Article" {
		t.Errorf("title = %q, want %q", title, "A Great Article")
	}
	if !strings.Contains(text, "Main Point") || !strings.Contains(text, "actual content worth reading") {
		t.Errorf("text missing expected article content: %q", text)
	}
	for _, chrome := range []string{"Home About Contact", "Site Header", "Copyright 2024", "trackStuff", "color:red"} {
		if strings.Contains(text, chrome) {
			t.Errorf("text should not contain chrome/script/style %q, got: %q", chrome, text)
		}
	}
}

func TestExtractHTMLNoTitle(t *testing.T) {
	title, text := extractHTML(strings.NewReader(`<html><body><p>Just a paragraph.</p></body></html>`))
	if title != "" {
		t.Errorf("title = %q, want empty", title)
	}
	if !strings.Contains(text, "Just a paragraph.") {
		t.Errorf("text = %q, want to contain the paragraph", text)
	}
}
