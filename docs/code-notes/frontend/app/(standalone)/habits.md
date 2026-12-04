# frontend/app/(standalone)/habits

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function updateHabitAppearanceAction(`

Partial update — only the fields present in the body change; the color
picker still calls updateHabitColorAction above for exactly that reason.

## page.tsx

### `<HabitBoard initialCompletions={view.completions} initialHabits={view.habits} key={mont...`

Keyed by month so switching months remounts with fresh state instead
of a stale local edit from the previous month leaking through.
