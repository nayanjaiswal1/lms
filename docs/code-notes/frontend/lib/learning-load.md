# frontend/lib/learning-load

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function getLearningLoadAction(): Promise<ActionResult<LearningLoad>> {`

Read at click time, so the count is current when the learner decides.

### `export async function setFocusRemindersAction(on: boolean): Promise<ActionResult> {`

"Don't show this again" / turn the reminder back on; saved on the account (ui_prefs.focus_nudge).

## load.ts

### `export type LoadItemKind = "course" | "path";`

What counts as "in progress" for the too-many-at-once reminder. Shared by the enroll/follow
dialog (via getLearningLoadAction) and the dashboard note, so both count the same things.

### `pause: "archive" | "untrack" | null;`

Owned paths archive (and reactivate later); subscribed paths untrack. Both keep progress. Courses can't pause.

### `items: LoadItem[];`

Nearest to done first.

### `remind: boolean;`

False once the learner chose "Don't show this again" (ui_prefs.focus_nudge = "off").

### `export function wouldOverload(load: LearningLoad): boolean {`

Starting one more would go past the limit.

### `export function isOverloaded(load: LearningLoad): boolean {`

Already past the limit (dashboard note).

## server.ts

### `export async function fetchFocusRemind(): Promise<boolean> {`

False once the learner chose "Don't show this again".

### `export async function fetchLearningLoad(): Promise<LearningLoad> {`

Everything the learner has in progress plus whether they still want the reminder. Paths off → courses only.

## use-focus-check.ts

### `title: string;`

What is about to be added, e.g. the course title.

### `verb: string;`

Verb on the confirm button: "Enroll", "Follow", "Start".

### `export function useFocusCheck() {`

Asks "add one more?" before a learner starts something new while already past
FOCUS_IN_PROGRESS_LIMIT. `confirm` resolves true to go ahead; it never blocks: a failed
check, reminders turned off, or "… anyway" all resolve true. Render <FocusCheckDialog {...dialog} />.
