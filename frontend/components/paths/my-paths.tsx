import Link from "next/link";
import { ListChecks } from "lucide-react";

import { Button } from "@/components/ui/button";
import { PathCardMenu } from "@/components/paths/path-card-menu";
import { LEARNING_COPY } from "@/lib/constants";
import ROUTES from "@/lib/routes";
import { getDiscoverPaths, getPathPreferences, getPublicPaths, getUserPaths, type PathPreferences } from "@/lib/server/paths";
import { StartPathButton } from "@/components/paths/start-path-button";
import { TrackPathButton } from "@/components/paths/track-path-button";
import { PathsToolbar } from "@/components/paths/paths-toolbar";
import { IndexViewToggle, type IndexView } from "@/components/paths/index-view-toggle";
import { PathCtaLink } from "@/components/paths/path-cta-link";
import { PathRowCard } from "@/components/paths/path-row-card";
import { PathsSheet } from "@/components/paths/paths-sheet";
import { DismissibleNotice } from "@/components/paths/dismissible-notice";
import { PageHeader } from "@/components/shared/page-header";
import { isGenerated } from "@/lib/paths/generated";

/** Discover cards shown before "See more": two rows of the two-column grid. */
const DISCOVER_PREVIEW = 4;
const HOW_NOTICE = "how-to-learn";

interface MyPathsProps {
  /** `?layout=` override (URL → saved → default). */
  layout?: string;
  /** `?discover=1`: the whole Discover list instead of the preview. */
  discover?: string;
}

/** The signed-in /paths index. */
export async function MyPaths({ layout, discover }: MyPathsProps) {
  const [userPaths, publicLists, sharedPaths, preferences] = await Promise.all([
    getUserPaths(),
    getPublicPaths(),
    getDiscoverPaths(),
    getPathPreferences().catch((): PathPreferences => ({ view: null, group_by: null, index_view: null, show_buddies: null, dismissed_notices: [] })),
  ]);
  // URL → saved on the account → default
  const indexView: IndexView = layout === "cards" || layout === "sheet" ? layout : (preferences.index_view ?? "cards");
  const trackedIds = new Set(userPaths.map((s) => s.id));
  // one "Discover" for everything not started yet: built-in lists and paths other learners shared
  const discoverPaths = [...publicLists, ...sharedPaths].filter((s) => !trackedIds.has(s.id));

  const showDiscover = discover === "1";
  const discoverHref = (on: boolean) => {
    const qs = new URLSearchParams();
    if (layout === "cards" || layout === "sheet") qs.set("layout", layout);
    if (on) qs.set("discover", "1");
    const query = qs.toString();
    return query ? `${ROUTES.PATHS}?${query}` : ROUTES.PATHS;
  };

  return (
    <main className="page-container">
      <PageHeader title="Paths" description="Track problem lists and AI-built learning paths, with notes and spaced revision on every item.">
        <PathsToolbar />
      </PageHeader>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        {userPaths.length > 0 && (
          <div className="ml-auto flex items-center gap-3">
            <span className="text-sm text-muted-foreground">{userPaths.length} total</span>
            <IndexViewToggle saved={preferences.index_view} view={indexView} />
          </div>
        )}
      </div>

      {userPaths.length === 0 ? (
        <div className="empty-state">
          <ListChecks aria-hidden className="empty-state-icon" />
          <p className="text-muted-foreground font-medium">You\u2019re not tracking any path yet.</p>
          <p className="text-sm text-muted-foreground">
            Start with a built-in path like Striver\u2019s A2Z or NeetCode 150, create your own, or state a goal and let AI build one.
          </p>
          <p className="text-sm text-muted-foreground">{LEARNING_COPY.templateHint}</p>
          <DismissibleNotice account={{ dismissed: preferences.dismissed_notices.includes(HOW_NOTICE) }} className="mt-4 w-full max-w-xl text-left" guestStorageKey={`mf:${HOW_NOTICE}`} notice={HOW_NOTICE}>
            <div className="rounded-lg border border-border bg-muted/40 p-4">
              <h3 className="mb-2 text-sm font-medium">{LEARNING_COPY.howTitle}</h3>
              <ol className="list-decimal space-y-1 pl-5 text-sm text-muted-foreground">
                {LEARNING_COPY.howSteps.map((step) => (
                  <li key={step}>{step}</li>
                ))}
              </ol>
            </div>
          </DismissibleNotice>
        </div>
      ) : (
        <>
          {indexView === "sheet" ? (
            <PathsSheet paths={userPaths} />
          ) : (
          <ul className="card-grid-2 gap-4">
            {userPaths.map((path) => (
              <PathRowCard
                key={path.id}
                menu={<PathCardMenu path={path} />}
                path={path}
                solvedCount={path.solved_count}
              >
                <PathCtaLink href={ROUTES.learningPath(path.slug)}>
                  {path.item_count > 0 && path.solved_count >= path.item_count ? "Review" : path.solved_count > 0 ? "Continue" : "Start"}
                </PathCtaLink>
              </PathRowCard>
            ))}
          </ul>
          )}
        </>
      )}

      {discoverPaths.length > 0 && (
        <div className="mt-8">
          <h2 className="section-title mb-1 text-lg">{userPaths.length === 0 ? LEARNING_COPY.templateTitle : "Discover more paths"}</h2>
          <p className="mb-3 text-sm text-muted-foreground">Paths you haven&apos;t started yet.</p>
          <ul className="card-grid-2 gap-4">
            {(showDiscover ? discoverPaths : discoverPaths.slice(0, DISCOVER_PREVIEW)).map((path) => (
              <PathRowCard key={path.id} path={path}>
                {isGenerated(path) ? (
                  <StartPathButton pathId={path.id} title={path.name} />
                ) : (
                  <TrackPathButton name={path.name} pathId={path.id} />
                )}
              </PathRowCard>
            ))}
          </ul>
          {discoverPaths.length > DISCOVER_PREVIEW && (
            <div className="mt-4 flex justify-center">
              <Button asChild variant="outline">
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
