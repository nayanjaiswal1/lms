import type { Metadata } from "next";

import { requireProjectsAccess } from "@/lib/workspace/project-server";
import { NewProjectView } from "@/components/workspace/project/new-project-view";

export const metadata: Metadata = {
  title: "New project",
};

export default async function NewProjectPage() {
  await requireProjectsAccess();
  return <NewProjectView />;
}
