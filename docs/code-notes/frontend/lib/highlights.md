# frontend/lib/highlights

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## context.ts

### `const BLOCK_TAGS = new Set(["p", "li", "h1", "h2", "h3", "h4", "h5", "blockquote", "td"...`

Utilities for capturing surrounding context from a browser text selection.
Called client-side at mouseup time so the context is captured fresh.

### `export function captureContextFromSelection(selectedText: string): string {`

chars before and after the selection
captureContextFromSelection extracts the surrounding paragraph text for a
selection that is already live in the browser. Returns a trimmed snippet
with ellipsis markers where the snippet was cut short.

### `let node: Node | null = range.commonAncestorContainer`

Walk up from the anchor node to the nearest block-level element.

### `if (idx === -1 || blockText.length <= selectedText.length + 40) {`

If the selected text fills most of the block, return the block as-is.

## mark-html.ts

### `function findOccurrences(text: string, needle: string): number[] {`

All non-overlapping case-insensitive occurrences of `needle` in `text`, in order.

### `export function markHighlightsInHtml(html: string, highlights: Highlight[], segmentInde...`

Server-side (no client JS) overlay of previously saved highlights onto a
lesson's rendered HTML, so a returning student instantly sees what they
flagged before — hovering a mark shows its note via the native title tooltip.
Only saved_for_revision highlights are marked; highlights created just by
clicking "Explain" without saving aren't meant to persist as visible flags.
Runs on plain text segments only (splits out tags first) so it can never
match inside an attribute or corrupt the markup.
A highlight is anchored to the segment it was created in (position_start)
and which occurrence of its text within that segment it was (position_end,
0-based) — captured at selection time in use-highlight-flow.ts. Without
that anchor, matching purely on selected_text would mark every identical
sentence anywhere in the lesson. Highlights saved before anchoring existed
have position_start === null; those fall back to "first occurrence in this
segment" rather than being silently dropped.

### `.sort((a, b) => b.highlight.selected_text.length - a.highlight.selected_text.length)`

Longest text first so a highlighted phrase wins over a highlighted sub-phrase it contains.

### `if (marked === null && localIndex >= 0 && localIndex < positions.length) {`

Only the first highlight (by sort order) whose target occurrence
falls in this token gets visually wrapped, matching the original
one-mark-per-token contract — but every highlight's running count
still advances so later tokens stay correctly indexed.

## stop-words.ts

### `const STOP_WORDS = new Set([`

English stop words — a selection made up entirely of these carries no
meaning to highlight (e.g. just "the" or "and but"), so the popup is
suppressed rather than saving a useless highlight.

### `export function isMeaningfulSelection(text: string): boolean {`

True when the selection contains at least one non-stop-word — i.e. it's
worth showing the highlight popup for.
