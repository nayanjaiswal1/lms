"use client";

import { useState } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import Link from "next/link";
import { ChevronRight, FileText, Folder, FolderOpen, Layers } from "lucide-react";

import { cn } from "@/lib/utils";

// VS Code-style explorer, data-agnostic: callers map their data to folders and items
// and supply the actions (right-click menu, move). Used by the learning notebook.

/** Dense context-menu styling shared by explorer menus (notebook rows, lab file tree). */
/** Fast tooltip for icon-only controls (the browser's title tip is slow and easy to miss). */
export function Tip({ label, side = "bottom", children }: { label: string; side?: "top" | "right" | "bottom" | "left"; children: React.ReactElement }) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>{children}</TooltipTrigger>
      <TooltipContent side={side}>{label}</TooltipContent>
    </Tooltip>
  );
}

export const EXPLORER_MENU = "w-48 text-[13px] [&_[role=menuitem]]:py-1 [&_[role=menuitem]]:text-[13px] [&_svg]:size-3.5";

export interface ExplorerItem {
  id: string;
  label: string;
  href: string;
  active?: boolean;
  /** Small trailing marker, e.g. a due count. */
  badge?: React.ReactNode;
  badgeTitle?: string;
}

export interface ExplorerFolder {
  id: string;
  label: string;
  /** Folders with an href are links; without, the row only toggles. */
  href?: string;
  active?: boolean;
  open?: boolean;
  items: ExplorerItem[];
}

interface ExplorerPanelProps {
  title: string;
  label?: string;
  actions?: React.ReactNode;
  children: React.ReactNode;
  className?: string;
}

/** Panel: slim uppercase header with icon actions over a scrolling body. */
export function ExplorerPanel({ title, label = title, actions, children, className }: ExplorerPanelProps) {
  return (
    <nav
      aria-label={label}
      className={cn("flex max-h-[60dvh] flex-col overflow-hidden rounded-lg border bg-card/40 lg:h-full lg:max-h-none lg:rounded-none lg:border-0 lg:border-r", className)}
    >
      <div className="flex h-9 shrink-0 items-center gap-0.5 border-b pl-3 pr-1">
        <span className="flex-1 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">{title}</span>
        {actions}
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain py-1">{children}</div>
    </nav>
  );
}

interface ExplorerTreeProps {
  root?: { label: string; href: string; active: boolean };
  folders: ExplorerFolder[];
  empty?: string;
  /** Wraps a folder row, e.g. in a right-click menu. */
  folderMenu?: (folder: ExplorerFolder, row: React.ReactElement) => React.ReactNode;
  itemMenu?: (item: ExplorerItem, folder: ExplorerFolder, row: React.ReactElement) => React.ReactNode;
  /** Set to let items be dragged onto folders; called only when the folder changes. */
  onMove?: (item: ExplorerItem, from: ExplorerFolder, to: ExplorerFolder) => void;
}

const DRAG = "application/x-explorer-item";

// Dense on desktop, 44px touch targets below lg; a left accent bar marks the current row.
const row = (current: boolean) =>
  cn(
    "relative flex min-h-11 items-center gap-1.5 pr-2 text-[13px] lg:h-[26px] lg:min-h-0",
    "before:absolute before:inset-y-0 before:left-0 before:w-0.5",
    current ? "bg-primary/15 text-foreground before:bg-primary" : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
  );
const BADGE = "ml-auto shrink-0 rounded-full bg-primary/15 px-1.5 text-[10px] font-medium leading-4 tabular-nums text-primary";

export function ExplorerTree({ root, folders, empty = "Nothing here yet.", folderMenu, itemMenu, onMove }: ExplorerTreeProps) {
  const [dropOn, setDropOn] = useState<string | null>(null);
  const find = (id: string) => {
    for (const f of folders) {
      const item = f.items.find((i) => i.id === id);
      if (item) return { item, from: f };
    }
    return null;
  };
  // Drag an item onto a folder (desktop only; touch uses the menu's Move to).
  const drop = (to: ExplorerFolder) =>
    onMove
      ? {
          onDragOver: (e: React.DragEvent) => {
            if (!e.dataTransfer.types.includes(DRAG)) return;
            e.preventDefault();
            e.dataTransfer.dropEffect = "move";
            setDropOn(to.id);
          },
          onDragLeave: (e: React.DragEvent) => {
            if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDropOn((f) => (f === to.id ? null : f));
          },
          onDrop: (e: React.DragEvent) => {
            setDropOn(null);
            const hit = find(e.dataTransfer.getData(DRAG));
            if (!hit) return;
            e.preventDefault();
            if (hit.from.id !== to.id) onMove(hit.item, hit.from, to);
          },
        }
      : {};

  return (
    <>
      {root && (
        <Link aria-current={root.active ? "page" : undefined} className={cn(row(root.active), "pl-2")} href={root.href}>
          <Layers aria-hidden className="size-4 shrink-0" />
          {root.label}
        </Link>
      )}
      {folders.length === 0 && <p className="px-3 py-2 text-[13px] text-muted-foreground">{empty}</p>}
      {folders.map((f) => {
        const summary = (
          <summary
            {...drop(f)}
            className={cn(
              row(Boolean(f.active)),
              dropOn === f.id && "bg-primary/20 ring-1 ring-inset ring-primary",
              "cursor-pointer list-none pl-1.5 font-medium capitalize text-foreground [&::-webkit-details-marker]:hidden",
            )}
          >
            <ChevronRight aria-hidden className="size-3.5 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-90 motion-reduce:transition-none" />
            <Folder aria-hidden className="size-4 shrink-0 text-primary/80 group-open:hidden" />
            <FolderOpen aria-hidden className="hidden size-4 shrink-0 text-primary/80 group-open:block" />
            {f.href ? (
              <Link aria-current={f.active ? "page" : undefined} className="min-w-0 flex-1 truncate" href={f.href}>
                {f.label}
              </Link>
            ) : (
              <span className="min-w-0 flex-1 truncate">{f.label}</span>
            )}
            <span className="shrink-0 text-[11px] font-normal tabular-nums text-muted-foreground">{f.items.length}</span>
          </summary>
        );
        return (
          <details className="group relative" key={f.id} open={f.open || undefined}>
            {folderMenu ? folderMenu(f, summary) : summary}
            {/* Indent guide sits under the folder chevron, like VS Code's tree. */}
            <ul className="relative before:absolute before:inset-y-0 before:left-[13px] before:w-px before:bg-border">
              {f.items.map((item) => {
                const link = (
                  <Link
                    aria-current={item.active ? "page" : undefined}
                    className={cn(row(Boolean(item.active)), "pl-7")}
                    draggable={Boolean(onMove)}
                    href={item.href}
                    onDragEnd={() => setDropOn(null)}
                    onDragStart={(e) => {
                      e.dataTransfer.setData(DRAG, item.id);
                      e.dataTransfer.effectAllowed = "move";
                    }}
                  >
                    <FileText aria-hidden className="size-3.5 shrink-0 opacity-70" />
                    <span className="min-w-0 truncate">{item.label}</span>
                    {item.badge !== undefined && (
                      <span className={BADGE} title={item.badgeTitle}>
                        {item.badge}
                      </span>
                    )}
                  </Link>
                );
                return (
                  <li className="relative" key={item.id}>
                    {itemMenu ? itemMenu(item, f, link) : link}
                  </li>
                );
              })}
            </ul>
          </details>
        );
      })}
    </>
  );
}
