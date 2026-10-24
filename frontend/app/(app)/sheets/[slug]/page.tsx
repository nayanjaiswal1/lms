import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Plus } from "lucide-react";

import ROUTES from "@/lib/routes";
import { getSheetItems, getSheetPreferences, getUserSheets, type SheetPreferences } from "@/lib/server/sheets";
import { Button } from "@/components/ui/button";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { SheetSplitView } from "@/components/sheets/sheet-split-view";
import type { GroupBy } from "@/lib/sheets/group-items";
import { GroupToggle } from "@/components/sheets/group-toggle";
import { SheetGridView } from "@/components/sheets/sheet-grid-view";
import { ViewToggle, type SheetView } from "@/components/sheets/view-toggle";
import { StatusFilterToggle, type StatusFilter } from "@/components/sheets/status-filter-toggle";
import { GroupExpandProvider } from "@/components/sheets/group-expand-context";
import { NotesPanelProvider } from "@/components/sheets/notes-panel-context";
import { GroupExpandToggle } from "@/components/sheets/group-expand-toggle";
import { ProgressSyncProvider } from "@/components/sheets/progress-sync-context";
import { RevisionScheduleProvider } from "@/components/sheets/revision-schedule-context";
import { RevisionSettings } from "@/components/sheets/revision-settings";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Sheet Tracker" };

const VALID_GROUP_BY: GroupBy[] = ["none", "topic", "difficulty"];

interface SheetDetailPageProps {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ item?: string; group?: string; edit?: string; filter?: string; view?: string }>;
}

const VALID_STATUS_FILTERS: StatusFilter[] = ["done", "revisit", "starred"];

function sheetHref(slug: string, params: Record<string, string | undefined>): string {
  const qs = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value) qs.set(key, value);
  }
  const query = qs.toString();
  return `${ROUTES.sheet(slug)}${query ? `?${query}` : ""}`;
}

export default async function SheetDetailPage({ params, searchParams }: SheetDetailPageProps) {
  const { slug } = await params;
  const { item, group, edit, filter, view } = await searchParams;
  const isAddingItem = item === "new";
  const isEditMode = edit === "1";
  const activeFilters = new Set(
    (filter?.split(",") ?? []).filter((f): f is StatusFilter => VALID_STATUS_FILTERS.includes(f as StatusFilter)),
  );

  // Parallel: items don't depend on the sheet list. A slug the user doesn't
  // have makes getSheetItems fail — swallowed here so notFound() still wins.
  const [userSheets, itemsResponse, preferences] = await Promise.all([
    getUserSheets(),
    getSheetItems(slug).catch(() => null),
    getSheetPreferences().catch((): SheetPreferences => ({ view: null, group_by: null })),
  ]);
  const activeSheet = userSheets.find((s) => s.slug === slug);
  if (!activeSheet || !itemsResponse) notFound();

  // What the URL says wins (the toggles always spell their choice out); a bare URL opens the way the user last
  // left sheets, which is saved on their account; otherwise the defaults.
  const sheetView: SheetView = view === "table" || view === "list" ? view : (preferences.view ?? "list");
  const isTableView = sheetView === "table";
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
    view: sheetView,
  };
  const baseSheetUrl = sheetHref(slug, carryParams);
  const toggleEditModeHref = sheetHref(slug, { ...carryParams, edit: isEditMode ? undefined : "1" });
  const addItemHref = sheetHref(slug, { ...carryParams, item: "new" });

  const totalCount = itemsResponse.items.length;
  const solvedCount = itemsResponse.items.filter((i) => i.status === "done").length;
  const solvedPct = totalCount > 0 ? Math.round((solvedCount / totalCount) * 100) : 0;

  return (
    <main className="page-container">
      <Breadcrumb items={[{ label: "Sheets", href: ROUTES.SHEETS }, { label: activeSheet.name }]} />

      <GroupExpandProvider>
        <NotesPanelProvider>
          <RevisionScheduleProvider intervals={itemsResponse.revision_intervals} sheetId={itemsResponse.sheet.id}>
            <ProgressSyncProvider>
              <PageHeader
                alignStart
                description={activeSheet.description ?? undefined}
                title={activeSheet.name}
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
                    isOwner={activeSheet.role === "owner"}
                    toggleEditModeHref={toggleEditModeHref}
                  />
                  {activeSheet.role === "owner" && isEditMode && !isAddingItem && (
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
                    view={sheetView}
                  />
                </div>
              </div>
              {isTableView ? (
                <SheetGridView filters={[...activeFilters]} groupBy={groupBy} items={visibleItems} />
              ) : (
                <SheetSplitView
                  cancelAddItemHref={baseSheetUrl}
                  groupBy={groupBy}
                  isAdding={isAddingItem}
                  isEditMode={isEditMode}
                  isOwner={activeSheet.role === "owner"}
                  items={visibleItems}
                  sheetId={itemsResponse.sheet.id}
                />
              )}
            </ProgressSyncProvider>
          </RevisionScheduleProvider>
        </NotesPanelProvider>
      </GroupExpandProvider>
    </main>
  );
}
