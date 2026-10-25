import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { Compass } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ForkRoadmapButton } from "@/components/paths/fork-roadmap-button";
import { RoadmapGalleryCard } from "@/components/paths/roadmap-gallery-card";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { PageHeader } from "@/components/shared/page-header";
import ROUTES from "@/lib/routes";
import { getDiscoverRoadmaps } from "@/lib/server/paths";

export const metadata: Metadata = { title: "Discover Roadmaps" };

async function PublicRoadmapList() {
  const roadmaps = await getDiscoverRoadmaps();

  if (roadmaps.length === 0) {
    return (
      <div className="empty-state py-16">
        <Compass aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">
          No public roadmaps yet. Once someone shares one, it shows up here for anyone to start.
        </p>
      </div>
    );
  }

  return (
    <ol aria-label="Public roadmaps" className="card-grid">
      {roadmaps.map((rm) => (
        <RoadmapGalleryCard key={rm.id} roadmap={rm}>
          <Button asChild size="sm" variant="secondary">
            <Link href={ROUTES.learningPath(rm.slug)}>View</Link>
          </Button>
          <ForkRoadmapButton pathId={rm.id} />
        </RoadmapGalleryCard>
      ))}
    </ol>
  );
}

export default function DiscoverRoadmapsPage() {
  return (
    <main className="page-container">
      <Breadcrumb items={[{ href: ROUTES.ROADMAPS, label: "Roadmaps" }, { label: "Discover" }]} />
      <PageHeader title="Discover Roadmaps" />
      <p className="mb-6 text-muted-foreground">
        Browse roadmaps other learners have shared and start one instantly: no wait, no AI call, just a ready-made
        path you can make your own.
      </p>
      <Suspense fallback={<Skeleton className="h-64 rounded-lg" />}>
        <PublicRoadmapList />
      </Suspense>
    </main>
  );
}
