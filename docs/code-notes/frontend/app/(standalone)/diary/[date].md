# frontend/app/(standalone)/diary/[date]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function DiaryDatePage({ params, searchParams }: DiaryDatePageProp...`

Editing a past day — reached from a calendar dot or a history feed entry,
both of which only ever link to a date that already has an entry.
Invalid/nonexistent dates throw from getEntryByDate straight to
error.tsx, same as every other apiGet-backed page in this app.

### `const calendar = await loadDiaryCalendar(month, entry.entry_date, { newestEntry: histor...`

Today's entry is get-or-create, so it is not fetched just to cap the calendar (see loadDiaryCalendar).
