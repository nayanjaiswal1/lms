# frontend/components/workspace/comments

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## comments-panel.tsx

### `export function CommentsPanel({ workspaceId, subjectType, subjectId, initialPage }: Com...`

Flat, unthreaded comment list shared by item detail's Discussion tab and
the requirement question thread (contract-phase3.md — both subject types
ride the same widened `comments` table, viewer read / member write).
