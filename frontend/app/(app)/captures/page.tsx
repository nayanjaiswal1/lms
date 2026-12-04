import type { Metadata } from "next";

import { filterCaptures, getCaptures } from "@/lib/server/captures";
import { CaptureUploadForm } from "@/components/captures/capture-upload-form";
import { CaptureList } from "@/components/captures/capture-list";
import { RefreshPoller } from "@nayanjaiswal1/kit/ui/refresh-poller";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = { title: "Captures" };

export default async function CapturesPage({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>;
}) {
  const { q = "" } = await searchParams;
  const all = await getCaptures();
  const captures = filterCaptures(all, q);
  const hasInFlight = all.some((c) => c.status === "pending" || c.status === "processing");

  return (
    <main className="page-container">
      <PageHeader
        title="Captures"
        description={<p className="page-description">
            Screenshots, PDFs, and links you don&apos;t want to lose — sorted into your journal or
            flashcards automatically.
          </p>} />

      <CaptureUploadForm />
      <div className="mt-6">
        <CaptureList captures={captures} searching={Boolean(q.trim())} />
      </div>

      <RefreshPoller active={hasInFlight} />
    </main>
  );
}
