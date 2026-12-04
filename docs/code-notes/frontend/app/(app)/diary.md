# frontend/app/(app)/diary

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function analyzePreviewAction(date: string, content: string): Promise<Acti...`

Synchronous, unpersisted habit/task detection over content (the writer's
current text, which may not be saved yet) — mirrors fixEnglishAction.
Nothing is written to habits/tasks until the reviewed result is confirmed
via applyAnalysisAction below.

### `export async function applyAnalysisAction(`

Commits the writer-reviewed (possibly edited/filtered) highlight list from
analyzePreviewAction into the real habit/task records.

### `revalidatePath(ROUTES.JOURNAL);`

"learned" spans are filed as journal entries.

### `export async function createDiaryGoalAction(`

─── Diary "Goals" strip (a read display over the habit tracker — see
GoalStatus in internal/diary/models.go) ───────────────────────────────────
These call the habit domain's own endpoints directly (no diary-owned
goal table) so creating/completing/removing a goal from the diary page
stays the exact same habit the Habits page shows.
Creates a habit, then re-fetches the entry so the new goal comes back
with its server-computed `period` (daily/ISO-week-Monday/month-1st
alignment — see alignPeriod in internal/diary/service.go) instead of
reimplementing that alignment on the frontend.

### `export async function saveDiaryViewAction(view: DiaryView): Promise<ActionResult> {`

Remembers which /diary view (diary or journal) opens next time; saved on the account (ui_prefs.diary_view).
