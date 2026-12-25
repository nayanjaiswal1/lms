import type { Metadata } from "next";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getAIDrafts, isAIDraftingAvailable } from "@/lib/ai-drafts/server";
import type { DraftKind } from "@/lib/ai-drafts/types";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";
import { DraftForm } from "./draft-form";
import { DraftList } from "./draft-list";

export const metadata: Metadata = { title: "AI drafts" };

const KIND_PERMISSION: Record<DraftKind, string> = {
  questions: PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS,
  coding: PERMISSIONS.ASSESSMENTS.MANAGE_QUESTIONS,
  outline: PERMISSIONS.COURSES.CREATE,
  lab: PERMISSIONS.LABAUTHOR.COMPOSE,
};

interface Props {
  searchParams: Promise<{ lesson?: string; title?: string }>;
}

export default async function AIDraftsPage({ searchParams }: Props) {
  await requireAnyPermission(ACCESS.AI_DRAFTS);
  const [{ lesson, title }, permissions, available, page] = await Promise.all([
    searchParams,
    getMyPermissions(),
    isAIDraftingAvailable(),
    getAIDrafts(),
  ]);
  const held = new Set<string>(permissions);
  const kinds = (Object.keys(KIND_PERMISSION) as DraftKind[]).filter((k) => held.has(KIND_PERMISSION[k]));

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Teach", href: ROUTES.TEACH }, { label: "AI drafts" }]} />
      <PageHeader description="Let AI write a first version. Nothing reaches learners until you review and publish it." title="AI drafts" />
      <div className="mt-6 flex flex-col gap-8">
        {available ? (
          <DraftForm key={lesson ?? "topic"} kinds={kinds} lesson={lesson ? { id: lesson, title: title ?? "this lesson" } : null} />
        ) : (
          <p className="card-base p-4 text-sm text-muted-foreground">AI drafting is turned off on this site.</p>
        )}
        <DraftList page={page} />
      </div>
    </div>
  );
}
