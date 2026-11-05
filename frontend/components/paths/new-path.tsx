
import ROUTES from "@/lib/routes";
import { ACCESS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import {
  getPublicPaths,
  getGenerateProfileDefaults,
  getPathItems,
  getUserPaths,
  type PathItem,
} from "@/lib/server/paths";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { NewGeneratedPathForm } from "@/components/paths/new-generated-path-form";
import { Segmented, type SegmentedOption } from "@/components/shared/segmented";
import { TrackOrCombinePanel } from "@/components/paths/track-or-combine-panel";
import { PageHeader } from "@/components/shared/page-header";
import { isGenerated } from "@/lib/paths/generated";

async function NewPathPanel() {
  const [userPaths, publicPaths] = await Promise.all([getUserPaths(), getPublicPaths()]);
  // Combine merges item lists, so a generated path (with its phases) is not offered.
  const ownLists = userPaths.filter((s) => !isGenerated(s));
  const trackedIds = new Set(userPaths.map((s) => s.id));
  const startablePaths = publicPaths.filter((s) => !trackedIds.has(s.id) && !isGenerated(s));

  const allPaths = [...ownLists, ...startablePaths];
  const itemsByPathId: Record<string, PathItem[]> = {};
  const itemsResults = await Promise.all(allPaths.map((s) => getPathItems(s.slug)));
  itemsResults.forEach((result, i) => {
    itemsByPathId[allPaths[i].id] = result.items;
  });

  return <TrackOrCombinePanel itemsByPathId={itemsByPathId} startablePaths={startablePaths} userPaths={ownLists} />;
}

async function NewGeneratedPathPanel() {
  // AI generation spends LLM quota: practice.use on top of content.paths
  await requireAnyPermission(ACCESS.PRACTICE);
  const defaults = await getGenerateProfileDefaults().catch(() => null);
  return <NewGeneratedPathForm defaults={defaults} />;
}

const MODE_OPTIONS: SegmentedOption<"manual" | "generate">[] = [
  { value: "manual", label: "Create manually", href: ROUTES.PATHS_NEW },
  { value: "generate", label: "Generate with AI", href: ROUTES.PATHS_GENERATE },
];

/** The create flow: build a path by hand or have AI generate one from a goal; each mode is its own route. */
export function NewPath({ generate }: { generate: boolean }) {
  return (
    <main className="page-container-sm">
      <Breadcrumb items={[{ label: "Paths", href: ROUTES.PATHS }, { label: "New" }]} />
      <PageHeader
        title={generate ? "Generate a path" : "Create a path"}
        description={
          generate
            ? "Describe what you want to achieve. AI builds a personalized phase, milestone and module path (coding, DSA, labs, projects), linked to MindForge courses and labs wherever a good match exists."
            : "Track built-in lists, combine 2+ into one deduped path, or leave every path unchecked to build your own from scratch."
        }
      />
      <Segmented ariaLabel="Create mode" className="mb-4" itemWidth="9rem" options={MODE_OPTIONS} showLabels value={generate ? "generate" : "manual"} />
      {generate ? <NewGeneratedPathPanel /> : <NewPathPanel />}
    </main>
  );
}
