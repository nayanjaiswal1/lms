import type { Metadata } from "next";
import { LayoutGrid } from "lucide-react";

import { DiscoverList } from "@/components/workspace/discover-list";
import { listDiscoverWorkspaces } from "@/lib/workspace/discover-server";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = {
  title: "Discover projects",
  description: "Browse recruiting workspaces and register your interest.",
};

export default async function DiscoverWorkspacesPage() {
  const page = await listDiscoverWorkspaces();

  return (
    <main className="page-container">
      <PageHeader title="Discover projects" description="Workspaces currently recruiting teammates." />

      {page.items.length === 0 ? (
        <div className="empty-state mt-10">
          <LayoutGrid aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">Nothing open right now</p>
          <p className="text-sm text-muted-foreground">Check back once a new project is posted.</p>
        </div>
      ) : (
        <div className="mt-8">
          <DiscoverList page={page} />
        </div>
      )}
    </main>
  );
}
