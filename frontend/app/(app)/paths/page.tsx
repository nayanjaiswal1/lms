import type { Metadata } from "next";
import Link from "next/link";
import { ListChecks } from "lucide-react";
import { Button } from "@/components/ui/button";

import ROUTES from "@/lib/routes";
import { ACCESS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import { getPublicPaths, getUserPaths } from "@/lib/server/paths";
import { PathRowCard } from "@/components/paths/path-row-card";
import { TrackPathButton } from "@/components/paths/track-path-button";
import { PathCardMenu } from "@/components/paths/path-card-menu";
import { PathsToolbar } from "@/components/paths/paths-toolbar";
import { PathsKindToggle, type KindFilter } from "@/components/paths/paths-kind-toggle";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Paths" };

const KINDS: readonly KindFilter[] = ["all", "list", "roadmap"];

export default async function PathsPage({ searchParams }: { searchParams: Promise<{ kind?: string }> }) {
  const { kind: kindParam } = await searchParams;
  const kind: KindFilter = KINDS.find((k) => k === kindParam) ?? "all";
  const [perms, userPaths, publicPaths] = await Promise.all([
    getMyPermissions(),
    getUserPaths(kind === "all" ? undefined : kind),
    kind === "roadmap" ? [] : getPublicPaths(),
  ]);
  const trackedIds = new Set(userPaths.map((s) => s.id));
  const discoverPaths = publicPaths.filter((s) => !trackedIds.has(s.id));

  return (
    <main className="page-container">
      <PageHeader title="Paths" description="Track problem lists and AI-built learning roadmaps, with notes and spaced revision on every item.">
        <PathsToolbar canGenerate={ACCESS.PRACTICE.some((c) => perms.includes(c))} />
      </PageHeader>
      <PathsKindToggle basePath={ROUTES.PATHS} kind={kind} />

      {userPaths.length === 0 ? (
        <div className="empty-state">
          <ListChecks aria-hidden className="empty-state-icon" />
          <p className="text-muted-foreground font-medium">
            {kind === "roadmap" ? "You have no roadmaps yet." : "You\u2019re not tracking any path yet."}
          </p>
          <p className="text-sm text-muted-foreground">
            {kind === "roadmap"
              ? "State a goal and AI will build a personalized phase-by-phase learning path."
              : "Start with a built-in path like Striver\u2019s A2Z or NeetCode 150, or create your own."}
          </p>
        </div>
      ) : (
        <>
          <div className="flex-between mb-3">
            <h2 className="section-title text-lg">{kind === "roadmap" ? "My Roadmaps" : kind === "list" ? "My Paths" : "Mine"}</h2>
            <span className="text-sm text-muted-foreground">{userPaths.length} total</span>
          </div>
          <ul className="card-grid-2">
            {userPaths.map((path) => (
              <PathRowCard
                key={path.id}
                menu={path.kind === "roadmap" ? undefined : <PathCardMenu path={path} />}
                path={path}
                solvedCount={path.solved_count}
              >
                <Button asChild size="sm">
                  <Link href={ROUTES.learningPath(path.slug)}>
                    {path.item_count > 0 && path.solved_count >= path.item_count ? "Review" : path.solved_count > 0 ? "Continue" : "Start"}
                  </Link>
                </Button>
              </PathRowCard>
            ))}
          </ul>
        </>
      )}

      {kind !== "roadmap" && discoverPaths.length > 0 && (
        <div className="mt-8">
          <h2 className="section-title mb-1 text-lg">Discover more paths</h2>
          <p className="mb-3 text-sm text-muted-foreground">Built-in lists you haven&apos;t started tracking yet.</p>
          <ul className="card-grid-2">
            {discoverPaths.map((path) => (
              <PathRowCard key={path.id} path={path}>
                <TrackPathButton name={path.name} pathId={path.id} />
              </PathRowCard>
            ))}
          </ul>
        </div>
      )}
    </main>
  );
}
