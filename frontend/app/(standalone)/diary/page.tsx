import { redirect } from "next/navigation";

import { getTodayEntry, getDiaryHistory, getSavedDiaryView } from "@/lib/server/entries";
import { getOpenTasks } from "@/lib/server/tasks";
import { DiaryPageShell } from "@/components/diary/diary-page-shell";
import { loadDiaryCalendar } from "@/lib/server/diary-calendar";
import { requireAnyPermission } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Diary" };

interface DiaryPageProps {
  searchParams: Promise<{ month?: string | string[] }>;
}

export default async function DiaryPage({ searchParams }: DiaryPageProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  // /diary opens the view saved on the account.
  if ((await getSavedDiaryView()) === "journal") redirect(ROUTES.JOURNAL);

  const [entry, taskList, history, { month }] = await Promise.all([
    getTodayEntry(),
    getOpenTasks(),
    getDiaryHistory({ limit: 60 }),
    searchParams,
  ]);
  const calendar = await loadDiaryCalendar(month, entry.entry_date, { today: entry.entry_date }, ROUTES.DIARY);

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList} />;
}
