# frontend/lib/algo-visualizer

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## highlight.ts

### `export function tokenizeLine(line: string, language: LanguageId): Token[] {`

Regex-based tokenizer, not a real parser — good enough for the two toy
languages this visualizer supports, avoids pulling in a highlighting
library for two keyword sets.

## core/types.ts

### `export interface OpCounts {`

`compares`: comparison operators evaluated. `writes`: assignments to a list item. `swaps`: two list items assigned in
one statement (`a[i], a[j] = a[j], a[i]`). A swap written with a temporary variable counts as writes only.

## core/call-stack.ts

### `export function callStackAt(steps: Step[], index: number): StackFrame[] {`

The open calls at a step, innermost first, each at the line it last ran.
