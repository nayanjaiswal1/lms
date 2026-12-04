# frontend/app/(app)/workspaces/[id]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## workspace-tabs.tsx

### `{ href: ROUTES.workspaceSprints(workspaceId), label: "Sprints", Icon: Rocket, exact: fa...`

Phase 5 — Sprints only shows once the project has sprints turned on
(redirect-to-home is the page's own guard for a direct link visit).
