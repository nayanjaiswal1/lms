package mcpconnect

import (
	"os"
	"strings"
	"testing"
)

// docs/ai-connector.md's tool table must list every tool (and every action of
// a grouped tool) with its scope, permission and logged operation name, so the
// doc cannot silently drift from toolSpecs.
func TestToolsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../../docs/ai-connector.md")
	if err != nil {
		t.Fatalf("read doc: %v", err)
	}
	for _, s := range toolSpecs {
		for _, a := range s.actions() {
			tl, _ := findTool(a.Op)
			perm := "`" + tl.Permission + "`"
			switch tl.Permission {
			case permActiveMember:
				perm = "any active member"
			case "content.wiki":
				perm = "`content.wiki` or project-workspace member"
			}
			row := "| `" + s.Name + "` | `" + tl.Scope + "` | " + perm + " | "
			if a.Key != "" {
				row = "| `" + s.Name + "` `" + a.Key + "` | `" + tl.Scope + "` | " + perm + " | `" + a.Op + "`: "
			}
			if !strings.Contains(string(doc), row) {
				t.Errorf("docs/ai-connector.md tool table is missing or wrong for %s %s (want a row starting %q)", s.Name, a.Key, row)
			}
		}
	}
}
