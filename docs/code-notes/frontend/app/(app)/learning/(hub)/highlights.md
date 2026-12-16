# frontend/app/(app)/learning/(hub)/highlights

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## highlight-list.tsx

### `function ContextBlock({ highlight }: { highlight: Highlight }) {`

Renders the context_snippet with the selected_text visually marked inside it.
Falls back to just the selected text when no snippet was captured.

### `const lower = snippet.toLowerCase()`

Find the selected text within the snippet (case-insensitive).

### `return (`

Selected text not found in snippet — show both separately.
