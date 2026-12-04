# frontend/lib/algo-visualizer/core

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## ast.ts

### `export type Stmt =`

Shared AST every language front-end (languages/python, languages/javascript, …)
must produce. The interpreter only ever walks these node shapes, so adding a
new language front-end never touches core/interpreter.ts.

### `| { type: "FunctionDef"; name: string; params: string[]; defaults?: Record<string, Expr...`

`defaults` maps a parameter name to its default expression (evaluated per call).

## auto-driver.ts

### `function splitParams(raw: string): string[] {`

Split on commas that are not inside brackets/parens.

### `function parseParams(raw: string): Param[] {`

Required parameters only (no default), minus self/cls.

### `function hasDriver(code: string, language: LanguageId): boolean {`

A run needs something that calls the code: any top-level statement with a call counts.

### `export function withDriver(code: string, language: LanguageId): string {`

Custom code with no call would run to nothing: append a driver that builds the class and calls the
first method (or function) with random arguments chosen from its type hints / parameter names.

## call-stack.ts

### `export function callTreeAt(steps: Step[], index: number): CallNode[] {`

Every call seen up to `index`, in call order; the call running at `index` is marked active.
Args come from the call's first step, so they show the arguments rather than later locals.

### `export function isRecursive(steps: Step[]): boolean {`

True when a call starts while an earlier call of the same function is one of its ancestors.

## comment-blocks.ts

### `end: number;`

1-based, inclusive

### `export function commentBlocks(lines: string[], language: LanguageId): CommentBlock[] {`

Runs of whole-line comments, plus Python docstrings / JS block comments, as 1-based line ranges.

## editor-keys.ts

### `export function applyEditKey(k: EditKey, s: EditState, language: LanguageId): EditState...`

Code-editor shortcuts for the textarea: Tab / Shift+Tab (indent / outdent the selected lines),
Enter (keep indentation, deepen after an opener), Ctrl/Cmd+/ (toggle line comments).
Returns the new state, or null when the key is not an editor shortcut.

## format-code.ts

### `function braceDelta(line: string): { lead: number; net: number } {`

Brackets on a line, ignoring strings and // comments: how many closers lead it, and the net depth change.

### `function rescalePython(rows: string[], verbatim: boolean[]): string[] {`

Python keeps its structure but is rescaled to 4-space steps (2-space or 8-space input becomes 4).
Rows inside a triple-quoted string are string content and are left untouched.

### `function indentJs(rows: string[]): string[] {`

JS is re-indented by bracket depth.

### `function allowedBlanks(language: LanguageId, prev: string, next: string): number {`

How many blank rows may sit between two code rows: none right after an opener or before a closer,
one elsewhere, two in Python where a top-level statement follows an indented block (PEP 8).

### `export function formatCode(code: string, language: LanguageId): string {`

Whitespace-only formatter: trims, rescales/re-indents, and removes surplus blank lines.

## format.ts

### `function formatInstance({ __class__: cls, ...fields }: Record<string, unknown>): string {`

Instances arrive as `{ __class__, ...fields }` (see cloneValue in core/values.ts).

## interpreter.ts

### `enclosing?: Frame; // lexical parent for nested defs (closure reads)`

class defining the running method, for super()

### `fns?: Map<string, { fn: FunctionDefNode; scope: Frame }>; // nested defs bound in this ...`

lexical parent for nested defs (closure reads)

### `}`

nested defs bound in this frame

### `function* callFunction(`

ponytail: defaults are evaluated per call in the caller's frame (Python evaluates once at def time)

## narrate.ts

### `export function classifyStructure(steps: Step[], name: string): StructureKind {`

Classifies a variable's whole trace history: one that only ever grows or
shrinks at its tail is a stack; one that also touches its head (unshift or
front-removal) is a queue; anything else — in-place mutation, arbitrary
insert/remove — is a plain array (sorting/searching's bar-chart view).

### `export function narrateStep(`

Best-effort plain-English caption for a step, derived purely from the
locals diff (no changes to the trace schema) — falls back to the source
line itself when nothing structural changed on this step.

## pointer-detect.ts

### `export const POINTER_COLORS = [`

Stable across the 8 habit-color tokens already defined in globals.css —
reused here instead of inventing new pointer-only colors.

## types.ts

### `depth: number;`

Call depth of the running frame (0 = module level) — lets the UI rebuild the call stack.

### `callId: number;`

Unique id of the running call and of its caller (null at module level) — lets the UI draw the recursion tree.

### `outputLen: number;`

Number of stdout lines emitted so far, as of this step — lets the UI
reveal output progressively instead of dumping it all at once.

### `floorMod: boolean;`

Python's `%` floors toward -infinity; JS's `%` truncates toward zero.

## values.ts

### `function cloneValue(v: PyValue, seen: Set<object>): unknown {`

`seen` holds the containers on the current path so a cyclic structure
(node.next pointing back) is cut instead of recursing forever.
