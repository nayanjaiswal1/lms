# frontend/components/diary

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## diary-analyze-review.tsx

### `text: string;`

Editable copy of highlight.text — only meaningful for task_new/buy_new,
where it becomes the captured task's title.

### `metadata: Record<string, string>;`

Editable copy of highlight.metadata (values stringified for <Input>) —
only meaningful for kind "habit". Coerced back to the field's real type
downstream by the habit entry form's own zod schema, same as a value
typed there directly.

### `export function resolveAnalyzeHighlights(items: ReviewItem[]): DiaryHighlight[] {`

Reduces the review's edited items to the highlight list AnalyzeApply
expects — only kept (checked) items, with any inline text/metadata edits
folded back in.

### `export function useAnalyzeReview() {`

Owns the review reducer + the preview AI call. DiaryEditor swaps its
lined-paper write area for <DiaryAnalyzeReviewPanel> in place while
state.status !== "closed" — opened by the "AI" button, independent of
Fix English (see DiaryEditor.handleAIReview).

## diary-calendar.tsx

### `entries: DiaryEntryPreview[];`

Entries within `month` (the page fetches exactly that range).

### `latest: CalendarMonth;`

The newest month navigation may reach (the month of today's entry).

### `basePath: string;`

The page the ?month= links stay on (/diary or /diary/<date>).

### `export function DiaryCalendar({ entries, month, latest, basePath }: DiaryCalendarProps) {`

Month calendar with entry-dot indicators — sits above the To-Do/Buy List
in the diary sidebar (see components/diary/diary-page-shell.tsx). A day
with an entry links straight to that day's editable entry; the arrows
step through months via ?month=.

## diary-editor.tsx

### `const draftKey = (entryId: string) => 'diary-draft-${entryId}';`

Keyed by entry id (unique per account and day), so drafts never leak between
accounts that share this browser.

### `}`

Storage unavailable (private mode, quota) — the debounced server save
still covers persistence, this is just a local safety net.
Nothing to clean up if storage was never written.

### `function renderHighlighted(content: string, highlights: DiaryHighlight[]): ReactNode[] {`

Renders content with highlight spans wrapped in <mark>. Highlights are
sorted and clipped defensively — the AI-produced offsets are trusted for
happy-path text but a stale/overlapping span must never crash the editor.

### `useEffect(() => {`

Crash-recovery draft only, not cross-device sync — server PATCH stays
the source of truth. Must be read after mount, not during render, so
SSR and the first client render match (no hydration mismatch on the
highlight mirror below) — same reasoning as Sidebar's collapsed state.

### `}`

Storage unavailable — nothing to restore.

### `}, [date, entryId]);`

Only ever run once per mounted date; initialContent is this effect's
baseline, not a dependency to react to.

### `function handleFixEnglish() {`

"Fix English": a standalone grammar/spelling diff — shows the AI's
proposed corrections span-by-span (nothing saved yet) and only writes
the resolved text once the writer confirms which spans to keep.

### `function handleAIReview() {`

"AI": the separate habit/task/goal detection pass, over whatever text is
currently on the page (independent of Fix English — run either, both,
or neither, in any order).

### `if (saveTimer.current) clearTimeout(saveTimer.current);`

Flush the pending debounced save first and save synchronously — Apply
reads the entry's saved content for its hash bookkeeping, and the
detected spans' offsets must still match what's on the server.

### `{content.endsWith("\n") ? " " : null}`

trailing newline padding so the last line's mirror height matches the textarea

## diary-fix-english-review.tsx

### `decisions: Record<number, boolean>;`

keyed by the del segment's index in `segments`; true = keep the "add"
replacement (default), false = reject it and keep the original "del" text.

### `export function resolveFixEnglishText(segments: FixEnglishSegment[], decisions: Record<...`

Reconstructs the final text: "same" segments pass through; each del/add
pair resolves to "add" (accepted, the default) or "del" (rejected).

### `}`

"add" segments are consumed by their preceding "del" — skip here.

### `export function useFixEnglishReview() {`

Owns the review reducer + the AI call. DiaryEditor swaps its lined-paper
write area for <DiaryFixEnglishReviewPanel> in place while state.status
!== "closed" — no modal, so the review sits exactly where the entry text was.

### `const accepted = state.decisions[i] ?? true;`

rendered alongside its preceding "del"

## diary-fonts.ts

### `export const diarySerif = Playfair_Display({`

Scoped to the diary view's paper theme only (see diary-theme.css) — body
text reuses --font-journal-sans (Hanken Grotesk, journal-fonts.ts) so we
don't load a second sans family for one feature.

## diary-goals-section.tsx

### `export function DiaryGoalsSection({ date, goals: initial }: DiaryGoalsSectionProps) {`

A goal IS a habit (see GoalStatus in internal/diary/models.go) — this
gives the diary page its own create/complete/remove affordances over the
same habit.Service endpoints the Habits page uses, so the writer never
has to leave the page to log a new intention or check one off.

### `function AddGoalRow({ onAdd }: AddGoalRowProps) {`

Deliberately minimal next to AddHabitInline's full dialog (type/custom
fields/weekday picker) — the diary strip only ever needs a name and a
cadence to plant a new goal; anything more structured (gym/sleep/reading
entry forms, weekday-specific weekly goals) is still a trip to the Habits
page, same as before this existed.

## diary-history-feed.tsx

### `}`

null while the full entry is loading

### `export function DiaryHistoryFeed({ entries }: DiaryHistoryFeedProps) {`

Date-wise entry feed, one-line preview each. Clicking a date expands it in
place to the full entry text (fetched on demand — the history list only
ever carries a truncated preview, see backend previewOf) instead of
navigating to the editable /diary/{date} page, so browsing old entries
can't accidentally put one into edit mode.

## diary-page-shell.tsx

### `export function DiaryPageShell({ entry, tasks, historyEntries, calendar }: DiaryPageShe...`

Shared by /diary (today, get-or-create) and /diary/[date] (edit any past
day with an existing entry) — same write surface, calendar, and history
feed either way; only how the caller fetches `entry` differs. Layout is
the .diary-shell grid (diary-theme.css): calendar/goals/editor/tasks
stack in that order on mobile, and split into a 3-column
calendar+goals-rail / editor / tasks-rail layout at lg+ — see that file
for why Tasks moves to its own column instead of stacking under Goals.

## diary-tasks-section.tsx

### `export function DiaryTasksSection({ tasks }: DiaryTasksSectionProps) {`

Todo/buy checklist over the shared tasks store (same rows as /now and the board).
Checking a task crosses it out instead of removing it; tags filter which
tasks show. Split from Goals (see DiaryGoalsSection) so DiaryPageShell can
place the two independently in its layout grid — Tasks sits in its own
right-hand column on large screens instead of stacking under Goals.

### `function TaskSection({ title, items, onAdd, onCheck, onSaveDetails }: TaskSectionProps) {`

Clicking a task expands it into an editable title + description in place
— AI-captured titles are sometimes cut mid-sentence (the analyze pass ran
against text the writer hadn't finished typing yet). The section always renders (even
with zero items) so there's somewhere to add one manually — tasks
aren't only AI-captured.

## diary-view-switch.tsx

### `export function DiaryViewSwitch({ views }: DiaryViewSwitchProps) {`

Lives in diary/layout.tsx, so it stays mounted across /diary <-> /diary/journal
and the pill slides. The choice is saved before navigating: /diary opens the
saved view, so going back to the diary must not race a stale "journal".

### `if (!result.ok) toast.error('Couldn't remember this view: ${result.error ?? "try again ...`

Remembering the view is a convenience; switching still happens without it.
