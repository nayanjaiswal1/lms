# frontend/lib/algo-visualizer

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## highlight.ts

### `export function tokenizeLine(line: string, language: LanguageId): Token[] {`

Regex-based tokenizer, not a real parser — good enough for the two toy
languages this visualizer supports, avoids pulling in a highlighting
library for two keyword sets.
