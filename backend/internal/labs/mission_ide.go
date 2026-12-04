package labs

import (
	"context"
	"fmt"
	"strings"
)

const missionIDESettings = `{
  "workbench.activityBar.location": "hidden",
  "workbench.statusBar.visible": false,
  "workbench.layoutControl.enabled": false,
  "editor.minimap.enabled": false,
  "editor.scrollBeyondLastLine": false,
  "editor.fontSize": 13,
  "breadcrumbs.enabled": false,
  "workbench.tree.indent": 12,
  "explorer.compactFolders": false,
  "files.readonlyInclude": {"**/evidence/**": true, "**/TICKET.md": true}
}`

const ideWorkspaceSettingsPath = "/home/labuser/work/.vscode/settings.json"

const mergeIDESettingsScript = `python3 -c 'import json,sys; p="` + ideWorkspaceSettingsPath + `"; d=json.load(open(p)); d.update(json.load(sys.stdin)); json.dump(d,open(p,"w"),indent=2)'`

func (s *Service) applyMissionIDESettings(ctx context.Context, containerID string) error {
	_, stderr, exitCode, err := s.container.ExecStdin(ctx, containerID, mergeIDESettingsScript, []byte(missionIDESettings), SetupScriptTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.Service.applyMissionIDESettings: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.Service.applyMissionIDESettings: exited %d: %s", exitCode, strings.TrimSpace(stderr))
	}
	return nil
}
