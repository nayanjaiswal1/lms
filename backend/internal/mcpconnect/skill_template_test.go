package mcpconnect

import (
	"os"
	"regexp"
	"testing"
)

// Every tool the exported skill tells an agent to call must be published: in /mcp (toolSpecs) or /mcp/public (publicTools).
func TestSkillTemplateToolsExist(t *testing.T) {
	src, err := os.ReadFile("../../../frontend/lib/paths/skill-template.ts")
	if err != nil {
		t.Fatalf("read template: %v", err)
	}
	known := map[string]bool{}
	for _, s := range toolSpecs {
		known[s.Name] = true
	}
	for _, name := range PublicToolNames() {
		known[name] = true
	}
	// tool mentions are written name(...) in the template; see its header comment
	mentions := regexp.MustCompile(`\b([a-z]+(?:_[a-z]+)+)\(`).FindAllStringSubmatch(string(src), -1)
	if len(mentions) == 0 {
		t.Fatal("template names no tools: the check is not looking at the right text")
	}
	for _, m := range mentions {
		if !known[m[1]] {
			t.Errorf("skill template calls %q, which is not a registered MCP tool", m[1])
		}
	}
}
