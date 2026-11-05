
import ROUTES from "@/lib/routes";
import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import {
  getPublicPaths,
  getRoadmapProfileDefaults,
  getPathItems,
  getUserPaths,
  type PathItem,
} from "@/lib/server/paths";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { NewRoadmapForm } from "@/components/paths/new-roadmap-form";
import { Segmented, type SegmentedOption } from "@/components/shared/segmented";
import { TrackOrCombinePanel } from "@/components/paths/track-or-combine-panel";
import { PageHeader } from "@/components/shared/page-header";

async function NewPathPanel() {
  const [userPaths, publicPaths] = await Promise.all([getUserPaths("list"), getPublicPaths()]);
  const trackedIds = new Set(userPaths.map((s) => s.id));
  const startablePaths = publicPaths.filter((s) => !trackedIds.has(s.id));

  const allPaths = [...userPaths, ...startablePaths];
  const itemsByPathId: Record<string, PathItem[]> = {};
  const itemsResults = await Promise.all(allPaths.map((s) => getPathItems(s.slug)));
  itemsResults.forEach((result, i) => {
    itemsByPathId[allPaths[i].id] = result.items;
  });

  return <TrackOrCombinePanel itemsByPathId={itemsByPathId} startablePaths={startablePaths} userPaths={userPaths} />;
}

async function NewRoadmapPanel() {
  // AI generation spends LLM quota: practice.use on top of content.paths
  await requireAnyPermission(ACCESS.PRACTICE);
  const defaults = await getRoadmapProfileDefaults().catch(() => null);
  return <NewRoadmapForm defaults={defaults} />;
}

const KIND_OPTIONS: SegmentedOption<"list" | "roadmap">[] = [
  { value: "list", label: "Lists", href: ROUTES.PATHS_NEW },
  { value: "roadmap", label: "Roadmaps", href: ROUTES.ROADMAP_NEW },
];

/** The create flow for one kind tab; each tab is its own route. */
export function NewPath({ isRoadmap }: { isRoadmap: boolean }) {
  return (
    <main className="page-container-sm">
      <Breadcrumb items={[{ label: "Paths", href: ROUTES.PATHS }, { label: "New" }]} />
      <PageHeader
        title={isRoadmap ? "Build my roadmap" : "Create a path"}
        description={
          isRoadmap
            ? "Describe what you want to achieve. AI builds a personalized phase, milestone and module path (coding, DSA, labs, projects), linked to MindForge courses and labs wherever a good match exists."
            : "Track built-in lists, combine 2+ into one deduped path, or leave every path unchecked to build your own from scratch."
        }
      />
      <Segmented ariaLabel="Kind" className="mb-4" itemWidth="6rem" options={KIND_OPTIONS} showLabels value={isRoadmap ? "roadmap" : "list"} />
      {isRoadmap ? <NewRoadmapPanel /> : <NewPathPanel />}
    </main>
  );
}
