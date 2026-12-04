"use client";

import { useCallback, useRef, useState, type ReactNode } from "react";
import { PathNoteBlock, noteBlockId } from "@/components/paths/path-note-block";
import type { PathItem } from "@/lib/server/paths";

interface PathNotesPanelProps {
  items: PathItem[];
  activeItemId: string | null;
  onActiveChange: (id: string) => void;
  isEditing: boolean;
  renderHeader?: (item: PathItem) => ReactNode;
}

function idFromElement(target: Element): string {
  return target.id.slice("path-note-".length);
}

function findScrollParent(el: HTMLElement): HTMLElement | null {
  let parent = el.parentElement;
  while (parent) {
    const overflowY = getComputedStyle(parent).overflowY;
    if (overflowY === "auto" || overflowY === "scroll") return parent;
    parent = parent.parentElement;
  }
  return null;
}

export function PathNotesPanel({ items, activeItemId, onActiveChange, isEditing, renderHeader }: PathNotesPanelProps) {
  const [mountedIds, setMountedIds] = useState<ReadonlySet<string>>(() => new Set());
  const activeTops = useRef(new Map<string, number>());

  const observeBlocks = useCallback(
    (node: HTMLElement | null) => {
      if (!node) return;
      const blocks = items
        .map((item) => document.getElementById(noteBlockId(item.id)))
        .filter((el): el is HTMLElement => el !== null);
      if (blocks.length === 0) return;

      const root = findScrollParent(node);

      activeTops.current.clear();
      const activeObserver = new IntersectionObserver(
        (observed) => {
          for (const entry of observed) {
            const id = idFromElement(entry.target);
            if (entry.isIntersecting) activeTops.current.set(id, entry.boundingClientRect.top);
            else activeTops.current.delete(id);
          }
          let bestId: string | null = null;
          let bestTop = Infinity;
          for (const [id, top] of activeTops.current) {
            if (top < bestTop) {
              bestTop = top;
              bestId = id;
            }
          }
          if (bestId) onActiveChange(bestId);
        },
        { root, rootMargin: "-16px 0px -70% 0px" },
      );

      const mountObserver = new IntersectionObserver(
        (observed) => {
          const newlyVisible = observed.filter((entry) => entry.isIntersecting);
          if (newlyVisible.length === 0) return;
          setMountedIds((prev) => {
            const next = new Set(prev);
            for (const entry of newlyVisible) next.add(idFromElement(entry.target));
            return next;
          });
        },
        { root, rootMargin: "400px 0px 400px 0px" },
      );

      for (const el of blocks) {
        activeObserver.observe(el);
        mountObserver.observe(el);
      }
      return () => {
        activeObserver.disconnect();
        mountObserver.disconnect();
      };
    },
    [items, onActiveChange],
  );

  return (
    <div
      className={renderHeader ? "flex flex-col gap-4" : "divide-y divide-border rounded-lg border border-border bg-card shadow-card"}
      ref={observeBlocks}
    >
      {items.map((item) => (
        <PathNoteBlock
          editable={isEditing}
          isActive={item.id === activeItemId}
          isMounted={mountedIds.has(item.id)}
          item={item}
          key={item.id}
          header={renderHeader?.(item)}
        />
      ))}
    </div>
  );
}
