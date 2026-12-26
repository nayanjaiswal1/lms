import type { Metadata } from "next";

import { requireProjectsAccess } from "@/lib/workspace/project-server";
import { NewProjectView } from "@/components/workspace/project/new-project-view";

export const metadata: Metadata = {
  title: "New project",
};

interface PageProps {
  params: Promise<{ groupId: string }>;
}

export default async function NewGroupProjectPage({ params }: PageProps) {
  await requireProjectsAccess();
  const { groupId } = await params;
  return <NewProjectView defaultGroupId={groupId} />;
}
