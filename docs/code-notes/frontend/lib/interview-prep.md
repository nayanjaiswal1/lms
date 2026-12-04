# frontend/lib/interview-prep

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function createPrepPlanAction(`

The form collects one free-text field; this resolves it into the
structured body the backend expects. modeOverride is only ever set from an
explicit "switch mode" click — otherwise the mode is always re-derived
from the text server-side, never trusted from the client, since the text
(and therefore the correct mode) can change after any client-side guess.

## classify.ts

### `const JD_SIGNAL_PATTERN =`

Heuristic-only, no LLM call — keeps quick-mode creation at the same cost it
always had (one question-generation call, nothing else). Short, single-line
input with no JD-shaped language reads as "just a topic" (quick); anything
longer or role/JD-shaped goes through the full extraction flow (targeted).
