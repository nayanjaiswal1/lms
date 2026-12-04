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

export default async function DiaryDatePage({ params, searchParams }: DiaryDatePageProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  const [{ date }, { month }] = await Promise.all([params, searchParams]);
  const [entry, taskList, history] = await Promise.all([
    getEntryByDate(date),
    getOpenTasks(),
    getDiaryHistory({ limit: 60 }),
  ]);
  const calendar = await loadDiaryCalendar(month, entry.entry_date, { newestEntry: history.entries[0]?.entry_date }, ROUTES.diaryEntry(date));

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList} />;
}
