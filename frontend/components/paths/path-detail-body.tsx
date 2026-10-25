"use client";

import { useMemo, useState, type ReactNode } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { PanelLeftClose, PanelLeftOpen, Plus } from "lucide-react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { Button } from "@/components/ui/button";
import { GroupExpandProvider } from "@/components/paths/group-expand-context";
import { GroupExpandToggle } from "@/components/paths/group-expand-toggle";
import { GuestContext } from "@/components/paths/guest-context";
import { GuestNotices } from "@/components/paths/guest-notices";
import { NotesPanelProvider } from "@/components/paths/notes-panel-context";
import { PathControls, GROUP_VALUES, STATUS_VALUES, type StatusChoice } from "@/components/paths/path-controls";
import { PathSidebar } from "@/components/paths/path-sidebar";
import { PathGridView } from "@/components/paths/path-grid-view";
import { PathSplitView } from "@/components/paths/path-split-view";
import { PathTable } from "@/components/paths/path-table";
import { GuestProgressProvider, ProgressSyncProvider, useOptimisticItems } from "@/components/paths/progress-sync-context";
import { ProgressMeter } from "@/components/paths/progress-meter";
import { ReplanBanner } from "@/components/paths/replan-banner";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { RevisionSettings } from "@/components/paths/revision-settings";
import { RoadmapGraph } from "@/components/paths/roadmap-graph";
import { PATH_VIEW_MODES, ViewSwitch, type PathViewMode } from "@/components/paths/view-switch";
import { GuestStore } from "@/lib/paths/guest-progress";
import { groupItems, phaseGroups, type GroupBy } from "@/lib/paths/group-items";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import type { LearningPath, PathItem, PathPreferences } from "@/lib/server/paths";

const LIST_VIEWS = ["list", "table"] as const;

interface PathDetailBodyProps {
  path: LearningPath;
  items: PathItem[];
  /** The caller's revision schedule for this path ([] when not tracked). */
  intervals: number[];
  /** The path is on the caller's account: stars, revision, notes and saving work. Otherwise progress stays in the browser. */
  tracked: boolean;
  isOwner: boolean;
  /** The layout and grouping saved on the account; null when there is none (signed out or not tracked). */
  saved: PathPreferences | null;
  /** Community median progress in percent, when the stats are public. */
  medianProgress: number | null;
  /** The path's title block; the actions and the progress sit at its right. */
  header: ReactNode;
  /** The owner's roadmap actions (a three-dot menu), top right. */
  menu: ReactNode;
  /** What to do about a path you do not track, shown under the header. */
  notice: ReactNode;
}

/** Everything below a path's title, the same for lists and roadmaps, signed in or out. */
export function PathDetailBody(props: PathDetailBodyProps) {
  const { path, items, intervals, tracked } = props;
  const ordered = useMemo(() => phaseGroups(items, path.kind), [items, path.kind]);
  return (
    <RevisionScheduleProvider intervals={intervals} pathId={path.id}>
      <ProgressScope items={ordered} slug={path.slug} tracked={tracked}>
        {(base) => (
          <GroupExpandProvider>
            <NotesPanelProvider>
              <Content {...props} items={base} />
            </NotesPanelProvider>
          </GroupExpandProvider>
        )}
      </ProgressScope>
    </RevisionScheduleProvider>
  );
}

// Tracked: progress saves to the account. Otherwise it is kept in this browser, ticks laid over the items.
function ProgressScope({ tracked, items, slug, children }: { tracked: boolean; items: PathItem[]; slug: string; children: (items: PathItem[]) => ReactNode }) {
  const refs = useMemo(() => items.map((i) => i.topic_tag), [items]);
  const store = useMemo(() => new GuestStore("path", slug, refs), [slug, refs]);
  const positions = useMemo(() => new Map(refs.map((ref, i) => [ref, i + 1])), [refs]);
  if (tracked) return <ProgressSyncProvider>{children(items)}</ProgressSyncProvider>;
  return (
    <GuestContext.Provider value={{ store, positions }}>
      <GuestProgressProvider items={items}>{children}</GuestProgressProvider>
    </GuestContext.Provider>
  );
}

function Content({ path, items, tracked, isOwner, saved, medianProgress, header, menu, notice }: PathDetailBodyProps) {
  const isRoadmap = path.kind === "roadmap";
  const views: readonly PathViewMode[] = isRoadmap ? PATH_VIEW_MODES : LIST_VIEWS;
  const search = useSearchParams();
  // URL -> saved on the account -> default
  const [view, setView] = useQueryState("view", parseAsStringLiteral(PATH_VIEW_MODES).withDefault(saved?.view ?? "list"));
  const [groupBy] = useQueryState("group", parseAsStringLiteral(GROUP_VALUES).withDefault(saved?.group_by ?? "topic"));
  const [status] = useQueryState("status", parseAsStringLiteral(STATUS_VALUES).withDefault("all"));
  const [edit] = useQueryState("edit");
  const [adding] = useQueryState("item");
  const [panelOpen, setPanelOpen] = useState(true);
  const shownView = views.includes(view) ? view : views[0];
  const canEdit = tracked && isOwner && !isRoadmap;
  const editing = canEdit && edit === "1";

  const live = useOptimisticItems(items);
  const done = live.filter((i) => i.status === "done").length;
  // filter on what the click just did, but hand the rows the base items (they apply the queued changes themselves)
  const visible = useMemo(() => items.filter((_, i) => matches(live[i], tracked ? status : status === "revisit" || status === "starred" ? "all" : status)), [items, live, status, tracked]);

  const href = (changes: Record<string, string | null>) => {
    const qs = new URLSearchParams(search.toString());
    for (const [k, v] of Object.entries(changes)) {
      if (v === null) qs.delete(k);
      else qs.set(k, v);
    }
    const query = qs.toString();
    return query ? `?${query}` : "?";
  };

  function pickView(next: PathViewMode) {
    void setView(next);
    if (tracked && next !== "map") pathPreferencesSaver.queue({ view: next }, { view: saved?.view ?? null });
  }
  function pickGroup(next: GroupBy) {
    if (tracked) pathPreferencesSaver.queue({ group_by: next }, { group_by: saved?.group_by ?? null });
  }

  const filters = status === "all" ? [] : [status];
  // the Categories box sits left of the content (lg+) when the path is grouped; the map has no groups to jump to
  const sideBox = panelOpen && shownView !== "map" && groupBy !== "none";
  const groups = useMemo(() => (groupBy === "none" ? [] : groupItems(visible, groupBy, path.group_meta)), [visible, groupBy, path.group_meta]);
  const phases = useMemo(() => buildRoadmapTree(visible, path.group_meta), [visible, path.group_meta]);

  const controls = (
    <>
      <PathControls groupBy={groupBy} groupLabel={isRoadmap ? "Phase" : "Topic"} status={status} tracked={tracked} onGroupPick={pickGroup} />
      {groupBy !== "none" && <GroupExpandToggle />}
    </>
  );

  const content =
    visible.length === 0 && items.length > 0 ? (
      <p className="py-6 text-center text-sm text-muted-foreground">Nothing matches this filter.</p>
    ) : shownView === "map" ? (
      <RoadmapGraph phases={phases} />
    ) : shownView === "table" ? (
      <PathGridView filters={filters} groupBy={groupBy} groupMeta={path.group_meta} items={visible} />
    ) : tracked ? (
      <PathSplitView
        cancelAddItemHref={href({ item: null })}
        groupBy={groupBy}
        groupMeta={path.group_meta}
        isAdding={adding === "new"}
        isEditMode={editing}
        isOwner={canEdit}
        items={visible}
        pathId={path.id}
      />
    ) : (
      <PathTable
        cancelAddItemHref=""
        groupBy={groupBy}
        groupMeta={path.group_meta}
        isAdding={false}
        isEditMode={false}
        isOwner={false}
        items={visible}
        pathId={path.id}
      />
    );

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-6">
        <div className="min-w-0 flex-1 basis-80">{header}</div>
        <div className="flex flex-1 flex-col items-end gap-3 sm:flex-none">
          <div className="flex items-center gap-1">
            {tracked && canEdit && editing && adding !== "new" && (
              <Button asChild size="sm" variant="outline">
                <Link href={href({ item: "new" })}>
                  <Plus aria-hidden className="h-4 w-4" />
                  Add problem
                </Link>
              </Button>
            )}
            {tracked && (
              <RevisionSettings isEditMode={editing} isOwner={canEdit} toggleEditModeHref={href({ edit: editing ? null : "1", item: null })} />
            )}
            {menu}
          </div>
          <ProgressMeter done={done} medianProgress={tracked ? null : medianProgress} total={items.length} />
        </div>
      </div>
      {notice}
      {tracked && isRoadmap && path.is_behind && path.status === "active" && <ReplanBanner path={path} />}
      {!tracked && <GuestNotices name={path.name} refs={items.map((i) => i.topic_tag)} slug={path.slug} />}

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex flex-wrap items-center gap-2">{controls}</div>
        <div className="ml-auto flex items-center gap-4">
          {shownView !== "map" && groupBy !== "none" && (
            <Button
              aria-expanded={panelOpen}
              aria-label={panelOpen ? "Hide categories" : "Show categories"}
              className="hidden lg:inline-flex"
              size="sm"
              type="button"
              variant="ghost"
              onClick={() => setPanelOpen((open) => !open)}
            >
              {panelOpen ? <PanelLeftClose aria-hidden className="h-4 w-4" /> : <PanelLeftOpen aria-hidden className="h-4 w-4" />}
              {panelOpen ? "Hide categories" : "Show categories"}
            </Button>
          )}
          <ViewSwitch view={shownView} views={views} onChange={pickView} />
        </div>
      </div>

      <div className={sideBox ? "lg:grid lg:grid-cols-[15rem_1fr] lg:items-start lg:gap-6" : undefined}>
        {sideBox && <PathSidebar groups={groups} />}
        <div className="min-w-0">{content}</div>
      </div>
    </div>
  );
}

function matches(item: PathItem | undefined, status: StatusChoice): boolean {
  if (!item || status === "all") return true;
  if (status === "starred") return item.is_starred;
  return item.status === status;
}
