import { Suspense } from "react";
import Link from "next/link";
import { Compass } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { RoadmapGalleryCard } from "@/components/paths/roadmap-gallery-card";
import { listPublicRoadmapsAnon } from "@/lib/server/paths-public";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@/components/shared/page-header";

export const metadata = { title: "Discover Roadmaps" };

async function PublicRoadmapList() {
  const roadmaps = await listPublicRoadmapsAnon();

  if (roadmaps.length === 0) {
    return (
      <div className="empty-state py-16">
        <Compass aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">No public roadmaps yet.</p>
      </div>
    );
  }

  return (
    <ol aria-label="Public roadmaps" className="card-grid">
      {roadmaps.map((rm) => (
        <RoadmapGalleryCard key={rm.id} roadmap={rm}>
          <Button asChild size="sm" variant="secondary">
            <Link href={ROUTES.publicRoadmap(rm.slug)}>View roadmap</Link>
          </Button>
        </RoadmapGalleryCard>
      ))}
    </ol>
  );
}

export default function PublicRoadmapsPage() {
  return (
    <main className="page-container">
      <PageHeader title="Discover Roadmaps" />
      <p className="mb-6 text-muted-foreground">
        Browse structured learning paths shared by the MindForge community, free to view.{" "}
        <Link className="underline" href={ROUTES.REGISTER}>
          Sign up
        </Link>{" "}
        to start one and track your own progress.
      </p>
      <Suspense fallback={<Skeleton className="h-64 rounded-lg" />}>
        <PublicRoadmapList />
      </Suspense>
    </main>
  );
}
