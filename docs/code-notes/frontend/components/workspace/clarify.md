# frontend/components/workspace/clarify

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## answer-form.tsx

### `export function AnswerForm({ workspaceId, question, onAnswered }: AnswerFormProps) {`

Owner answers any time, or can defer straight to "you decide" (an
assumption, no answer text needed). A non-owner manager can only mark a
question as an assumption, and only once it's sat unanswered ≥5 days
(contract-phase3.md AnswerQuestion — ErrTooEarly otherwise).

## gaps-panel.tsx

### `export function GapsPanel({ workspaceId }: GapsPanelProps) {`

Manager+ only AI panel — caller (requirement/page.tsx) already gates
rendering by role; this component doesn't re-check since useProjectRole
isn't needed once the parent has decided to render it. Cached server-side
(workspace_ai_cache), so re-clicking "Check for gaps" is cheap.

## question-composer.tsx

### `export function QuestionComposer({ workspaceId, onAsked, onViewThread }: QuestionCompos...`

Member+ compose box for the requirement Q&A. Debounced similarity check
runs on every keystroke (04-frontend.md §7 "Already asked — view thread")
— wired into the textarea's onChange, not a useEffect watcher.

## question-thread.tsx

### `export function QuestionThread({ workspaceId, initialPage }: QuestionThreadProps) {`

Owns the Q&A list's state so a freshly-asked question appears instantly
(composed here rather than router.refresh()-ing the whole page) and so
"Already asked — view thread" can scroll straight to it.
