import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Plus } from "lucide-react";

import ROUTES from "@/lib/routes";
import { getPathItems, getPathPreferences, getUserPaths, type PathPreferences } from "@/lib/server/paths";
import { Button } from "@/components/ui/button";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { PathSplitView } from "@/components/paths/path-split-view";
import type { GroupBy } from "@/lib/paths/group-items";
import { GroupToggle } from "@/components/paths/group-toggle";
import { PathGridView } from "@/components/paths/path-grid-view";
import { ViewToggle, type PathView } from "@/components/paths/view-toggle";
import { StatusFilterToggle, type StatusFilter } from "@/components/paths/status-filter-toggle";
import { GroupExpandProvider } from "@/components/paths/group-expand-context";
import { NotesPanelProvider } from "@/components/paths/notes-panel-context";
import { GroupExpandToggle } from "@/components/paths/group-expand-toggle";
import { ProgressSyncProvider } from "@/components/paths/progress-sync-context";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { RevisionSettings } from "@/components/paths/revision-settings";
import { RoadmapDetail } from "@/components/paths/roadmap-detail";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Paths" };

const VALID_GROUP_BY: GroupBy[] = ["none", "topic", "difficulty"];

interface PathDetailPageProps {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ item?: string; group?: string; edit?: string; filter?: string; view?: string }>;
}

const VALID_STATUS_FILTERS: StatusFilter[] = ["done", "revisit", "starred"];

function pathHref(slug: string, params: Record<string, string | undefined>): string {
  const qs = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value) qs.set(key, value);
  }
  const query = qs.toString();
  return `${ROUTES.learningPath(slug)}${query ? `?${query}` : ""}`;
}

export default async function PathDetailPage({ params, searchParams }: PathDetailPageProps) {
  const { slug } = await params;
  const { item, group, edit, filter, view } = await searchParams;
  const isAddingItem = item === "new";
  const isEditMode = edit === "1";
  const activeFilters = new Set(
    (filter?.split(",") ?? []).filter((f): f is StatusFilter => VALID_STATUS_FILTERS.includes(f as StatusFilter)),
  );

  // Parallel: items don't depend on the path list. A slug the user doesn't
  // have makes getPathItems fail — swallowed here so notFound() still wins.
  const [userPaths, itemsResponse, preferences] = await Promise.all([
    getUserPaths(),
    getPathItems(slug).catch(() => null),
    getPathPreferences().catch((): PathPreferences => ({ view: null, group_by: null })),
  ]);
  if (!itemsResponse) notFound();
  const activePath = userPaths.find((s) => s.slug === slug);

  // Roadmaps render their own phase/milestone view; a signed-in non-owner may open a public one read-only.
  if (itemsResponse.path.kind === "roadmap") {
    return (
      <RoadmapDetail
        intervals={itemsResponse.revision_intervals}
        items={itemsResponse.items}
        mode={activePath?.role === "owner" ? "owner" : "viewer"}
        path={itemsResponse.path}
      />
    );
  }
  if (!activePath) notFound();

  // What the URL says wins (the toggles always spell their choice out); a bare URL opens the way the user last
  // left paths, which is saved on their account; otherwise the defaults.
  const pathView: PathView = view === "table" || view === "list" ? view : (preferences.view ?? "list");
  const isTableView = pathView === "table";
  const groupBy: GroupBy = VALID_GROUP_BY.includes(group as GroupBy) ? (group as GroupBy) : (preferences.group_by ?? "none");

  const visibleItems =
    activeFilters.size === 0
      ? itemsResponse.items
      : itemsResponse.items.filter(
          (i) =>
            (activeFilters.has("done") && i.status === "done") ||
            (activeFilters.has("revisit") && i.status === "revisit") ||
            (activeFilters.has("starred") && i.is_starred),
        );

  const carryParams = {
    group: groupBy,
    edit: isEditMode ? "1" : undefined,
    filter: activeFilters.size > 0 ? [...activeFilters].join(",") : undefined,
    view: pathView,
  };
  const basePathUrl = pathHref(slug, carryParams);
  const toggleEditModeHref = pathHref(slug, { ...carryParams, edit: isEditMode ? undefined : "1" });
  const addItemHref = pathHref(slug, { ...carryParams, item: "new" });

  const totalCount = itemsResponse.items.length;
  const solvedCount = itemsResponse.items.filter((i) => i.status === "done").length;
  const solvedPct = totalCount > 0 ? Math.round((solvedCount / totalCount) * 100) : 0;

  return (
    <main className="page-container">
      <Breadcrumb items={[{ label: "Paths", href: ROUTES.PATHS }, { label: activePath.name }]} />

      <GroupExpandProvider>
        <NotesPanelProvider>
          <RevisionScheduleProvider intervals={itemsResponse.revision_intervals} pathId={itemsResponse.path.id}>
            <ProgressSyncProvider>
              <PageHeader
                alignStart
                description={activePath.description ?? undefined}
                title={activePath.name}
              >
                <div className="flex items-center gap-3 pt-1">
                  {totalCount > 0 && (
                    <div className="flex w-72 items-center gap-3">
                      <div className="progress-track h-3">
                        <div
                          className="progress-fill progress-fill-success"
                          style={{ "--progress": `${solvedPct}%` } as React.CSSProperties}
                        />
                      </div>
                      <span className="shrink-0 text-sm font-medium tabular-nums text-muted-foreground">
                        {solvedCount}/{totalCount} solved
                      </span>
                    </div>
                  )}
                  <RevisionSettings
                    isEditMode={isEditMode}
                    isOwner={activePath.role === "owner"}
                    toggleEditModeHref={toggleEditModeHref}
                  />
                  {activePath.role === "owner" && isEditMode && !isAddingItem && (
                    <Button asChild size="sm" variant="outline">
                      <Link href={addItemHref}>
                        <Plus aria-hidden className="h-4 w-4" />
                        Add problem
                      </Link>
                    </Button>
                  )}
                </div>
              </PageHeader>
              <div className="mb-4 flex flex-wrap items-center gap-2">
                <StatusFilterToggle
                  activeFilters={activeFilters}
                  activeSlug={slug}
                  extraParams={{ group: carryParams.group, edit: carryParams.edit, view: carryParams.view }}
                />
                <GroupToggle
                  activeSlug={slug}
                  extraParams={{ filter: carryParams.filter, edit: carryParams.edit, view: carryParams.view }}
                  groupBy={groupBy}
                  saved={preferences.group_by}
                />
                <div className="ml-auto flex items-center gap-4">
                  {groupBy !== "none" && <GroupExpandToggle />}
                  <ViewToggle
                    activeSlug={slug}
                    extraParams={{ group: carryParams.group, filter: carryParams.filter, edit: carryParams.edit }}
                    saved={preferences.view}
                    view={pathView}
                  />
                </div>
              </div>
              {isTableView ? (
                <PathGridView filters={[...activeFilters]} groupBy={groupBy} items={visibleItems} />
              ) : (
                <PathSplitView
                  cancelAddItemHref={basePathUrl}
                  groupBy={groupBy}
                  isAdding={isAddingItem}
                  isEditMode={isEditMode}
                  isOwner={activePath.role === "owner"}
                  items={visibleItems}
                  pathId={itemsResponse.path.id}
                />
              )}
            </ProgressSyncProvider>
          </RevisionScheduleProvider>
        </NotesPanelProvider>
      </GroupExpandProvider>
    </main>
  );
}
