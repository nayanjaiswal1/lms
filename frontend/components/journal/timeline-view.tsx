import { NotebookPen } from "lucide-react";

import { getJournalCategories, getJournalEntries } from "@/lib/server/entries";
import { JournalPasteCapture } from "@/components/journal/journal-paste-capture";
import { JournalTimeline } from "@/components/journal/journal-timeline";
import { JournalToolbar } from "@/components/journal/journal-toolbar";
import { LoadMoreButton } from "@/components/shared/load-more-button";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";

const DEFAULT_LIMIT = 365;
const LOAD_MORE_STEP = 365;
const MAX_LIMIT = 1000;

interface TimelineViewProps { category?: string; subcategory?: string; q?: string; limit?: string }

// Notes, newest day first: the notebook's Timeline view.
export async function TimelineView({ category, subcategory, q, limit: limitParam }: TimelineViewProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  const limit = Number(limitParam) || DEFAULT_LIMIT;
  const [entries, categories] = await Promise.all([
    getJournalEntries({ category, subcategory, search: q, limit }),
    getJournalCategories(),
  ]);

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <JournalToolbar categories={categories} />
      <JournalPasteCapture categories={categories} />
      {entries.length === 0 ? (
        <div className="empty-state">
          <NotebookPen aria-hidden className="empty-state-icon" />
          <p className="font-medium text-muted-foreground">No notes yet.</p>
          <p className="text-sm text-muted-foreground">Add what you learned today.</p>
        </div>
      ) : (
        <>
          <JournalTimeline entries={entries} />
          <LoadMoreButton defaultLimit={DEFAULT_LIMIT} hasMore={entries.length >= limit} max={MAX_LIMIT} step={LOAD_MORE_STEP} />
        </>
      )}
    </div>
  );
}
