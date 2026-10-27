import { redirect } from "next/navigation";

import { getTodayEntry, getDiaryHistory, getDiaryTasks, getDiaryViews, getSavedDiaryView } from "@/lib/server/diary";
import { DiaryPageShell } from "@/components/diary/diary-page-shell";
import { loadDiaryCalendar } from "@/lib/server/diary-calendar";
import { requireAnyPermission } from "@/lib/server/permissions";
import { DIARY_VIEW_PERMISSION } from "@/lib/diary/views";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Diary" };

interface DiaryPageProps {
  searchParams: Promise<{ month?: string | string[] }>;
}

export default async function DiaryPage({ searchParams }: DiaryPageProps) {
  // /diary opens the view saved on the account; a journal-only account lands on the journal.
  const [views, saved] = await Promise.all([getDiaryViews(), getSavedDiaryView()]);
  if (views.includes("journal") && (saved === "journal" || !views.includes("diary"))) redirect(ROUTES.JOURNAL);
  await requireAnyPermission([DIARY_VIEW_PERMISSION.diary]);

  const [entry, taskList, history, { month }] = await Promise.all([
    getTodayEntry(),
    getDiaryTasks({ done: false }),
    getDiaryHistory({ limit: 60 }),
    searchParams,
  ]);
  const calendar = await loadDiaryCalendar(month, entry.entry_date, { today: entry.entry_date }, ROUTES.DIARY);

  return <DiaryPageShell calendar={calendar} entry={entry} historyEntries={history.entries} tasks={taskList.tasks} />;
}
