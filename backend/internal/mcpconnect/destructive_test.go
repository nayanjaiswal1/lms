package mcpconnect

import (
	"strings"
	"testing"
)

// Every tool that deletes or clears data must demand explicit confirmation.
func TestDeletingToolsAreDestructive(t *testing.T) {
	for _, tool := range tools {
		deletes := strings.HasPrefix(tool.Name, "delete_") || strings.HasPrefix(tool.Name, "clear_")
		if deletes && !tool.Destructive {
			t.Errorf("%s deletes data but is not marked Destructive", tool.Name)
		}
		if tool.Destructive {
			props, _ := advertisedSchema(tool)["properties"].(map[string]any)
			if _, ok := props[confirmArg]; !ok {
				t.Errorf("%s does not advertise %q", tool.Name, confirmArg)
			}
		}
	}
}
