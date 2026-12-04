# frontend/components/highlights

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## explanation-panel.tsx

### `const { selected_text: selectedText, explanation: explanationText } = explanation`

Captured as plain strings (not read off `explanation` inside the
closure below) because TS can't carry the `if (!explanation) return
null` narrowing into a nested `function` declaration.

### `<div className="min-h-0 flex-1 overflow-y-auto">`

Selected text + explanation — the only unbounded-length part
(explanation.explanation is LLM-generated), so this is the one
section that scrolls; header/note/footer stay put and reachable
instead of getting pushed off-screen by a long explanation.

## highlight-popup.tsx

### `alreadySaved: boolean`

True when this exact selection was already saved for revision elsewhere
on the page. Only changes the Save/Update label + icon and the note
indicator line below — the card's theme stays identical either way.
The place a user should visually recognize "I've flagged this before" is
the inline mark left on the sentence itself, not this popup.

### `export function HighlightPopup({`

Portaled to <body> and positioned absolute (not fixed) using document-
relative coordinates (anchor.top/left already include scrollY/scrollX —
see HighlightProvider) — so the popup scrolls along with the selected text
instead of staying pinned to the viewport while the page moves under it.
translate-x-[-50%] centres the popup on the anchor midpoint.
translate-y-[calc(-100%-8px)] lifts it fully above the selection with 8px gap.

## highlight-provider.tsx

### `initialHighlights?: Highlight[]`

Pre-fetched server-side so re-selecting already-highlighted text shows
its saved state immediately instead of only after a round-trip.

### `moduleTitle: string`

Passed through to the Explanation panel's "Copy prompt" button, which
copies a context blob for the student's own connected AI.

### `function findSegmentAnchor(range: Range, text: string): { segmentIndex: number; occurre...`

Finds which lesson segment a selection landed in (nearest ancestor with
data-segment-index, set by LessonHtml) and which occurrence — 0-based, in
document order — of the selected text within that segment's rendered text
the selection is. Together these disambiguate a sentence that repeats
elsewhere in the lesson from the specific instance the user picked; without
them a saved highlight can only be matched back by text, which lights up
every identical sentence on reload instead of just the one selected.

### `export function HighlightProvider({`

Wraps any reading surface and enables the highlight flow.
Do NOT mount on assessment attempt pages — AI assist during a live exam is cheating.
Lesson notes and this highlight explain popup/panel are independent
floating overlays rendered over the same lesson content. They share the `lessonPanel` URL param (read
here via nuqs, written by LessonNotes) as a single slot: the popup/panel
below only renders while Notes isn't open, matching this codebase's
URL-driven-modal-state convention instead of a one-off React state/context
just for this.

### `if ((e.target as HTMLElement).closest('[role="dialog"]')) return`

Selecting the AI's own answer text (e.g. to copy a phrase) fires this same
mouseup, since the floating panels render as descendants of this wrapper —
without this guard it would swap the open explanation for a new selection
popup instead of leaving the panel alone. LessonFloatingPanel's root marks
itself role="dialog" for exactly this check.

### `if ((e.target as HTMLElement).closest("[data-no-highlight]")) return`

Knowledge Check questions are graded — AI explain on them would leak answers.

### `const rect = {`

Stored as document-relative (not viewport-relative) coordinates so the
popup — positioned absolute, not fixed — stays glued to the selected
text as the page scrolls instead of staying put in the viewport.

### `const contextSnippet = captureContextFromSelection(text.trim())`

Capture the surrounding paragraph text and the current page path at
selection time — stored with the highlight so the saved-highlights page
can show context and navigate back without re-fetching the source.

### `if (e.target !== e.currentTarget) return`

Only relevant when this wrapper div itself is the focused element
(role="button" for a11y linting, since it has onMouseUp) — Enter/Space
there would otherwise scroll the page like a native button press.
Keydown events bubble from every descendant, including any <textarea>
in the lesson body or in the notes/ask-AI/explanation panels rendered
below; without this check, typing a space in any of them bubbled up
here and got preventDefault()-ed before the textarea could insert it.

### `}`

Text selection is only triggered by mouseUp; keyboard selection support would require
accessing the user's selection object, which is the same as the mouseUp handler

### `key={selection.text}`

Remounts per distinct selection so the note textarea's local
state (seeded from initialNote) resets instead of leaking the
previous selection's note into a newly selected sentence.

## mermaid-diagram.tsx

### `const LIGHT_THEME_VARIABLES = {`

Literal colors matching MindForge's design tokens (globals.css), not CSS
var() references — Mermaid's theme engine runs real color math (lighten/
darken via khroma) on these strings at init time, which throws on an
unresolvable `var(--x)` reference. Two static palettes, swapped on
resolvedTheme, is the correct way to theme it; a live CSS variable is not.

### `const THEME_CSS = '`

Rounded nodes, thinner lines, no drop shadow — reads as one clean diagram
instead of mermaid's boxy stock look. Plain CSS, not consumed by khroma,
so literal-vs-var() doesn't matter here.

### `export function MermaidDiagram({ chart }: MermaidDiagramProps) {`

Mermaid is loaded on demand via a plain dynamic import — only explanations
the AI decided actually warrant a flowchart include a `chart`, so most
explanations never pull this in at all. securityLevel "strict" sanitizes
node labels, since the diagram source is LLM-generated text.

### `console.error("MermaidDiagram: render failed", err)`

AI-generated Mermaid syntax occasionally fails to parse —
the explanation text still stands alone, so drop the diagram
silently instead of showing a broken box. Logged so a real bug in
the theme config (vs. bad AI output) is still catchable in devtools.
