"use client";

import { formatDateTime } from "@/lib/tickets/format";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { History, RotateCcw } from "lucide-react";
import { toast } from "sonner";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from "@nayanjaiswal1/kit/ui/sheet";
import { apiFetch } from "@/lib/client/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { restoreVersionAction } from "@/lib/wiki/actions";
import type { WikiPageVersionSummary } from "@/lib/server/wiki";

interface WikiVersionHistoryProps {
  pageId: string;
  canRestore: boolean;
}

export function WikiVersionHistory({ pageId, canRestore }: WikiVersionHistoryProps) {
  const router = useRouter();
  const [history, setHistory] = useState<Page<WikiPageVersionSummary> | null>(null);
  const [restoringVersion, setRestoringVersion] = useState<number | null>(null);

  async function loadVersions(cursor?: string) {
    if (!cursor && history) return;
    const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : "";
    const data = await apiFetch<Page<WikiPageVersionSummary>>(`/wiki/pages/${pageId}/versions${query}`);
    setHistory((prev) => ({ items: [...(prev?.items ?? []), ...(data?.items ?? [])], next_cursor: data?.next_cursor }));
  }

  async function handleRestore(version: number) {
    setRestoringVersion(version);
    const result = await restoreVersionAction(pageId, version);
    setRestoringVersion(null);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't restore that version.");
      return;
    }
    toast.success(`Restored version ${version}`);
    setHistory(null);
    router.refresh();
  }

  return (
    <Sheet onOpenChange={(open) => open && void loadVersions()}>
      <SheetTrigger asChild>
        <Button size="sm" variant="outline">
          <History aria-hidden className="me-2 h-4 w-4" />
          History
        </Button>
      </SheetTrigger>
      <SheetContent className="modal-responsive flex flex-col gap-4">
        <SheetHeader>
          <SheetTitle>Version history</SheetTitle>
        </SheetHeader>
        <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto">
          {history === null && <p className="text-sm text-muted-foreground">Loading…</p>}
          {history?.items.length === 0 && <p className="text-sm text-muted-foreground">No earlier versions yet.</p>}
          {history?.items.map((v) => (
            <div className="flex-between gap-2 rounded-md border border-border px-3 py-2 text-sm" key={v.version}>
              <div className="min-w-0">
                <p className="truncate font-medium">Version {v.version} — {v.title}</p>
                <p className="text-xs text-muted-foreground">{formatDateTime(v.saved_at)}</p>
              </div>
              {canRestore && (
                <Button
                  className="shrink-0"
                  disabled={restoringVersion !== null}
                  size="sm"
                  variant="ghost"
                  onClick={() => void handleRestore(v.version)}
                >
                  <RotateCcw aria-hidden className="me-1.5 h-3.5 w-3.5" />
                  {restoringVersion === v.version ? "Restoring…" : "Restore"}
                </Button>
              )}
            </div>
          ))}
          <InfiniteSentinel
            hasMore={Boolean(history?.next_cursor)}
            loading={false}
            onVisible={() => history?.next_cursor && void loadVersions(history.next_cursor)}
          />
        </div>
      </SheetContent>
    </Sheet>
  );
}
