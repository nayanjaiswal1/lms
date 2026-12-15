import { NotebookPen } from "lucide-react";

import { getJournalCategories, type JournalEntry } from "@/lib/server/entries";
import { getLearningDays, type DayItem } from "@/lib/server/days";
import { JournalPasteCapture } from "@/components/journal/journal-paste-capture";
import { JournalTimeline } from "@/components/journal/journal-timeline";
import { JournalToolbar } from "@/components/journal/journal-toolbar";
import { OlderDaysLink } from "@/components/learning/days/older-days-link";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";

interface TimelineViewProps { category?: string; subcategory?: string; q?: string; before?: string }

function toEntry(item: DayItem, date: string): JournalEntry {
  return {
    id: item.id,
    user_id: "",
    entry_date: date,
    category: item.subject,
    subcategory: item.concept,
    title: item.title,
    content: item.body,
    created_at: "",
    updated_at: "",
    source: item.type === "task" ? "task" : item.editable ? "entry" : "note",
  };
}

function olderHref(p: TimelineViewProps, before: string): string {
  const params = new URLSearchParams({ view: "timeline" });
  if (p.category) params.set("category", p.category);
  if (p.subcategory) params.set("subcategory", p.subcategory);
  if (p.q) params.set("q", p.q);
  params.set("before", before);
  return `${ROUTES.LEARNING_SUBJECTS}?${params.toString()}`;
}

export async function TimelineView(props: TimelineViewProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  const [page, categories] = await Promise.all([
    getLearningDays({ before: props.before, subject: props.category, concept: props.subcategory, q: props.q, types: ["note", "task"] }),
    getJournalCategories(),
  ]);
  const entries = page.days.flatMap((day) => day.items.map((item) => toEntry(item, day.date)));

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
          {page.next_before ? <OlderDaysLink href={olderHref(props, page.next_before)} /> : null}
        </>
      )}
    </div>
  );
}
