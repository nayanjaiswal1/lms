import { getGroupProgress, listTestTemplates } from "@/lib/server/groups";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { resolveTerminology } from "@/lib/terminology";
import { EnterScoresForm } from "@/app/(app)/groups/[groupId]/tests/new/enter-scores-form";

interface Props {
  params: Promise<{ groupId: string }>;
}

export default async function EnterScoresPage({ params }: Props) {
  const { groupId: id } = await params;
  const [roster, templates, orgType] = await Promise.all([
    getGroupProgress(id).catch(() => []),
    listTestTemplates().catch(() => []),
    getCurrentOrgType(),
  ]);
  const t = resolveTerminology(orgType);

  return (
    <section className="flex flex-col gap-6">
      <h2 className="section-title">Enter {t.class_} Test Scores</h2>
      <EnterScoresForm groupId={id} roster={roster} t={t} templates={templates} />
    </section>
  );
}
