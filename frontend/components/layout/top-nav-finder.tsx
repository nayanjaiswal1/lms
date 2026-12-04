"use client";

import { Fragment, useRef, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { Check, ChevronRight, ChevronsUpDown, Search } from "lucide-react";
import { TopNavCrumbs } from "@/components/layout/top-nav-crumbs";
import { findPageSearch } from "@/components/layout/top-bar";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Command, CommandEmpty, CommandGroup, CommandItem, CommandList } from "@/components/ui/command";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Popover, PopoverAnchor, PopoverContent } from "@/components/ui/popover";
import { useKeyboardShortcut } from "@/hooks/use-keyboard-shortcut";
import { buildGroups, finderLevels, type Inside, type Row } from "@/lib/finder/groups";
import { usePageVisitTracker } from "@/hooks/use-page-visit-tracker";
import { getFinderObjectAction, getFinderScopeAction, type FinderGroup } from "@/lib/finder/scope-actions";
import { revealRow } from "@/lib/paths/row-id";
import { clearPageHighlight, highlightInPage } from "@/lib/finder/page-highlight";
import { getVisitListsAction } from "@/lib/finder/visit-actions";
import { NO_VISITS, type VisitLists } from "@/lib/finder/visits";
import type { NavGroup } from "@/lib/nav";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";
import { cn } from "@/lib/utils";

type Item = NavGroup["items"][number];

interface TopNavFinderProps {
  /** Listed while the box is empty: the browsable menu. */
  sections: NavGroup[];
  /** Searched once the user types: every page they can reach. */
  allItems: Item[];
  onPath: (item: Item) => boolean;
}

interface SearchState {
  query: string;
  /** Row moved to with the arrows; typing clears it so the first row is selected again. */
  picked: string;
  /** Courses, paths and what is inside the current one; loaded the first time the box or a › opens. */
  scope: FinderGroup[];
  /** Index into the levels, 0 = everything. */
  level: number;
  /** The objects Tab stepped into, outermost first (Labs, then Django); the last one is listed. */
  trail: Inside[];
  /** Your most recent and most opened pages; refreshed each time the box opens. */
  visits: VisitLists;
}

const EMPTY_SEARCH: SearchState = { query: "", picked: "", scope: [], level: 0, trail: [], visits: NO_VISITS };
const PLACEHOLDER = "Search pages…";
const ROOT_LABEL = "All";
const PAGE_SEARCH_DEBOUNCE_MS = 300;
const FIND_DEBOUNCE_MS = 150;
const KEY_HINT = "Ctrl K";
const CHIP_WIDTH = "4.25rem"; // one width for every level chip, so the sliding pill fits each
const isFinderShortcut = (e: KeyboardEvent) =>
  (e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "k";

/**
 * The top bar's one box for "where am I" and "take me there".
 *
 * - At rest it draws the whole path to where you are (Learn › Paths › Python). Click a step to go there, or the ›
 *   after it for a menu of what else is at that level; the path stays put. See `TopNavCrumbs`.
 * - Ctrl/Cmd+K, or the last step (the current page), turns the box into search and drops the list down: the object
 *   you are on, then the menu. Typing searches pages and your courses and paths (first match pre-selected, Enter
 *   opens it, arrows move). Pressing Ctrl K again steps through the levels (all, the object's lists, pages).
 * - A course, path or lab stack has a › on its row (or press Tab): it lists what is inside and a trail along the top
 *   shows the way. Click a step of the trail, or press Backspace on an empty box, to go back out.
 */
export function TopNavFinder({ sections, allItems, onPath }: TopNavFinderProps) {
  const router = useRouter();
  const pathname = usePathname();
  const crumbs = useBreadcrumbTrail(pathname);
  const [open, setOpen] = useState(false);
  const [{ query, picked, scope, level, trail, visits }, setSearch] = useState<SearchState>(EMPTY_SEARCH);
  const inputRef = useRef<HTMLInputElement>(null);
  const anchorRef = useRef<HTMLDivElement>(null);
  const pageTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const findTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const pageSearch = findPageSearch(pathname);

  const inside = trail.at(-1) ?? null;
  const levels = finderLevels(scope);
  usePageVisitTracker(pathname, allItems.map((i) => i.href));
  const groups = buildGroups({ sections, allItems, onPath, scope, inside, query, level, visits });
  // cmdk does not re-select when the list changes under a controlled query, so always drive the selection.
  const selected = picked || groups[0]?.rows[0]?.href || "";
  const selectedRow = groups.flatMap((g) => g.rows).find((r) => r.href === selected);

  // First press focuses the box; pressing again while it is open steps to the next level.
  useKeyboardShortcut(
    true,
    (e) => isFinderShortcut(e) && !!inputRef.current?.offsetParent, // hidden in the sidebar layout
    () => {
      if (open && !inside && levels.length > 1) setSearch((s) => ({ ...s, level: (s.level + 1) % levels.length, picked: "" }));
      else inputRef.current?.focus();
    },
  );

  // Pages with their own list (courses, wiki, journal, ...) are filtered by the same text, through their URL param.
  const applyToPage = (text: string) => {
    if (!pageSearch || inside) return;
    clearTimeout(pageTimer.current);
    pageTimer.current = setTimeout(() => {
      if (window.location.pathname !== pathname) return; // navigated away meanwhile
      const next = new URLSearchParams(window.location.search);
      if (text.trim()) next.set(pageSearch.param, text.trim());
      else next.delete(pageSearch.param);
      const qs = next.toString();
      router.replace(qs ? `${pathname}?${qs}` : pathname);
    }, PAGE_SEARCH_DEBOUNCE_MS);
  };

  // No page filter of its own: find the typed text on the page itself, like Ctrl+F.
  const findOnPage = (text: string) => {
    clearTimeout(findTimer.current);
    findTimer.current = setTimeout(() => (pageSearch || inside || !text.trim() ? clearPageHighlight() : highlightInPage(text)), FIND_DEBOUNCE_MS);
  };

  const loadScope = () => {
    if (scope.length > 0) return;
    void getFinderScopeAction(pathname).then((r) => {
      if (r.data) setSearch((s) => ({ ...s, scope: r.data ?? [] }));
    });
  };

  const loadVisits = () => {
    void getVisitListsAction().then((r) => {
      if (r.data) setSearch((s) => ({ ...s, visits: r.data ?? NO_VISITS }));
    });
  };

  const onOpenChange = (next: boolean) => {
    if (next && !open) {
      loadScope();
      loadVisits();
    }
    setOpen(next);
    // Closing keeps what was loaded, so the crumbs' menus still have it.
    if (!next) {
      clearTimeout(findTimer.current);
      clearPageHighlight();
    }
    if (!next) setSearch((s) => ({ ...EMPTY_SEARCH, scope: s.scope, visits: s.visits }));
  };

  const enter = (row: Row) => {
    if (!row.object) return;
    const { kind, slug } = row.object;
    setSearch((s) => ({ ...s, query: "", picked: "", trail: [...s.trail, { kind, slug, label: row.label, entries: null }] }));
    void getFinderObjectAction(kind, slug).then((r) =>
      setSearch((s) => {
        const last = s.trail.at(-1);
        return last?.kind === kind && last.slug === slug ? { ...s, trail: [...s.trail.slice(0, -1), { ...last, entries: r.data ?? [] }] } : s;
      }),
    );
  };
  /** Keep the first `depth` steps of the trail; 0 is back to the top. */
  const goTo = (depth: number) => setSearch((s) => ({ ...s, trail: s.trail.slice(0, depth), query: "", picked: "" }));

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Tab" && !e.shiftKey && selectedRow?.object) {
      e.preventDefault();
      enter(selectedRow);
    } else if (e.key === "Tab" && open) {
      // The level chips and trail live in a popover outside the page's tab order, so Tab/Shift+Tab step through them
      // from the box. At either end focus moves on as usual, so keyboard users are never trapped.
      const step = e.shiftKey ? -1 : 1;
      if (inside) {
        if (e.shiftKey && trail.length > 0) {
          e.preventDefault();
          goTo(trail.length - 1);
        }
      } else if (levels.length > 1 && levels[level + step]) {
        e.preventDefault();
        setSearch((s) => ({ ...s, level: s.level + step, picked: "" }));
      }
    } else if (e.key === "Backspace" && !query && inside) {
      goTo(trail.length - 1);
    }
  };

  const openPage = (href: string) => {
    clearTimeout(pageTimer.current); // opening a page must not filter the one we leave
    onOpenChange(false);
    inputRef.current?.blur();
    const [page, rowId] = href.split("#");
    // A row of the page you are on: bring it into view (opening its group) instead of reloading the page.
    if (rowId && page === pathname) {
      // Only the List view rows can be scrolled to; from another view (table, notes, map) switch to it.
      if (revealRow(rowId)) window.history.replaceState(null, "", href);
      else router.push(`${page}?view=list#${rowId}`);
    } else router.push(href);
  };

  const placeholder = inside ? `Search in ${inside.label}…` : (pageSearch?.placeholder ?? PLACEHOLDER);

  return (
    <Popover onOpenChange={onOpenChange} open={open}>
      <Command
        className="relative h-auto w-64 overflow-visible bg-transparent lg:w-96 xl:w-120"
        onValueChange={(href) => setSearch((s) => ({ ...s, picked: href }))}
        shouldFilter={false}
        value={selected}
      >
        <PopoverAnchor asChild>
          <div className="relative" ref={anchorRef}>
            <Search aria-hidden className="pointer-events-none absolute left-3.5 top-1/2 h-5 w-5 -translate-y-1/2 text-muted-foreground" />
            <Input
              aria-keyshortcuts="Control+K"
              aria-label={placeholder}
              // Compact for the bar; the global focus ring (2px, offset) would float away from the box, so hug it.
              // At rest the path is drawn over the box, so the input's own text and caret are hidden; clicking any
              // empty part of the box still reaches it and turns it into search.
              className={cn(
                "h-11 border-border pl-10 pr-28 text-base shadow-none",
                "focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-offset-0",
                open ? "bg-background" : "bg-muted text-transparent caret-transparent placeholder:text-transparent",
              )}
              onChange={(e) => {
                setSearch((s) => ({ ...s, query: e.target.value, picked: "" }));
                applyToPage(e.target.value);
                findOnPage(e.target.value);
                onOpenChange(true);
              }}
              onClick={() => onOpenChange(true)}
              onFocus={() => onOpenChange(true)}
              onKeyDown={onKeyDown}
              placeholder={placeholder}
              ref={inputRef}
              type="text"
              value={query}
            />
            {!open && (
              <div className="pointer-events-none absolute inset-y-0 left-10 right-24 flex items-center overflow-hidden">
                <TopNavCrumbs allItems={allItems} crumbs={crumbs} onMenuOpen={loadScope} onSearch={() => inputRef.current?.focus()} scope={scope} />
              </div>
            )}
            <span className="pointer-events-none absolute right-2 top-1/2 flex -translate-y-1/2 items-center gap-1.5 text-muted-foreground">
              {!query && (
                <kbd aria-hidden className="kbd">
                  {KEY_HINT}
                </kbd>
              )}
              <ChevronsUpDown aria-hidden className="h-4 w-4" />
            </span>
          </div>
        </PopoverAnchor>
        <PopoverContent
          align="start"
          className="flex max-h-(--radix-popover-content-available-height) w-96 flex-col overflow-hidden p-0 lg:w-120"
          // The box keeps focus; clicks on it are not "outside".
          onInteractOutside={(e) => {
            if (e.target instanceof Node && anchorRef.current?.contains(e.target)) e.preventDefault();
          }}
          onOpenAutoFocus={(e) => e.preventDefault()}
        >
          {inside && (
            <nav aria-label="Where you are in the finder" className="flex shrink-0 items-center gap-0.5 overflow-x-auto border-b border-border p-1.5 text-sm">
              {[ROOT_LABEL, ...trail.map((t) => t.label)].map((label, depth) => (
                <Fragment key={depth}>
                  {depth > 0 && <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />}
                  <Button
                    aria-current={depth === trail.length ? "location" : undefined}
                    className={cn("shrink-0", depth === trail.length ? "font-medium text-foreground" : "text-muted-foreground")}
                    onClick={() => goTo(depth)}
                    onMouseDown={(e) => e.preventDefault()} // keeps focus (and the typed text) in the search box
                    size="sm"
                    type="button"
                    variant="ghost"
                  >
                    {label}
                  </Button>
                </Fragment>
              ))}
              {!inside.entries && <span className="ml-auto shrink-0 pr-2 text-xs text-muted-foreground">Loading…</span>}
            </nav>
          )}
          {!inside && levels.length > 1 && (
            <div className="flex shrink-0 items-center justify-between gap-2 border-b border-border p-2">
              <fieldset aria-label="Show" className="segmented max-w-full">
                <span aria-hidden className="segmented-pill" style={{ "--i": level, width: CHIP_WIDTH } as React.CSSProperties} />
                {levels.map((label, i) => (
                  <button
                    aria-pressed={i === level}
                    className="segmented-item truncate px-2 text-xs"
                    key={label}
                    // keeps focus (and the typed text) in the search box
                    onClick={() => setSearch((s) => ({ ...s, level: i, picked: "" }))}
                    onMouseDown={(e) => e.preventDefault()}
                    style={{ width: CHIP_WIDTH }}
                    type="button"
                  >
                    {label}
                  </button>
                ))}
              </fieldset>
            </div>
          )}
          <CommandList className="max-h-none min-h-0 flex-1 overflow-y-scroll">
            <CommandEmpty>{inside && !inside.entries ? "Loading…" : "Nothing matches"}</CommandEmpty>
            {groups.map((group, i) => (
              <CommandGroup
                // A rule and a bold uppercase heading mark where one group ends and the next begins.
                className={cn(
                  "[&_[cmdk-group-heading]]:font-semibold [&_[cmdk-group-heading]]:uppercase [&_[cmdk-group-heading]]:tracking-wide",
                  i > 0 && "mt-1 border-t border-border pt-1",
                )}
                heading={group.label}
                key={group.label ?? i}
              >
                {group.rows.map((row) => (
                  <CommandItem
                    className={cn("group gap-3 px-3 py-2.5", row.current && "text-foreground")}
                    key={row.href}
                    onSelect={() => openPage(row.href)}
                    value={row.href}
                  >
                    <row.icon aria-hidden className={cn("h-4 w-4 shrink-0", !row.current && "text-muted-foreground")} />
                    <span className="flex min-w-0 flex-col">
                      <span className="truncate font-medium">{row.label}</span>
                      {row.description && <span className="line-clamp-2 text-xs text-muted-foreground">{row.description}</span>}
                    </span>
                    {row.current && <Check aria-hidden className="ml-auto h-4 w-4 shrink-0" />}
                    {row.object && (
                      <span className="ml-auto flex shrink-0 items-center gap-1">
                        <kbd aria-hidden className="kbd hidden group-aria-selected:inline-flex">
                          Tab
                        </kbd>
                        <Button
                          aria-label={`Open ${row.label}`}
                          onClick={(e) => {
                            e.stopPropagation(); // do not also open the row's page
                            enter(row);
                          }}
                          onMouseDown={(e) => e.preventDefault()}
                          size="icon"
                          type="button"
                          variant="ghost"
                        >
                          <ChevronRight aria-hidden className="h-4 w-4" />
                        </Button>
                      </span>
                    )}
                  </CommandItem>
                ))}
              </CommandGroup>
            ))}
          </CommandList>
        </PopoverContent>
      </Command>
    </Popover>
  );
}
