import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { TriangleAlert } from "lucide-react";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getAIDraft } from "@/lib/ai-drafts/server";
import { KIND_LABELS } from "@/lib/ai-drafts/types";
import { ACCESS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { nullIfMissing } from "@/lib/server/api";
import { requireAnyPermission } from "@/lib/server/permissions";
import { DraftActions } from "./draft-actions";
import { DraftPreview } from "./draft-preview";

export const metadata: Metadata = { title: "Review AI draft" };

export default async function AIDraftPage({ params }: { params: Promise<{ draftId: string }> }) {
  await requireAnyPermission(ACCESS.AI_DRAFTS);
  const { draftId } = await params;
  const draft = await getAIDraft(draftId).catch(nullIfMissing);
  if (!draft) notFound();
  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Teach", href: ROUTES.TEACH }, { label: "AI drafts", href: ROUTES.AI_DRAFTS }, { label: "Review" }]} />
      <PageHeader description={draft.request.topic} title={KIND_LABELS[draft.kind]} />
      <div className="mt-6 flex flex-col gap-6">
        {draft.status === "review" && draft.warnings.length > 0 && (
          <ul aria-label="Check before you publish" className="card-base flex flex-col gap-2 p-4 text-sm">
            {draft.warnings.map((w) => (
              <li className="flex items-start gap-2" key={w}>
                <TriangleAlert aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-warning" />
                {w}
              </li>
            ))}
          </ul>
        )}
        <DraftActions draft={draft} key={draft.updated_at} />
        <DraftPreview draft={draft} />
      </div>
    </div>
  );
}
