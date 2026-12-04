# frontend/lib/diary

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## calendar-month.ts

### `const MONTH_RE = /^(\d{4})-(0[1-9]|1[0-2])$/;`

The diary calendar's month, carried in the URL as ?month=YYYY-MM.

### `month: number;`

1-12

### `export function parseCalendarMonth(param: string | string[] | undefined, fallbackDate: ...`

The ?month= value if valid, else the month of fallbackDate (YYYY-MM-DD), never later than latest.

### `export function monthRange(m: CalendarMonth): { from: string; to: string } {`

First and last day of the month as YYYY-MM-DD, the diary history API's from/to.

## highlight-labels.ts

### `export const HIGHLIGHT_KIND_LABEL: Record<HighlightKind, string> = {`

Single source of truth for how each AI-detected highlight kind is labeled
in the UI (editor <mark> tooltip and the analyze review panel). A "goal"
span creates a new habit; a "habit" span completes an
existing one — both surface as "Goal" here, matching the diary page's
Goals strip (see GoalStatus in internal/diary/models.go). A "learned" span
is filed as a learning journal entry.

## views.ts

### `export const DIARY_VIEWS = ["diary", "journal"] as const;`

The two views under /diary. Saved on the account as ui_prefs.diary_view.
