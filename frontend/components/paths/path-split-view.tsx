"use client";

import { useCallback, useRef, useState } from "react";
import { ResizablePanelGroup, ResizablePanel, ResizableHandle } from "@nayanjaiswal1/kit/ui/resizable";
import { PathTable } from "@/components/paths/path-table";
import type { GroupBy } from "@/lib/paths/group-items";
import { pathRowId } from "@/lib/paths/row-id";
import { PathNotesPanel } from "@/components/paths/path-notes-panel";
import { noteBlockId } from "@/components/paths/path-note-block";
import { useNotesPanel } from "@/components/paths/notes-panel-context";
import type { GroupMeta, PathItem } from "@/lib/server/paths";

interface PathSplitViewProps {
  pathId: string;
  items: PathItem[];
  isOwner: boolean;
  isEditMode: boolean;
  groupBy: GroupBy;
  groupMeta?: Record<string, GroupMeta>;
  isAdding: boolean;
  cancelAddItemHref: string;
}

const FOLLOW_DEBOUNCE_MS = 150;

const FOLLOW_SUPPRESS_MAX_MS = 3000;

export function PathSplitView(props: PathSplitViewProps) {
  const [activeItemId, setActiveItemId] = useState<string | null>(null);
  const { open: notesOpen, editing: notesEditing, openPanel } = useNotesPanel();
  const followTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const pendingTargetId = useRef<string | null>(null);
  const suppressFollowUntil = useRef(0);

  function scrollToItem(itemId: string) {
    setActiveItemId(itemId);
    openPanel();
    pendingTargetId.current = itemId;
    suppressFollowUntil.current = Date.now() + FOLLOW_SUPPRESS_MAX_MS;
    requestAnimationFrame(() => {
      document.getElementById(pathRowId(itemId))?.scrollIntoView({ behavior: "auto", block: "center" });
      document.getElementById(noteBlockId(itemId))?.scrollIntoView({ behavior: "smooth", block: "start" });
    });
  }

  const followActiveItem = useCallback((itemId: string) => {
    if (pendingTargetId.current) {
      if (itemId === pendingTargetId.current) {
        pendingTargetId.current = null;
      } else if (Date.now() < suppressFollowUntil.current) {
        return;
      } else {
        pendingTargetId.current = null;
      }
    }
    setActiveItemId(itemId);
    if (followTimer.current) clearTimeout(followTimer.current);
    followTimer.current = setTimeout(() => {
      document.getElementById(pathRowId(itemId))?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }, FOLLOW_DEBOUNCE_MS);
  }, []);

  return (
    <div className="h-(--path-pane-h) overflow-y-auto">
      {notesOpen ? (
        <ResizablePanelGroup orientation="horizontal">
          <ResizablePanel defaultSize="32%" id="path-list" maxSize="55%" minSize="22%">
            <PathTable {...props} activeItemId={activeItemId} onSelectItem={scrollToItem} />
          </ResizablePanel>
          <ResizableHandle withHandle orientation="horizontal" />
          <ResizablePanel defaultSize="68%" id="path-notes" minSize="30%">
            <div className="min-h-0 h-full flex-1 overflow-y-auto pl-4 pt-3">
              <PathNotesPanel
                activeItemId={activeItemId}
                isEditing={notesEditing}
                items={props.items}
                onActiveChange={followActiveItem}
              />
            </div>
          </ResizablePanel>
        </ResizablePanelGroup>
      ) : (
        <PathTable {...props} activeItemId={activeItemId} onSelectItem={scrollToItem} />
      )}
    </div>
  );
}
