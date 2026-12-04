# frontend/app/(app)/labs/[labId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function requestLabHintAction(`

idempotencyKey is derived per (session, task, next level) by the caller so a
double-click / retry replays the same result instead of burning two levels.

### `export async function reviewLabWriteupAction(`

Reads INCIDENT.md from the student's workspace server-side and scores it
against the lab's rubric (429 after 3 reviews, 503 when the AI is down).

### `export async function startMissionAction(`

Mission mode: starts the clock (the session keeps its full budget, counted from now).
