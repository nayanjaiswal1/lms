import { getEntryByDate, getDiaryHistory } from "@/lib/server/entries";
import { getOpenTasks } from "@/lib/server/tasks";
import { DiaryPageShell } from "@/components/diary/diary-page-shell";
import { loadDiaryCalendar } from "@/lib/server/diary-calendar";
import ROUTES from "@/lib/routes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";

export const metadata = { title: "Diary" };

interface DiaryDatePageProps {
  params: Promise<{ date: string }>;
  searchParams: Promise<{ month?: string | string[] }>;
}

// Editing a past day — reached from a calendar dot or a history feed entry,
// both of which only ever link to a date that already has an entry.
// Invalid/nonexistent dates throw from getEntryByDate straight to
// error.tsx, same as every other apiGet-backed page in this app.
export default async function DiaryDatePage({ params, searchParams }: DiaryDatePageProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  const [{ date }, { month }] = await Promise.all([params, searchParams]);
  const [entry, taskList, history] = await Promise.all([
    getEntryByDate(date),
    getOpenTasks(),
    getDiaryHistory({ limit: 60 }),
  ]);
  // Today's entry is get-or-create, so it is not fetched just to cap the calendar (see loadDiaryCalendar).
  const calendar = await loadDiaryCalendar(month, entry.entry_date, { newestEntry: history.entries[0]?.entry_date }, ROUTES.diaryEntry(date));

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList} />;
}
