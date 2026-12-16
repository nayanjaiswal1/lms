"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { CircleCheck, EyeOff, Pencil, RotateCcw, Undo2 } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import type { KnowledgePoint, PointStatus } from "@/lib/server/knowledge";
import ROUTES from "@/lib/routes";
import { editKnowledgePointsAction, type PointEdit } from "@/app/(app)/learning/(hub)/subjects/actions";

type Queue = Record<string, PointEdit>;
type Shown = { status?: PointStatus; label?: string };

const BADGE: Record<string, string> = { gap: "badge-warning", stuck: "badge-warning", mastered: "badge-success", known: "badge-success" };
const OP_STATUS: Record<Exclude<PointEdit["op"], "relabel">, PointStatus> = { reset: "new", known: "known", suppress: "suppressed" };
const pointId = (p: KnowledgePoint) => `${p.concept_key}/${p.point_key}`;

export function PointList({ points }: { points: KnowledgePoint[] }) {
  const [shown, setShown] = useState<Record<string, Shown>>({});
  const [renaming, setRenaming] = useState<string | null>(null);
  const saver = useMemo(
    () =>
      new DebouncedSaver<Queue>(async (changes) => editKnowledgePointsAction(Object.values(changes).flatMap((e) => (e ? [e] : []))), {
        onError: (message) => {
          toast.error(message);
          setShown({});
        },
      }),
    [],
  );
  useEffect(() => saver.flushWhenHidden(), [saver]);

  function edit(p: KnowledgePoint, e: PointEdit) {
    const id = pointId(p);
    const view = e.op === "relabel" ? { label: e.label } : { status: OP_STATUS[e.op] };
    setShown((s) => ({ ...s, [id]: { ...s[id], ...view } }));
    saver.queue({ [`${e.op === "relabel" ? "l" : "s"}:${id}`]: e });
  }

  if (points.length === 0) {
    return (
      <div className="empty-state">
        <CircleCheck aria-hidden className="empty-state-icon" />
        <p className="font-medium">Nothing here yet.</p>
        <p className="text-sm text-muted-foreground">Points appear as Claude teaches you and you answer questions.</p>
      </div>
    );
  }
  return (
    <ul className="flex flex-col gap-2" onBlur={() => void saver.flush()}>
      {points.map((p) => {
        const id = pointId(p);
        const view = { ...p, ...shown[id] };
        const target = { concept: p.concept_key, point: p.point_key };
        return (
          <li className="card-base flex flex-col gap-2 p-3" key={id}>
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <p className="break-words font-medium">{p.question_id ? <Link className="hover:text-primary hover:underline" href={ROUTES.learningQuestion(p.question_id)}>{view.label}</Link> : view.label}</p>
                <p className="truncate text-xs text-muted-foreground">{p.cluster_key} · {p.hits} right, {p.misses} wrong</p>
              </div>
              <Badge className={BADGE[view.status] ?? "badge-muted"}>{view.status}</Badge>
            </div>
            {renaming === id ? (
              <form
                className="flex gap-2"
                onSubmit={(ev) => {
                  ev.preventDefault();
                  const raw = new FormData(ev.currentTarget).get("label");
                  const label = typeof raw === "string" ? raw.trim() : "";
                  if (label) edit(p, { ...target, op: "relabel", label });
                  setRenaming(null);
                }}
              >
                <Input aria-label="New name" autoComplete="off" defaultValue={view.label} maxLength={200} name="label" />
                <Button size="sm" type="submit">Save</Button>
              </form>
            ) : (
              <div className="flex flex-wrap gap-2">
                <Button size="sm" variant="outline" onClick={() => edit(p, { ...target, op: "known" })}><CircleCheck aria-hidden className="size-4" />I know this</Button>
                <Button size="sm" variant="outline" onClick={() => edit(p, { ...target, op: "reset" })}><RotateCcw aria-hidden className="size-4" />Start over</Button>
                {view.status === "suppressed" ? (
                  <Button size="sm" variant="outline" onClick={() => edit(p, { ...target, op: "reset" })}><Undo2 aria-hidden className="size-4" />Bring back</Button>
                ) : (
                  <Button size="sm" variant="outline" onClick={() => edit(p, { ...target, op: "suppress" })}><EyeOff aria-hidden className="size-4" />Hide</Button>
                )}
                <Button size="sm" variant="ghost" onClick={() => setRenaming(id)}><Pencil aria-hidden className="size-4" />Rename</Button>
              </div>
            )}
          </li>
        );
      })}
    </ul>
  );
}
