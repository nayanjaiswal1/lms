"use client";

import { useMemo } from "react";
import { toast } from "sonner";
import { Copy, Link2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { GuestContext, useGuest } from "@/components/paths/guest-context";
import { RoadmapTree } from "@/components/paths/roadmap-tree";
import { GuestStore } from "@/lib/paths/guest-progress";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import { describeProgress, positionsOf } from "@/lib/paths/progress-link";
import type { LearningPath, PathItem } from "@/lib/server/paths";

interface GuestRoadmapProps {
  path: LearningPath;
  items: PathItem[];
  /** Community median progress in percent, when the stats are public. */
  medianProgress: number | null;
}

/** A public roadmap for a signed-out visitor: tick items off (kept in this browser) and see how far along they are. */
export function GuestRoadmap({ path, items, medianProgress }: GuestRoadmapProps) {
  const ordered = useMemo(() => [...items].sort((a, b) => a.order_index - b.order_index), [items]);
  const refs = useMemo(() => ordered.map((i) => i.topic_tag), [ordered]);
  const store = useMemo(() => new GuestStore("path", path.slug, refs), [path.slug, refs]);
  const positions = useMemo(() => new Map(refs.map((ref, i) => [ref, i + 1])), [refs]);
  const phases = useMemo(() => buildRoadmapTree(ordered, path.group_meta), [ordered, path.group_meta]);

  return (
    <GuestContext.Provider value={{ store, positions }}>
      <div className="flex flex-col gap-4">
        <GuestHeader medianProgress={medianProgress} name={path.name} refs={refs} slug={path.slug} />
        <RoadmapTree guest phases={phases} />
      </div>
    </GuestContext.Provider>
  );
}

function GuestHeader({ name, slug, refs, medianProgress }: { name: string; slug: string; refs: string[]; medianProgress: number | null }) {
  const { store, state } = useGuest();
  const total = refs.length;
  const done = state.done.size;
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  const today = state.today;

  async function copyProgress() {
    await navigator.clipboard.writeText(describeProgress(name, slug, positionsOf(state.done, refs), total));
    toast.success("Progress copied. Paste it to your AI assistant.");
  }

  return (
    <section aria-label="Your progress" className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm">
          <span className="font-medium">Your progress</span>{" "}
          <span className="tabular-nums text-muted-foreground">
            {done} / {total}
          </span>
        </p>
        <Button size="sm" type="button" variant="outline" onClick={copyProgress}>
          <Copy aria-hidden className="h-4 w-4" />
          Copy my progress
        </Button>
      </div>
      <div className="relative">
        <div aria-hidden className="progress-track h-3">
          <div className="progress-fill" style={{ "--progress": `${pct}%` } as React.CSSProperties} />
        </div>
        {medianProgress !== null && (
          <span
            aria-hidden
            className="absolute -top-1 bottom-[-4px] w-0.5 bg-foreground left-(--median)"
            style={{ "--median": `${medianProgress}%` } as React.CSSProperties}
            title={`Median learner: ${medianProgress}%`}
          />
        )}
      </div>
      {medianProgress !== null && <p className="text-xs text-muted-foreground">The line marks the median learner ({medianProgress}%).</p>}

      {today && (
        <p className="text-sm">
          <span className="font-medium">Today:</span> items {today.from}
          {today.to > today.from ? `–${today.to}` : ""} (highlighted below)
        </p>
      )}
      {!state.persisted && (
        <output className="text-sm text-muted-foreground">
          Your browser is blocking storage, so this progress won&apos;t be remembered after you leave.
        </output>
      )}
      {state.linkError && (
        <div className="flex items-center justify-between gap-3 rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm" role="alert">
          <span>{state.linkError}</span>
          <Button size="sm" type="button" variant="ghost" onClick={() => store.dismissLink()}>
            Dismiss
          </Button>
        </div>
      )}
      {state.pendingLink && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-border bg-muted/40 p-3 text-sm" role="alert">
          <span className="flex items-center gap-2">
            <Link2 aria-hidden className="h-4 w-4" />
            {state.pendingLink.refs.length > 0
              ? `Apply ${state.pendingLink.refs.length} items from this link?`
              : "Apply the study plan from this link?"}
          </span>
          <span className="flex gap-2">
            <Button size="sm" type="button" onClick={() => store.applyLink()}>
              Apply
            </Button>
            <Button size="sm" type="button" variant="ghost" onClick={() => store.dismissLink()}>
              Dismiss
            </Button>
          </span>
        </div>
      )}
    </section>
  );
}
