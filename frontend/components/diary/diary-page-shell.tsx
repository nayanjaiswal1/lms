import { diarySerif } from "@/components/diary/diary-fonts";
import { journalSans } from "@/components/habits/journal-fonts";
import "@/components/diary/diary-theme.css";
import { DiaryEditor } from "@/components/diary/diary-editor";
import { DiaryGoalsSection } from "@/components/diary/diary-goals-section";
import { DiaryTasksSection } from "@/components/diary/diary-tasks-section";
import { DiaryCalendar } from "@/components/diary/diary-calendar";
import { DiaryHistoryFeed } from "@/components/diary/diary-history-feed";
import { StandaloneBackBar } from "@/components/layout/standalone-back-bar";
import { cn } from "@/lib/utils";
import type { DiaryDay, DiaryEntryPreview } from "@/lib/server/entries";
import type { BoardTask } from "@/lib/server/tasks";
import type { CalendarMonth } from "@/lib/diary/calendar-month";

interface DiaryPageShellProps {
  entry: DiaryDay;
  tasks: BoardTask[];
  historyEntries: DiaryEntryPreview[];
  calendar: { entries: DiaryEntryPreview[]; month: CalendarMonth; latest: CalendarMonth; basePath: string };
}

export function DiaryPageShell({ entry, tasks, historyEntries, calendar }: DiaryPageShellProps) {
  return (
    <div className={cn("diary-paper min-h-dvh p-4 sm:p-6 lg:p-8", journalSans.variable, diarySerif.variable)}>
      <StandaloneBackBar title="Diary" />
      <div className="diary-shell">
        <div className="diary-shell-calendar lg:sticky lg:top-8">
          <DiaryCalendar {...calendar} />
        </div>

        <div className="diary-shell-goals lg:sticky lg:top-8">
          <DiaryGoalsSection date={entry.entry_date} goals={entry.goals} />
        </div>

        <div className="diary-shell-editor">
          <DiaryEditor
            date={entry.entry_date}
            entryId={entry.id}
            highlights={entry.highlights}
            historyContent={<DiaryHistoryFeed entries={historyEntries} />}
            initialContent={entry.content}
          />
        </div>

        <div className="diary-shell-tasks lg:sticky lg:top-8">
          <DiaryTasksSection tasks={tasks} />
        </div>
      </div>
    </div>
  );
}
