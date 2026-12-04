# frontend/app/(app)/labs/sessions/[sessionId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## lab-session-router.tsx

### `missionTitle?: string`

Set for orgs on the mission debug UI: the lab title shown on the build screen.

## loading.tsx

### `export default function LabSessionLoading() {`

LabEnvironment is a full-viewport workspace (terminal/editor/instructions
panes), not a list/form page — a single full-height block is the honest
shape here rather than guessing at an internal pane layout that can vary
per lab type.

## page.tsx

### `const kindBlock = sessionResponse[lab.lab_type as keyof LabKindBlocks]`

The kind block is keyed by lab_type in the response (only kind labs have one).
