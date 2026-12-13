package mcpconnect

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/knowledge"
)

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

func TestKnowledgeLevelRangeMatchesSchema(t *testing.T) {
	want := fmt.Sprintf("level 0-%d", knowledge.LevelMax)
	if !strings.Contains(serverInstructions, want) {
		t.Errorf("server instructions do not say %q", want)
	}
	tl, ok := findTool("record_knowledge")
	if !ok {
		t.Fatal("record_knowledge tool not found")
	}
	if !strings.Contains(tl.Description, want) {
		t.Errorf("record_knowledge description does not say %q", want)
	}
}
