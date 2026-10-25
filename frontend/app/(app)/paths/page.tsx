import type { Metadata } from "next";
import Link from "next/link";
import { ListChecks } from "lucide-react";

import { Button } from "@/components/ui/button";
import { PathCardMenu } from "@/components/paths/path-card-menu";
import ROUTES from "@/lib/routes";
import { ViewerSwitch } from "@/components/shared/viewer-switch";
import { PublicPathsCatalog } from "@/components/paths/public-paths-catalog";
import { getDiscoverRoadmaps, getPathPreferences, getPublicPaths, getUserPaths, type PathPreferences } from "@/lib/server/paths";
import { ForkRoadmapButton } from "@/components/paths/fork-roadmap-button";
import { TrackPathButton } from "@/components/paths/track-path-button";
import { PathsToolbar } from "@/components/paths/paths-toolbar";
import { PathsKindToggle, type KindFilter } from "@/components/paths/paths-kind-toggle";
import { IndexViewToggle, type IndexView } from "@/components/paths/index-view-toggle";
import { PathRowCard } from "@/components/paths/path-row-card";
import { PathsSheet } from "@/components/paths/paths-sheet";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Paths" };

const KINDS: readonly KindFilter[] = ["all", "list", "roadmap"];
/** Discover cards shown before "See more": two rows of the two-column grid. */
const DISCOVER_PREVIEW = 4;

type SearchParams = Promise<{ kind?: string; layout?: string; discover?: string }>;

// One address for everyone: signed out sees the public catalogue.
export default function PathsPage({ searchParams }: { searchParams: SearchParams }) {
  return <ViewerSwitch anonymous={<PublicPathsCatalog />} member={<MyPathsPage searchParams={searchParams} />} />;
}

async function MyPathsPage({ searchParams }: { searchParams: SearchParams }) {
  const { kind: kindParam, layout, discover } = await searchParams;
  const kind: KindFilter = KINDS.find((k) => k === kindParam) ?? "all";
  const [userPaths, publicLists, publicRoadmaps, preferences] = await Promise.all([
    getUserPaths(kind === "all" ? undefined : kind),
    kind === "roadmap" ? [] : getPublicPaths(),
    kind === "list" ? [] : getDiscoverRoadmaps(),
    getPathPreferences().catch((): PathPreferences => ({ view: null, group_by: null, index_view: null })),
  ]);
  // URL → saved on the account → default
  const indexView: IndexView = layout === "cards" || layout === "sheet" ? layout : (preferences.index_view ?? "cards");
  const trackedIds = new Set(userPaths.map((s) => s.id));
  // one "Discover" for everything not started yet: built-in lists and roadmaps other learners shared
  const discoverPaths = [...publicLists, ...publicRoadmaps].filter((s) => !trackedIds.has(s.id));

  const showDiscover = discover === "1";
  const discoverHref = (on: boolean) => {
    const qs = new URLSearchParams();
    if (kind !== "all") qs.set("kind", kind);
    if (layout === "cards" || layout === "sheet") qs.set("layout", layout);
    if (on) qs.set("discover", "1");
    const query = qs.toString();
    return query ? `${ROUTES.PATHS}?${query}` : ROUTES.PATHS;
  };

  return (
    <main className="page-container">
      <PageHeader title="Paths" description="Track problem lists and AI-built learning roadmaps, with notes and spaced revision on every item.">
        <PathsToolbar />
      </PageHeader>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <PathsKindToggle basePath={ROUTES.PATHS} className="" kind={kind} />
        {userPaths.length > 0 && (
          <div className="flex items-center gap-3">
            <span className="text-sm text-muted-foreground">{userPaths.length} total</span>
            <IndexViewToggle extraParams={{ kind: kind === "all" ? undefined : kind }} saved={preferences.index_view} view={indexView} />
          </div>
        )}
      </div>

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
          {indexView === "sheet" ? (
            <PathsSheet paths={userPaths} />
          ) : (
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
          )}
        </>
      )}

      {discoverPaths.length > 0 && (
        <div className="mt-8">
          <h2 className="section-title mb-1 text-lg">Discover more paths</h2>
          <p className="mb-3 text-sm text-muted-foreground">Lists and roadmaps you haven&apos;t started yet.</p>
          <ul className="card-grid-2">
            {(showDiscover ? discoverPaths : discoverPaths.slice(0, DISCOVER_PREVIEW)).map((path) => (
              <PathRowCard key={path.id} path={path}>
                {path.kind === "roadmap" ? (
                  <ForkRoadmapButton pathId={path.id} />
                ) : (
                  <TrackPathButton name={path.name} pathId={path.id} />
                )}
              </PathRowCard>
            ))}
          </ul>
          {discoverPaths.length > DISCOVER_PREVIEW && (
            <div className="mt-4 flex justify-center">
              <Button asChild size="sm" variant="outline">
                <Link href={discoverHref(!showDiscover)} replace scroll={false}>
                  {showDiscover ? "Show less" : `See more (${discoverPaths.length - DISCOVER_PREVIEW})`}
                </Link>
              </Button>
            </div>
          )}
        </div>
      )}
    </main>
  );
}
