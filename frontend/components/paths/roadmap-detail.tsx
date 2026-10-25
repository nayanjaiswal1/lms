import Link from "next/link";
import { Sparkles, TriangleAlert } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ArchiveRoadmapButton } from "@/components/paths/archive-roadmap-button";
import { DeleteRoadmapButton } from "@/components/paths/delete-roadmap-button";
import { ForkRoadmapButton } from "@/components/paths/fork-roadmap-button";
import { ProgressSyncProvider } from "@/components/paths/progress-sync-context";
import { PublishRoadmapToggle } from "@/components/paths/publish-roadmap-toggle";
import { GuestRoadmap } from "@/components/paths/guest-roadmap";
import { PresenceStrip } from "@/components/paths/presence-strip";
import { UseWithAi } from "@/components/paths/use-with-ai";
import { RegenerateRoadmapButton } from "@/components/paths/regenerate-roadmap-button";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { RoadmapTree } from "@/components/paths/roadmap-tree";
import { RoadmapView } from "@/components/paths/roadmap-view";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { IconMessage } from "@/components/shared/icon-message";
import ROUTES from "@/lib/routes";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import type { LearningPath, PathItem } from "@/lib/server/paths";
import type { PresenceStats } from "@/lib/server/presence";

interface RoadmapDetailProps {
  path: LearningPath;
  items: PathItem[];
  /** The caller's revision schedule for this roadmap. */
  intervals: number[];
  /** owner: editable; viewer: signed-in non-owner of a public roadmap; anon: signed out. */
  mode: "owner" | "viewer" | "anon";
  /** Anonymous community stats (anon mode); null/absent renders the page without the strip. */
  stats?: PresenceStats | null;
  /** Site origin for the MCP URL and exported skill (anon mode). */
  origin?: string;
}

export function RoadmapDetail({ path, items, intervals, mode, stats = null, origin = "" }: RoadmapDetailProps) {
  const owner = mode === "owner";
  const status = path.status ?? "active";

  return (
    <main className="page-container">
      {/* ponytail: meta-refresh polls the server component while generating, so no client
          interval/useEffect is needed; the tag disappears once status leaves 'generating'. */}
      {status === "generating" && <meta content="3" httpEquiv="refresh" />}

      {mode !== "anon" && (
        <Breadcrumb items={[{ href: ROUTES.ROADMAPS, label: "Roadmaps" }, { label: path.name }]} />
      )}

      <div className="mb-4 flex flex-col gap-1">
        <div className="flex flex-wrap items-center gap-2">
          <h1 className="page-title">{path.name}</h1>
          {owner && <Badge variant="outline">{status}</Badge>}
          {!owner && path.target_role && <Badge variant="outline">{path.target_role}</Badge>}
          {!owner && path.skill_level && <Badge variant="outline">{path.skill_level}</Badge>}
        </div>
        {path.goal_description && <p className="text-sm text-muted-foreground">{path.goal_description}</p>}
      </div>

      {status === "generating" && (
        <IconMessage className="ai-surface p-6" icon={Sparkles} size="md" tone="ai" variant="plain">
          AI is building your personalized roadmap: phases, milestones, and modules tailored to your goal. This page
          refreshes automatically.
        </IconMessage>
      )}

      {status === "failed" && owner && (
        <div className="flex flex-col gap-3 rounded-lg border border-destructive/30 bg-destructive/10 p-6">
          <div className="flex items-center gap-2 text-destructive">
            <TriangleAlert aria-hidden className="h-5 w-5" />
            <span className="font-medium">Generation failed</span>
          </div>
          <p className="text-sm text-muted-foreground">
            {path.generation_error ?? "Something went wrong while generating this roadmap."}
          </p>
          <div className="flex flex-wrap gap-2">
            <RegenerateRoadmapButton pathId={path.id} />
            <DeleteRoadmapButton pathId={path.id} />
          </div>
        </div>
      )}

      {status !== "generating" && status !== "failed" && owner && (
        <>
          <div className="mb-6 flex flex-wrap justify-end gap-2">
            <RegenerateRoadmapButton pathId={path.id} />
            <PublishRoadmapToggle isPublic={Boolean(path.is_public)} pathId={path.id} />
            <ArchiveRoadmapButton archived={status === "archived"} pathId={path.id} />
            <DeleteRoadmapButton pathId={path.id} />
          </div>
          <RevisionScheduleProvider intervals={intervals} pathId={path.id}>
            <ProgressSyncProvider>
              <RoadmapView items={items} path={path} />
            </ProgressSyncProvider>
          </RevisionScheduleProvider>
        </>
      )}

      {status !== "generating" && status !== "failed" && !owner && (
        <>
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-muted/40 p-4">
            <span className="text-sm text-muted-foreground">
              {mode === "viewer"
                ? "Viewing read-only. Start it to get your own copy with progress, notes and revision; progress you ticked as a guest is imported."
                : "Tick items off as you go; it stays in this browser. Sign up to keep it on your account."}
            </span>
            {mode === "viewer" ? (
              <ForkRoadmapButton pathId={path.id} refs={items.map((i) => i.topic_tag)} slug={path.slug} />
            ) : (
              <Button asChild size="sm">
                <Link href={ROUTES.REGISTER}>Sign up free</Link>
              </Button>
            )}
          </div>
          {mode === "anon" ? (
            <div className="flex flex-col gap-6">
              <PresenceStrip questions={items.length} stats={stats} />
              <GuestRoadmap items={items} medianProgress={stats?.visible ? stats.median_progress : null} path={path} />
              <UseWithAi name={path.name} origin={origin} slug={path.slug} />
            </div>
          ) : (
            <RoadmapTree phases={buildRoadmapTree(items, path.group_meta)} readOnly />
          )}
        </>
      )}
    </main>
  );
}
