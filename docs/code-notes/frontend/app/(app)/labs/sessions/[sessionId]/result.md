# frontend/app/(app)/labs/sessions/[sessionId]/result

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const Debrief = session.status === "completed" ? LAB_KIND_DEBRIEFS[lab.lab_type] : unde...`

Kind labs (debug, ...) add a debrief once the session is completed.

### `const activity =`

Mission attempts (new debug UI) also show what was recorded about them.
