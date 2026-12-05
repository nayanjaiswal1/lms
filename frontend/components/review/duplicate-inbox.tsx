"use client";

import { useState, useTransition } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { CopyCheck, ExternalLink, RefreshCw } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  dismissDuplicateAction,
  loadDuplicatesAction,
  mergeDuplicateAction,
  scanDuplicatesAction,
  undoMergeAction,
} from "@/app/(app)/learning/duplicates/actions";
import type { DuplicateCandidate, DuplicatePage, DuplicateSide } from "@/lib/server/dedupe";

const KIND_LABEL: Record<DuplicateCandidate["kind"], string> = {
  entry: "Journal",
  path_item: "Path item",
  category: "Category",
};

const REASON_LABEL: Record<DuplicateCandidate["reason"], string> = {
  same_title: "Same title",
  similar_meaning: "Similar meaning",
  similar_title: "Similar title",
  shared_terms: "Same subject",
  same_name: "Same name",
  similar_name: "Similar name",
};

const KEEP_LABEL: Record<DuplicateCandidate["kind"], string> = {
  entry: "Keep this, add the other's text",
  path_item: "Keep this, make them one topic",
  category: "Keep this name",
};

export function DuplicateInbox({ initial }: { initial: DuplicatePage }) {
  const router = useRouter();
  const [items, setItems] = useState(initial.items);
  const [nextOffset, setNextOffset] = useState(initial.next_offset);
  const [resolved, setResolved] = useState(0);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();

  function drop(id: string) {
    setItems((cur) => cur.filter((c) => c.id !== id));
    setResolved((n) => n + 1);
  }

  function reload() {
    startTransition(async () => {
      const result = await loadDuplicatesAction(0);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't load suggestions.");
        return;
      }
      setItems(result.data.items);
      setNextOffset(result.data.next_offset);
      setResolved(0);
      router.refresh();
    });
  }

  function merge(c: DuplicateCandidate, keep: "a" | "b") {
    setBusyId(c.id);
    startTransition(async () => {
      const result = await mergeDuplicateAction(c.id, keep);
      setBusyId(null);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't merge these.");
        return;
      }
      drop(c.id);
      const batch = result.data.batch;
      toast.success(`Merged into “${(keep === "a" ? c.a : c.b).title}”.`, {
        action: { label: "Undo", onClick: () => undo(batch) },
      });
    });
  }

  function undo(batch: string) {
    startTransition(async () => {
      const result = await undoMergeAction(batch);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't undo the merge.");
        return;
      }
      toast.success("Merge undone.");
      reload();
    });
  }

  function dismiss(c: DuplicateCandidate) {
    setBusyId(c.id);
    startTransition(async () => {
      const result = await dismissDuplicateAction(c.id);
      setBusyId(null);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't dismiss this.");
        return;
      }
      drop(c.id);
    });
  }

  function scan() {
    startTransition(async () => {
      const result = await scanDuplicatesAction();
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't check for duplicates.");
        return;
      }
      toast.success(result.data.count === 0 ? "No new duplicates found." : `Found ${result.data.count} new.`);
      reload();
    });
  }

  function loadMore() {
    if (nextOffset === null) return;
    startTransition(async () => {
      const result = await loadDuplicatesAction(Math.max(0, nextOffset - resolved));
      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't load more.");
        return;
      }
      const page = result.data;
      const seen = new Set(items.map((c) => c.id));
      setItems((cur) => [...cur, ...page.items.filter((c) => !seen.has(c.id))]);
      setNextOffset(page.next_offset);
      setResolved(0);
    });
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          Notes, path items and categories that look like the same thing. Merging keeps both texts and can be undone;
          dismiss pairs that are different.
        </p>
        <Button disabled={isPending} size="sm" variant="outline" onClick={scan}>
          <RefreshCw aria-hidden className={isPending ? "size-4 animate-spin" : "size-4"} />
          Check now
        </Button>
      </div>

      {items.length === 0 ? (
        <div className="card-base flex flex-col items-center gap-2 p-8 text-center">
          <CopyCheck aria-hidden className="size-6 text-success" />
          <p className="font-medium">No duplicates waiting</p>
          <p className="text-sm text-muted-foreground">New ones are checked every night, or press Check now.</p>
        </div>
      ) : (
        <ul className="flex flex-col gap-3">
          {items.map((c) => (
            <li className="card-base flex flex-col gap-3 p-4" key={c.id}>
              <div className="flex flex-wrap items-center gap-2 text-xs">
                <Badge variant="secondary">{KIND_LABEL[c.kind]}</Badge>
                <span className="font-medium">{REASON_LABEL[c.reason]}</span>
                {c.detail && <span className="text-muted-foreground">{c.detail}</span>}
              </div>
              <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                {(["a", "b"] as const).map((side) => (
                  <SidePanel
                    busy={busyId === c.id || isPending}
                    keepLabel={KEEP_LABEL[c.kind]}
                    key={side}
                    side={c[side]}
                    onKeep={() => merge(c, side)}
                  />
                ))}
              </div>
              <div className="flex justify-end">
                <Button disabled={busyId === c.id || isPending} size="sm" variant="ghost" onClick={() => dismiss(c)}>
                  Not the same
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {nextOffset !== null && items.length > 0 && (
        <Button className="self-center" disabled={isPending} variant="outline" onClick={loadMore}>
          Load more
        </Button>
      )}
    </div>
  );
}

function SidePanel({
  side,
  keepLabel,
  busy,
  onKeep,
}: {
  side: DuplicateSide;
  keepLabel: string;
  busy: boolean;
  onKeep: () => void;
}) {
  const meta = [
    side.where,
    side.date,
    side.status && side.status !== "todo" ? side.status.replace("_", " ") : null,
    side.count !== undefined ? `${side.count} ${side.count === 1 ? "entry" : "entries"}` : null,
  ].filter(Boolean);
  const text = [side.body, side.notes].filter(Boolean).join("\n\n");
  return (
    <div className="flex min-w-0 flex-col gap-2 rounded-md border p-3">
      <div className="flex items-start justify-between gap-2">
        <p className="min-w-0 break-words font-semibold leading-snug">{side.title}</p>
        {side.link && (
          <Link
            aria-label={`Open ${side.title}`}
            className="touch-target shrink-0 text-muted-foreground hover:text-foreground"
            href={side.link}
            target="_blank"
          >
            <ExternalLink aria-hidden className="size-4" />
          </Link>
        )}
      </div>
      {meta.length > 0 && <p className="text-xs text-muted-foreground">{meta.join(" · ")}</p>}
      {text && <p className="line-clamp-4 whitespace-pre-line break-words text-sm text-muted-foreground">{text}</p>}
      <Button className="mt-auto self-start" disabled={busy} size="sm" onClick={onKeep}>
        {keepLabel}
      </Button>
    </div>
  );
}
