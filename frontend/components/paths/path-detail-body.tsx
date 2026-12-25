"use client";

import { useIsEntitled } from "@/lib/feature-context";
import { useMediaQuery } from "@nayanjaiswal1/kit/hooks/use-media-query";
import { INSIGHT_VIEW_OPTIONS } from "@/lib/constants";
import { FEATURES } from "@/lib/features";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { List, Map as MapIcon, NotebookText, ChartNoAxesColumn, PanelLeftClose, PanelLeftOpen, PanelRightClose, Pencil, Plus, Table2, X } from "lucide-react";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GroupExpandProvider } from "@/components/paths/group-expand-context";
import { GroupExpandToggle } from "@/components/paths/group-expand-toggle";
import { GuestContext } from "@/components/paths/guest-context";
import { GuestNotices } from "@/components/paths/guest-notices";
import { NotesPanelProvider, useNotesPanel } from "@/components/paths/notes-panel-context";
import { PathControls, STATUS_VALUES, type StatusChoice } from "@/components/paths/path-controls";
import { PathInsightsView } from "@/components/paths/path-insights-view";
import { PathNotesView } from "@/components/paths/path-notes-view";
import { PathSidebar } from "@/components/paths/path-sidebar";
import { PathGridView } from "@/components/paths/path-grid-view";
import { PathSplitView } from "@/components/paths/path-split-view";
import { PathTable } from "@/components/paths/path-table";
import { GuestProgressProvider, ProgressSyncProvider, useOptimisticItems } from "@/components/paths/progress-sync-context";
import { ProgressMeter } from "@/components/paths/progress-meter";
import { ReplanBanner } from "@/components/paths/replan-banner";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { RevisionSettings } from "@/components/paths/revision-settings";
import { StartDateControl } from "@/components/paths/start-date-control";
import { TodayStrip } from "@/components/paths/today-strip";
import { RoadmapGraph } from "@/components/paths/roadmap-graph";
import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";
import { GuestStore } from "@/lib/paths/guest-progress";
import { isGenerated } from "@/lib/paths/generated";
import { DAY_GROUP, groupItems, groupOptions, hasDay, phaseGroups, type GroupBy } from "@/lib/paths/group-items";
import { pathRowId, revealRow } from "@/lib/paths/row-id";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import { parseSolvedRange, solvedInRange } from "@/lib/paths/solved-filter";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import type { PathMistake } from "@/lib/server/mistakes";
import type { LearningPath, PathItem, PathPreferences } from "@/lib/server/paths";
import { isDone, isOpen } from "@/lib/paths/status";

const VIEW_OPTIONS = {
  list: { value: "list", label: "List view", icon: List },
  table: { value: "table", label: "Table view", icon: Table2 },
  map: { value: "map", label: "Map view", icon: MapIcon },
  notes: { value: "notes", label: "Notes view", icon: NotebookText },
  insights: { value: "insights", label: "Insights", icon: ChartNoAxesColumn },
  analytics: { value: "analytics", label: "Analytics", icon: ChartNoAxesColumn },
} as const satisfies Record<string, SegmentedOption<string>>;
type PathViewMode = keyof typeof VIEW_OPTIONS;
const PATH_VIEW_MODES = ["list", "table", "map", "notes", "insights", "analytics"] as const;
const LIST_VIEWS = ["list", "table"] as const;
const GENERATED_VIEWS = ["list", "table", "map"] as const;

interface PathDetailBodyProps {
  path: LearningPath;
  items: PathItem[];
  intervals: number[];
  tracked: boolean;
  isOwner: boolean;
  saved: PathPreferences | null;
  medianProgress: number | null;
  header: ReactNode;
  menu: ReactNode;
  notice: ReactNode;
  placement: ReactNode;
  buddy: ReactNode;
  dailyLog: string;
  mistakes: PathMistake[];
}

export function PathDetailBody(props: PathDetailBodyProps) {
  const { path, items, intervals, tracked } = props;
  const ordered = useMemo(() => phaseGroups(items), [items]);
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

function Content({ path, items, tracked, isOwner, saved, medianProgress, header, menu, notice, placement, buddy, dailyLog, mistakes }: PathDetailBodyProps) {
  const generated = isGenerated(path);
  const listOn = useIsEntitled(FEATURES.PATH_LIST_VIEW);
  const search = useSearchParams();
  const [view, setView] = useQueryState("view", parseAsStringLiteral(PATH_VIEW_MODES).withDefault(saved?.view ?? "list"));
  const planned = useMemo(() => items.some(hasDay), [items]);
  const [groupParam] = useQueryState("group", parseAsString.withDefault(saved?.group_by ?? (planned ? DAY_GROUP : "topic")));
  const [status, setStatus] = useQueryState("status", parseAsStringLiteral(STATUS_VALUES).withDefault("all"));
  const [solvedParam, setSolved] = useQueryState("solved", parseAsString);
  const solved = useMemo(() => parseSolvedRange(solvedParam), [solvedParam]);
  const [edit] = useQueryState("edit");
  const [adding] = useQueryState("item");
  const [panelOpen, setPanelOpen] = useState(true);
  const notes = useNotesPanel();
  const canEdit = tracked && isOwner;
  const editing = canEdit && edit === "1";
  // Phones: the wide table does not fit, so the list replaces it.
  const phone = useMediaQuery("(max-width: 639px)");
  const views: readonly PathViewMode[] = [...(generated ? GENERATED_VIEWS : LIST_VIEWS), ...(tracked ? (["notes"] as const) : [])].filter(
    (v) => (phone ? v !== "table" : v !== "list" || listOn || editing),
  );
  const shownView = (view === "insights" || view === "analytics") && tracked ? view : views.includes(view) ? view : views[0];
  const inInsights = shownView === "insights" || shownView === "analytics";

  const live = useOptimisticItems(items);
  const done = live.filter((i) => isDone(i.status)).length;
  const visible = useMemo(
    () =>
      items.filter(
        (_, i) =>
          matches(live[i], tracked ? status : status === "revisit" || status === "starred" ? "all" : status) && (!solved || (live[i] !== undefined && solvedInRange(live[i], solved))),
      ),
    [items, live, status, tracked, solved],
  );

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
    if (tracked && next !== "map" && next !== "notes" && next !== "insights" && next !== "analytics") pathPreferencesSaver.queue({ view: next }, { view: saved?.view ?? null });
  }
  function pickGroup(next: GroupBy) {
    if (tracked) pathPreferencesSaver.queue({ group_by: next }, { group_by: saved?.group_by ?? null });
  }

  const options = useMemo(() => groupOptions(items, generated ? "Phase" : "Topic"), [items, generated]);
  const groupBy = options.some((o) => o.value === groupParam) ? groupParam : planned ? DAY_GROUP : "topic";
  const filters = status === "all" ? [] : [status];
  const groups = useMemo(() => (groupBy === "none" ? [] : groupItems(visible, groupBy, path.group_meta)), [visible, groupBy, path.group_meta]);
  const notesShown = notes.open && shownView === "list";
  const flat = shownView === "map" || shownView === "notes" || inInsights;
  const sideBox = panelOpen && !notesShown && !flat && groups.length > 0;
  const firstOpen = useRef<string | null>(null);
  const firstOpenId = (groupBy === "none" ? visible : groups.flatMap((g) => g.items)).find((i) => !isDone(live.find((l) => l.id === i.id)?.status ?? "new"))?.id ?? null;
  useEffect(() => {
    firstOpen.current = firstOpenId;
  });
  useEffect(() => {
    if (!tracked || window.location.hash || !firstOpen.current) return;
    revealRow(pathRowId(firstOpen.current));
  }, [tracked]);
  const phases = useMemo(() => buildRoadmapTree(visible, path.group_meta), [visible, path.group_meta]);

  const clearFilter = (
    <Button size="sm" variant="outline" onClick={() => { void setStatus(null, { history: "replace", scroll: false }); void setSolved(null, { history: "replace", scroll: false }); }}>
      Clear filter
    </Button>
  );
  const controls = (
    <>
      <PathControls grouped={!flat} groupBy={groupBy} groupOptions={options} solved={solved} status={status} tracked={tracked} onGroupPick={pickGroup} />
      {groupBy !== "none" && !flat && <GroupExpandToggle />}
    </>
  );

  const content =
    inInsights ? (
      <PathInsightsView analytics={shownView === "analytics"} items={live} />
    ) : visible.length === 0 && items.length > 0 ? (
      <div className="flex flex-col items-center gap-3 py-6 text-center text-sm text-muted-foreground">
        <p>Nothing matches this filter.</p>
        {clearFilter}
      </div>
    ) : shownView === "map" ? (
      <RoadmapGraph phases={phases} />
    ) : shownView === "notes" ? (
      <PathNotesView clearFilter={status !== "all" || solved ? clearFilter : null} items={visible} mistakes={mistakes} />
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
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
        <div className="flex min-w-0 flex-1 basis-80 flex-col gap-2">
          {header}
          {notice}
        </div>
        <div className="flex flex-1 flex-wrap items-center justify-end gap-3 sm:flex-none">
          <ProgressMeter done={done} medianProgress={tracked ? null : medianProgress} total={items.length} />
          <div className="flex items-center gap-1">
            {tracked && canEdit && editing && adding !== "new" && (
              <Button asChild size="sm" variant="outline">
                <Link href={href({ item: "new" })}>
                  <Plus aria-hidden className="h-4 w-4" />
                  Add problem
                </Link>
              </Button>
            )}
            {tracked && canEdit && (
              <Button asChild size="sm" variant={editing ? "secondary" : "outline"}>
                <Link href={href({ edit: editing ? null : "1", item: null, ...(editing ? {} : { view: "list" }) })}>
                  <Pencil aria-hidden className="h-4 w-4" />
                  {editing ? "Done editing" : "Edit items"}
                </Link>
              </Button>
            )}
            {tracked && <RevisionSettings items={live} slug={path.slug} />}
            {buddy}
            {menu}
          </div>
        </div>
      </div>
      {tracked && (path.is_behind || path.is_ahead) && path.status === "active" && <ReplanBanner path={path} />}
      {placement}
      {!tracked && <GuestNotices />}
      {tracked && planned && <StartDateControl key={path.id} pathId={path.id} startedOn={path.started_on ?? null} remindTime={path.remind_time ?? null} />}
      {tracked && planned && <TodayStrip authoring={editing} currentDay={path.current_day ?? 1} initialLog={dailyLog} items={live} paused={Boolean(path.paused_since)} pathId={path.id} />}

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex flex-wrap items-center gap-2">{inInsights ? <Segmented ariaLabel="Insights section" options={INSIGHT_VIEW_OPTIONS} showLabels value={shownView} onChange={(next) => void setView(next)} /> : controls}</div>
        <div className="ml-auto flex items-center gap-4">
          {notes.open && shownView === "list" && (
            <>
              <Button size="sm" type="button" variant={notes.editing ? "secondary" : "outline"} onClick={notes.toggleEditing}>
                <Pencil aria-hidden className="h-4 w-4" />
                {notes.editing ? "Done editing notes" : "Edit notes"}
              </Button>
              <Button size="sm" type="button" variant="ghost" onClick={notes.closePanel}>
                <PanelRightClose aria-hidden className="h-4 w-4" />
                Hide notes
              </Button>
            </>
          )}
          {!flat && !notesShown && groupBy !== "none" && (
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
          {inInsights ? (
            <Button size="sm" type="button" variant="outline" onClick={() => void setView(null)}>
              <X aria-hidden className="h-4 w-4" />
              Close insights
            </Button>
          ) : (
            views.length > 1 && <Segmented ariaLabel="View" options={views.map((v) => VIEW_OPTIONS[v])} value={shownView} onChange={pickView} />
          )}
        </div>
      </div>

      <div className={sideBox ? "lg:grid lg:grid-cols-[15rem_1fr] lg:items-start lg:gap-6" : undefined}>
        {sideBox ? (
          <div className="flex flex-col gap-4 lg:self-stretch">
            <PathSidebar groups={groups} title={options.find((o) => o.value === groupBy)?.label ?? "Contents"} />
          </div>
        ) : null}
        <div className="min-w-0">{content}</div>
      </div>
    </div>
  );
}

function matches(item: PathItem | undefined, status: StatusChoice): boolean {
  if (!item || status === "all") return true;
  if (status === "starred") return item.is_starred;
  if (status === "todo") return isOpen(item.status);
  if (status === "done") return isDone(item.status);
  return item.status === "gap";
}
