import { diarySerif } from "@/components/diary/diary-fonts";
import { journalSans } from "@/components/habits/journal-fonts";
import "@/components/diary/diary-theme.css";
import { DiaryEditor } from "@/components/diary/diary-editor";
import { DiaryGoalsSection } from "@/components/diary/diary-goals-section";
import { DiaryTasksSection } from "@/components/diary/diary-tasks-section";
import { DiaryCalendar } from "@/components/diary/diary-calendar";
import { DiaryHistoryFeed } from "@/components/diary/diary-history-feed";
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

// Shared by /diary (today, get-or-create) and /diary/[date] (edit any past
// day with an existing entry) — same write surface, calendar, and history
// feed either way; only how the caller fetches `entry` differs. Layout is
// the .diary-shell grid (diary-theme.css): calendar/goals/editor/tasks
// stack in that order on mobile, and split into a 3-column
// calendar+goals-rail / editor / tasks-rail layout at lg+ — see that file
// for why Tasks moves to its own column instead of stacking under Goals.
export function DiaryPageShell({ entry, tasks, historyEntries, calendar }: DiaryPageShellProps) {
  return (
    <div className={cn("diary-paper min-h-dvh p-4 sm:p-6 lg:p-8", journalSans.variable, diarySerif.variable)}>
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
