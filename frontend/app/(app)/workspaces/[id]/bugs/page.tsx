import type { Metadata } from "next";

import { BugTriageQueue } from "@/components/workspace/bugs/bug-triage-queue";
import { listWorkItems } from "@/lib/workspace/items-server";
import { listWorkspaceMembers } from "@/lib/workspace/server";

const TRIAGE_PAGE_SIZE = 100;

export const metadata: Metadata = {
  title: "Bug triage",
};

interface PageProps {
  params: Promise<{ id: string }>;
}

export default async function WorkspaceBugsPage({ params }: PageProps) {
  const { id } = await params;
  // The backend filters to untriaged bugs and returns them oldest first.
  const [untriaged, members] = await Promise.all([
    listWorkItems(id, { type: "bug", severity: "none", limit: TRIAGE_PAGE_SIZE }),
    listWorkspaceMembers(id),
  ]);

  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">
        Bugs waiting on a severity call, oldest first.
        {untriaged.next_cursor ? ` Showing the oldest ${TRIAGE_PAGE_SIZE}; triage these to see the rest.` : ""}
      </p>
      <BugTriageQueue bugs={untriaged.items} members={members} workspaceId={id} />
    </div>
  );
}
