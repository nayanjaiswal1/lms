import type { Metadata } from "next";

import ROUTES from "@/lib/routes";
import { getJournalCategories, getJournalEntry } from "@/lib/server/entries";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { JournalEntryForm } from "@/components/journal/journal-entry-form";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = { title: "Edit Entry" };

interface EditJournalEntryPageProps {
  params: Promise<{ id: string }>;
}

export default async function EditJournalEntryPage({ params }: EditJournalEntryPageProps) {
  const { id } = await params;
  const [entry, categories] = await Promise.all([getJournalEntry(id), getJournalCategories()]);

  return (
    <main className="page-container-sm">
      <Breadcrumb items={[{ label: "Learning Journal", href: ROUTES.JOURNAL }, { label: "Edit" }]} />
      <PageHeader title="Edit Entry" />

      <JournalEntryForm categories={categories} entry={entry} />
    </main>
  );
}
