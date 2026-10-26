import { getEntryByDate, getDiaryHistory, getDiaryTasks } from "@/lib/server/diary";
import { DiaryPageShell } from "@/components/diary/diary-page-shell";
import { loadDiaryCalendar } from "@/lib/server/diary-calendar";
import ROUTES from "@/lib/routes";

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
  const [{ date }, { month }] = await Promise.all([params, searchParams]);
  const [entry, taskList, history] = await Promise.all([
    getEntryByDate(date),
    getDiaryTasks({ done: false }),
    getDiaryHistory({ limit: 60 }),
  ]);
  // Today's entry is get-or-create, so it is not fetched just to cap the calendar: the newest of the
  // newest entry and the server's date stands in for "today".
  const newest = [history.entries[0]?.entry_date, new Date().toISOString().slice(0, 10)].filter(Boolean).sort().at(-1) ?? entry.entry_date;
  const calendar = await loadDiaryCalendar(month, entry.entry_date, newest, ROUTES.diaryEntry(date));

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList.tasks} />;
}
