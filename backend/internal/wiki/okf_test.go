package wiki

import (
	"encoding/json"
	"github.com/mindforge/backend/internal/testdomain"
	"strings"
	"testing"
	"time"
)

func TestOKFRoundTrip(t *testing.T) {
	const md = "# Title\n\nSome **bold** and *italic* and `code` text with a [link](https://" + testdomain.Domain + ").\n\n- item one\n- item two\n\n```go\nfmt.Println(\"hi\")\n```\n"

	content, err := markdownToTiptap(md)
	if err != nil {
		t.Fatalf("markdownToTiptap: %v", err)
	}

	rendered, err := tiptapToMarkdown(content, nil)
	if err != nil {
		t.Fatalf("tiptapToMarkdown: %v", err)
	}

	for _, want := range []string{"# Title", "**bold**", "*italic*", "`code`", "[link](https://" + testdomain.Domain + ")", "- item one", "- item two", "```go", "fmt.Println"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("round-tripped markdown missing %q, got:\n%s", want, rendered)
		}
	}
}

func TestOKFFrontmatterRoundTrip(t *testing.T) {
	p := Page{
		Title:     "Customer Orders",
		Status:    "published",
		UpdatedAt: time.Date(2026, 6, 20, 22, 53, 5, 0, time.UTC),
		Content:   json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hello"}]}]}`),
	}

	out, err := ToOKFMarkdown(p, nil, ActorForUser("u1"), nil)
	if err != nil {
		t.Fatalf("ToOKFMarkdown: %v", err)
	}
	for _, want := range []string{"type: Wiki Page", "title: Customer Orders", "status: stable", "generated:", "human:u1"} {
		if !strings.Contains(out, want) {
			t.Errorf("frontmatter missing %q, got:\n%s", want, out)
		}
	}

	title, status, meta, content, err := FromOKFMarkdown(out)
	if err != nil {
		t.Fatalf("FromOKFMarkdown: %v", err)
	}
	if title != p.Title {
		t.Errorf("title = %q, want %q", title, p.Title)
	}
	if status == nil || *status != "published" {
		t.Errorf("status = %v, want published", status)
	}
	if !strings.Contains(string(content), `"text":"hello"`) {
		t.Errorf("content lost the paragraph text, got %s", content)
	}
	_ = meta
}

func TestOKFAgentAttributionSurvivesReRead(t *testing.T) {
	meta, err := json.Marshal(map[string]any{
		"generated": map[string]any{"by": "agent:test", "at": "2026-06-20T22:53:05Z"},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := Page{
		Title:       "Agent-written page",
		Status:      "published",
		UpdatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Content:     json.RawMessage(`{"type":"doc","content":[{"type":"paragraph"}]}`),
		OKFMetadata: meta,
	}

	out, err := ToOKFMarkdown(p, nil, ActorForUser("some-other-human"), nil)
	if err != nil {
		t.Fatalf("ToOKFMarkdown: %v", err)
	}
	if !strings.Contains(out, "agent:test") {
		t.Errorf("frontmatter should attribute generated.by to %q, got:\n%s", "agent:test", out)
	}
	if strings.Contains(out, "some-other-human") {
		t.Errorf("frontmatter should not fall back to the default actor when a generated override is stored, got:\n%s", out)
	}
}

func TestOKFDeprecatedStatusStaysPublished(t *testing.T) {
	md := "---\ntype: Wiki Page\ntitle: Old process\nstatus: deprecated\n---\n\nSuperseded.\n"
	_, status, meta, _, err := FromOKFMarkdown(md)
	if err != nil {
		t.Fatalf("FromOKFMarkdown: %v", err)
	}
	if status == nil || *status != "published" {
		t.Errorf("native status = %v, want published (deprecated must stay visible)", status)
	}
	var m map[string]any
	if err := json.Unmarshal(meta, &m); err != nil {
		t.Fatal(err)
	}
	if m["status"] != "deprecated" {
		t.Errorf("okf_metadata status = %v, want \"deprecated\" preserved for the next read", m["status"])
	}
}

func TestLinkedPageID(t *testing.T) {
	tree := []PageTreeNode{{ID: "p1", Slug: "intro", Children: []PageTreeNode{{ID: "p2", Slug: "setup"}}}}
	idx := PagePathIndex(tree)
	cases := map[string]string{
		"/wiki/eng/intro":        "p1",
		"/wiki/eng/intro/setup/": "p2",
		"https://" + testdomain.Domain + "/wiki/eng/intro/setup?x=1#h": "p2",
		"/wiki/eng/edit/intro/setup":                                   "p2",
		"/wiki/other/intro":                                            "",
		"/wiki/eng/setup":                                              "",
		"https://example.com/p1":                                       "",
	}
	for href, want := range cases {
		if got := LinkedPageID(href, "eng", idx); got != want {
			t.Errorf("LinkedPageID(%q) = %q, want %q", href, got, want)
		}
	}
}

func TestOKFRoundTripTablesTasksImagesStrike(t *testing.T) {
	const md = "| Name | Role |\n| --- | --- |\n| Ada | a\\|b |\n\n- [x] shipped\n- [ ] pending\n\n![diagram](https://" + testdomain.Domain + "/d.png)\n\nOld ~~text~~ here.\n"

	content, err := markdownToTiptap(md)
	if err != nil {
		t.Fatalf("markdownToTiptap: %v", err)
	}
	for _, want := range []string{`"type":"table"`, `"type":"tableHeader"`, `"type":"tableCell"`, `"type":"taskList"`, `"checked":true`, `"checked":false`, `"type":"image"`, `"type":"strike"`} {
		if !strings.Contains(string(content), want) {
			t.Errorf("TipTap JSON missing %s:\n%s", want, content)
		}
	}

	rendered, err := tiptapToMarkdown(content, nil)
	if err != nil {
		t.Fatalf("tiptapToMarkdown: %v", err)
	}
	for _, want := range []string{"| Name | Role |", "| --- | --- |", "| Ada | a\\|b |", "- [x] shipped", "- [ ] pending", "![diagram](https://" + testdomain.Domain + "/d.png)", "~~text~~"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("round-tripped markdown missing %q, got:\n%s", want, rendered)
		}
	}
}
