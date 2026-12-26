import { notFound } from "next/navigation";

import { getAssessment } from "@/lib/assessments/server";
import { getGroups } from "@/lib/server/groups";
import { GroupsPanel } from "@/app/(app)/assessments/[id]/edit/groups-panel";

export const metadata = { title: "Assessment groups" };

interface PageProps {
  params: Promise<{ id: string }>;
}

export default async function AssessmentGroupsPage({ params }: PageProps) {
  const { id } = await params;

  let detail: Awaited<ReturnType<typeof getAssessment>>;
  try {
    detail = await getAssessment(id);
  } catch {
    notFound();
  }
  const groups = await getGroups();

  return <GroupsPanel assessment={detail.assessment} groups={groups} />;
}
