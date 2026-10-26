import { getTodayEntry, getDiaryHistory, getDiaryTasks } from "@/lib/server/diary";
import { DiaryPageShell } from "@/components/diary/diary-page-shell";
import { loadDiaryCalendar } from "@/lib/server/diary-calendar";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Diary" };

interface DiaryPageProps {
  searchParams: Promise<{ month?: string | string[] }>;
}

export default async function DiaryPage({ searchParams }: DiaryPageProps) {
  const [entry, taskList, history, { month }] = await Promise.all([
    getTodayEntry(),
    getDiaryTasks({ done: false }),
    getDiaryHistory({ limit: 60 }),
    searchParams,
  ]);
  const calendar = await loadDiaryCalendar(month, entry.entry_date, { today: entry.entry_date }, ROUTES.DIARY);

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList.tasks} />;
}
