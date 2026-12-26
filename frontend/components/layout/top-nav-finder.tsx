"use client";

import { Fragment, useRef, useState, useSyncExternalStore } from "react";
import { usePathname, useRouter } from "next/navigation";
import { Check, ChevronRight, ChevronsUpDown, Search } from "lucide-react";
import { FindToggles } from "@/components/layout/find-toggles";
import { TopNavCrumbs } from "@/components/layout/top-nav-crumbs";
import { findPageSearch } from "@/components/layout/top-bar";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Command, CommandEmpty, CommandGroup, CommandItem, CommandList } from "@nayanjaiswal1/kit/ui/command";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Popover, PopoverAnchor, PopoverContent } from "@nayanjaiswal1/kit/ui/popover";
import { useKeyboardShortcut } from "@nayanjaiswal1/kit/hooks/use-keyboard-shortcut";
import { buildGroups, finderLevels, mergeScope, type Inside, type Row } from "@/lib/finder/groups";
import { getFinderObjectAction, getFinderScopeAction, searchFinderCoursesAction, type FinderGroup } from "@/lib/finder/scope-actions";
import { revealRow } from "@/lib/paths/row-id";
import { clearPageHighlight, highlightInPage } from "@/lib/finder/page-highlight";
import { getVisitListsAction } from "@/lib/finder/visit-actions";
import { NO_VISITS, type VisitLists } from "@/lib/finder/visits";
import type { NavGroup } from "@/lib/nav";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

type Item = NavGroup["items"][number];

interface TopNavFinderProps {
  sections: NavGroup[];
  allItems: Item[];
  onPath: (item: Item) => boolean;
  vscode?: boolean;
  crumbs?: boolean;
}

interface SearchState {
  query: string;
  picked: string;
  scope: FinderGroup[];
  level: number;
  trail: Inside[];
  visits: VisitLists;
  found: FinderGroup | null;
}

const EMPTY_SEARCH: SearchState = { query: "", picked: "", scope: [], level: 0, trail: [], visits: NO_VISITS, found: null };
const PLACEHOLDER = "Search pages…";
const ROOT_LABEL = "All";
const PAGE_SEARCH_DEBOUNCE_MS = 300;
const FIND_DEBOUNCE_MS = 150;
const CATALOG_DEBOUNCE_MS = 300;
const KEY_HINT = "Ctrl K";
const CHIP_WIDTH = "4.25rem";
const TIP_KEY = "finder-tip-seen";
const noSubscribe = () => () => {};
function tipSeen(): boolean {
  try {
    return window.localStorage.getItem(TIP_KEY) === "1";
  } catch {
    return true; // storage blocked: never nag
  }
}
const isFinderShortcut = (e: KeyboardEvent) =>
  (e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "k";

export function TopNavFinder({ sections, allItems, onPath, vscode = false, crumbs: showCrumbs = true }: TopNavFinderProps) {
  const { t, text, rich } = useI18n();
  const router = useRouter();
  const pathname = usePathname();
  const trailCrumbs = useBreadcrumbTrail(pathname);
  const crumbs = showCrumbs && trailCrumbs.length > 1 ? trailCrumbs : [];
  const [open, setOpen] = useState(false);
  // First visit: point at the search bar once, since it reaches every page.
  const seen = useSyncExternalStore(noSubscribe, tipSeen, () => true);
  const [tipClosed, setTipClosed] = useState(false);
  const showTip = !seen && !tipClosed && !open;
  const closeTip = () => {
    try {
      window.localStorage.setItem(TIP_KEY, "1");
    } catch {
      // storage blocked: hides for this page view only
    }
    setTipClosed(true);
  };
  const [{ query, picked, scope: loadedScope, level, trail, visits, found }, setSearch] = useState<SearchState>(EMPTY_SEARCH);
  const inputRef = useRef<HTMLInputElement>(null);
  const anchorRef = useRef<HTMLDivElement>(null);
  const pageTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const findTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const catalogTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const pageSearch = findPageSearch(pathname);

  const inside = trail.at(-1) ?? null;
  const scope = found && query.trim() ? mergeScope(loadedScope, found) : loadedScope;
  const levels = finderLevels(scope);
  const groups = buildGroups({ sections, allItems, onPath, scope, inside, query, level, visits, text });
  const selected = picked || groups[0]?.rows[0]?.href || "";
  const selectedRow = groups.flatMap((g) => g.rows).find((r) => r.href === selected);

  useKeyboardShortcut(
    true,
    (e) => isFinderShortcut(e) && !!inputRef.current?.offsetParent,
    () => {
      if (open && !inside && levels.length > 1) setSearch((s) => ({ ...s, level: (s.level + 1) % levels.length, picked: "" }));
      else inputRef.current?.focus();
    },
  );

  const applyToPage = (text: string) => {
    if (!pageSearch || inside) return;
    clearTimeout(pageTimer.current);
    pageTimer.current = setTimeout(() => {
      if (window.location.pathname !== pathname) return;
      const next = new URLSearchParams(window.location.search);
      if (text.trim()) next.set(pageSearch.param, text.trim());
      else next.delete(pageSearch.param);
      const qs = next.toString();
      router.replace(qs ? `${pathname}?${qs}` : pathname);
    }, PAGE_SEARCH_DEBOUNCE_MS);
  };

  const findOnPage = (text: string) => {
    clearTimeout(findTimer.current);
    findTimer.current = setTimeout(() => (pageSearch || inside || !text.trim() ? clearPageHighlight() : highlightInPage(text)), FIND_DEBOUNCE_MS);
  };

  const searchCatalog = (text: string) => {
    clearTimeout(catalogTimer.current);
    const q = text.trim();
    if (!q || inside) return;
    catalogTimer.current = setTimeout(() => {
      void searchFinderCoursesAction(q).then((r) => {
        if (r.data) setSearch((s) => (s.query.trim() === q ? { ...s, found: r.data ?? null } : s));
      });
    }, CATALOG_DEBOUNCE_MS);
  };

  const loadScope = () => {
    if (loadedScope.length > 0) return;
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
    if (next && document.querySelector('[role="alertdialog"], [role="dialog"][data-state="open"]')) return;
    if (next && !seen && !tipClosed) closeTip();
    if (next && !open) {
      loadScope();
      loadVisits();
    }
    setOpen(next);
    if (!next) {
      clearTimeout(findTimer.current);
      clearPageHighlight();
    }
    if (!next) {
      clearTimeout(catalogTimer.current);
      setSearch((s) => ({ ...EMPTY_SEARCH, scope: s.scope, visits: s.visits }));
    }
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
  const goTo = (depth: number) => setSearch((s) => ({ ...s, trail: s.trail.slice(0, depth), query: "", picked: "" }));

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Tab" && !e.shiftKey && selectedRow?.object) {
      e.preventDefault();
      enter(selectedRow);
    } else if (e.key === "Tab" && open) {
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
    } else if (e.key === "Enter" && pageSearch && !inside && !picked) {
      e.preventDefault();
    }
  };

  const openPage = (href: string) => {
    clearTimeout(pageTimer.current);
    onOpenChange(false);
    inputRef.current?.blur();
    const [page, rowId] = href.split("#");
    if (rowId && page === pathname) {
      if (revealRow(rowId)) window.history.replaceState(null, "", href);
      else router.push(`${page}?view=list#${rowId}`);
    } else router.push(href);
  };

  const toggles = vscode && Boolean(pageSearch) && pathname === "/learning/subjects";
  const placeholder = inside ? t("Search in {name}…", { name: inside.label }) : text(pageSearch?.placeholder ?? PLACEHOLDER);

  return (
    <Popover onOpenChange={onOpenChange} open={open}>
      <Command
        className={cn("relative h-auto max-w-full overflow-visible bg-transparent", vscode ? "w-full" : "w-full lg:w-96 xl:w-120")}
        onValueChange={(href) => setSearch((s) => ({ ...s, picked: href }))}
        shouldFilter={false}
        value={selected}
      >
        <PopoverAnchor asChild>
          <div className="relative" ref={anchorRef}>
            <Search aria-hidden className={cn("pointer-events-none absolute top-1/2 -translate-y-1/2 text-muted-foreground", vscode ? "start-3 h-4 w-4" : "start-3.5 h-5 w-5")} />
            <Input
              aria-keyshortcuts="Control+K"
              autoComplete="off"
              aria-label={placeholder}
              className={cn(
                vscode ? "h-8 cursor-pointer rounded-md border-border bg-muted/50 px-9 text-center text-sm shadow-none" : "h-11 border-border ps-10 pe-10 text-base shadow-none lg:pe-28",
                "focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-offset-0",
                open ? "bg-background" : cn("bg-muted text-transparent caret-transparent", crumbs.length > 0 && "placeholder:text-transparent"),
              )}
              onChange={(e) => {
                setSearch((s) => ({ ...s, query: e.target.value, picked: "" }));
                applyToPage(e.target.value);
                findOnPage(e.target.value);
                searchCatalog(e.target.value);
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
            {toggles && <FindToggles pathname={pathname} />}
            {!open && crumbs.length > 0 && (
              <div className={cn("pointer-events-none absolute inset-y-0 flex items-center overflow-hidden", vscode ? cn("start-9 justify-center text-sm", toggles ? "end-24" : "end-9") : "start-10 end-24")}>
                <TopNavCrumbs allItems={allItems} crumbs={crumbs} onMenuOpen={loadScope} onSearch={() => inputRef.current?.focus()} scope={scope} />
              </div>
            )}
            <span className={cn("pointer-events-none absolute end-2 top-1/2 flex -translate-y-1/2 items-center gap-1.5 text-muted-foreground", vscode && "hidden")}>
              {!query && (
                <kbd aria-hidden className="kbd hidden lg:inline-flex">
                  {KEY_HINT}
                </kbd>
              )}
              <ChevronsUpDown aria-hidden className="h-4 w-4" />
            </span>
            {showTip && (
              <div className="absolute start-0 top-full z-modal mt-2 hidden w-72 items-center gap-2 rounded-md border bg-popover p-3 text-sm text-popover-foreground shadow-raised lg:flex" role="note">
                <span className="flex-1">
                  {rich("Find any page here: click, or press {key}.", { key: <kbd className="kbd" key="key">{KEY_HINT}</kbd> })}
                </span>
                <Button onClick={closeTip} size="sm" variant="ghost">
                  {t("Got it")}
                </Button>
              </div>
            )}
          </div>
        </PopoverAnchor>
        <PopoverContent
          align={vscode ? "center" : "start"}
          className={cn("flex max-h-(--radix-popover-content-available-height) flex-col overflow-hidden p-0", vscode ? "w-[min(92vw,40rem)] rounded-lg shadow-raised" : "w-[min(92vw,24rem)] lg:w-120")}
          onInteractOutside={(e) => {
            if (e.target instanceof Node && anchorRef.current?.contains(e.target)) e.preventDefault();
          }}
          onOpenAutoFocus={(e) => e.preventDefault()}
        >
          {inside && (
            <nav aria-label={t("Where you are in the finder")} className="flex shrink-0 items-center gap-0.5 overflow-x-auto border-b border-border p-1.5 text-sm">
              {[text(ROOT_LABEL), ...trail.map((t) => t.label)].map((label, depth) => (
                <Fragment key={depth}>
                  {depth > 0 && <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />}
                  <Button
                    aria-current={depth === trail.length ? "location" : undefined}
                    className={cn("shrink-0", depth === trail.length ? "font-medium text-foreground" : "text-muted-foreground")}
                    onClick={() => goTo(depth)}
                    onMouseDown={(e) => e.preventDefault()}
                    size="sm"
                    type="button"
                    variant="ghost"
                  >
                    {label}
                  </Button>
                </Fragment>
              ))}
              {!inside.entries && <span className="ms-auto shrink-0 pe-2 text-xs text-muted-foreground">{t("Loading…")}</span>}
            </nav>
          )}
          {!inside && levels.length > 1 && (
            <div className="flex shrink-0 items-center justify-between gap-2 border-b border-border p-2">
              <fieldset aria-label={t("Show")} className="segmented max-w-full">
                <span aria-hidden className="segmented-pill" style={{ "--i": level, width: CHIP_WIDTH } as React.CSSProperties} />
                {levels.map((label, i) => (
                  <button
                    aria-pressed={i === level}
                    className="segmented-item truncate px-2 text-xs"
                    key={label}
                    onClick={() => setSearch((s) => ({ ...s, level: i, picked: "" }))}
                    onMouseDown={(e) => e.preventDefault()}
                    style={{ width: CHIP_WIDTH }}
                    type="button"
                  >
                    {text(label)}
                  </button>
                ))}
              </fieldset>
            </div>
          )}
          <CommandList className="max-h-none min-h-0 flex-1 overflow-y-scroll">
            <CommandEmpty>{inside && !inside.entries ? t("Loading…") : t("Nothing matches")}</CommandEmpty>
            {groups.map((group, i) => (
              <CommandGroup
                className={cn(
                  "[&_[cmdk-group-heading]]:font-semibold [&_[cmdk-group-heading]]:uppercase [&_[cmdk-group-heading]]:tracking-wide",
                  i > 0 && "mt-1 border-t border-border pt-1",
                )}
                heading={group.label && text(group.label)}
                key={group.label ?? i}
              >
                {group.rows.map((row) => (
                  <CommandItem
                    className={cn("group gap-3 px-3", vscode ? "py-1.5 text-sm" : "py-2.5", row.current && "text-foreground")}
                    key={row.href}
                    onSelect={() => openPage(row.href)}
                    value={row.href}
                  >
                    <row.icon aria-hidden className={cn("h-4 w-4 shrink-0", !row.current && "text-muted-foreground")} />
                    <span className="flex min-w-0 flex-col">
                      <span className="truncate font-medium">{row.label}</span>
                      {row.description && !vscode && <span className="line-clamp-2 text-xs text-muted-foreground">{row.description}</span>}
                    </span>
                    {row.current && <Check aria-hidden className="ms-auto h-4 w-4 shrink-0" />}
                    {row.object && (
                      <span className="ms-auto flex shrink-0 items-center gap-1">
                        <kbd aria-hidden className="kbd hidden group-aria-selected:inline-flex">
                          Tab
                        </kbd>
                        <Button
                          aria-label={t("Open {name}", { name: row.label })}
                          onClick={(e) => {
                            e.stopPropagation();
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
