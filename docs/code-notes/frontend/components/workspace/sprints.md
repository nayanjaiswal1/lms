# frontend/components/workspace/sprints

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## close-sprint-dialog.tsx

### `export function CloseSprintDialog({ workspaceId, sprintId, nextSprints, open, onOpenCha...`

design §11: unfinished items never silently disappear on close — the
manager must pick carry-over (to a still-planned sprint) or backlog.
