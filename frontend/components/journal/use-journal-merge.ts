"use client";

import { useEffect, useState, useTransition } from "react";
import { toast } from "sonner";

import { mergeJournalEntriesAction, undoJournalMergeAction } from "@/app/(app)/journal/actions";
import type { JournalEntry } from "@/lib/server/entries";


function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
}

export function useJournalMerge(entries: JournalEntry[]) {
  const [mergeDay, setMergeDay] = useState<string | null>(null);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [pendingUndo, setPendingUndo] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();

  function toggleMergeDay(date: string) {
    setMergeDay((current) => (current === date ? null : date));
    setSelectedIds([]);
  }

  function cancel() {
    setMergeDay(null);
    setSelectedIds([]);
  }

  function toggleSelect(id: string) {
    setSelectedIds((current) => {
      if (current.includes(id)) return current.filter((x) => x !== id);
      if (current.length >= 2) return current;
      return [...current, id];
    });
  }

  function confirmMerge() {
    const [keepId, otherId] = selectedIds;
    if (!keepId || !otherId) return;
    if (!entries.some((e) => e.id === keepId)) return;

    startTransition(async () => {
      const result = await mergeJournalEntriesAction(keepId, otherId);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't merge these entries.");
        return;
      }
      setPendingUndo(result.data.batch);
      toast.success("Entries merged. Press Ctrl+Z to undo.");
      cancel();
    });
  }

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (!(e.ctrlKey || e.metaKey) || e.key.toLowerCase() !== "z") return;
      if (isEditableTarget(e.target) || !pendingUndo) return;
      e.preventDefault();
      const batch = pendingUndo;
      setPendingUndo(null);
      startTransition(async () => {
        const result = await undoJournalMergeAction(batch);
        if (!result.ok) {
          toast.error(result.error ?? "Couldn't undo the merge.");
          setPendingUndo(batch);
          return;
        }
        toast.success("Merge undone.");
      });
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [pendingUndo]);

  return { mergeDay, selectedIds, isPending, toggleMergeDay, toggleSelect, confirmMerge, cancel };
}
