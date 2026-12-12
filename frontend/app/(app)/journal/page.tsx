import type { Metadata } from "next";
import Link from "next/link";
import { NotebookPen } from "lucide-react";

import { getJournalCategories, getJournalEntries } from "@/lib/server/entries";
import { JournalPasteCapture } from "@/components/journal/journal-paste-capture";
import { JournalTimeline } from "@/components/journal/journal-timeline";
import { JournalToolbar } from "@/components/journal/journal-toolbar";
import { LoadMoreButton } from "@/components/shared/load-more-button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { requireAnyPermission } from "@/lib/server/permissions";

export const metadata: Metadata = { title: "Learning Journal" };

const DEFAULT_LIMIT = 365;
const LOAD_MORE_STEP = 365;
const MAX_LIMIT = 1000;

interface JournalPageProps {
  searchParams: Promise<{ category?: string; subcategory?: string; q?: string; limit?: string }>;
}

export default async function JournalPage({ searchParams }: JournalPageProps) {
  await requireAnyPermission([PERMISSIONS.CONTENT.ENTRIES]);
  const { category, subcategory, q, limit: limitParam } = await searchParams;
  const limit = Number(limitParam) || DEFAULT_LIMIT;
  const [entries, categories] = await Promise.all([
    getJournalEntries({ category, subcategory, search: q, limit }),
    getJournalCategories(),
  ]);

  return (
    <main className="page-container">
      <PageHeader title="Learning Journal" description="What you learned, day by day.">
        <Link className="text-sm font-medium text-primary hover:underline" href={ROUTES.LEARNING_SUBJECTS}>
            Browse by topic
          </Link>
      </PageHeader>

      <JournalToolbar categories={categories} />
      <JournalPasteCapture categories={categories} />

      {entries.length === 0 ? (
        <div className="empty-state">
          <NotebookPen aria-hidden className="empty-state-icon" />
          <p className="font-medium text-muted-foreground">Nothing logged yet.</p>
          <p className="text-sm text-muted-foreground">Add what you learned today to start your journal.</p>
        </div>
      ) : (
        <>
          <JournalTimeline entries={entries} />
          <LoadMoreButton
            defaultLimit={DEFAULT_LIMIT}
            hasMore={entries.length >= limit}
            max={MAX_LIMIT}
            step={LOAD_MORE_STEP}
          />
        </>
      )}
    </main>
  );
}
