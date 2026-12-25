"use client";

import { useRef, useState } from "react";
import Link from "next/link";
import type { CSSProperties } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@nayanjaiswal1/kit/ui/dialog";
import { FOCUS_IN_PROGRESS_LIMIT } from "@/lib/constants";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { setFocusRemindersAction } from "@/lib/learning-load/actions";
import type { LoadItem, LoadItemKind } from "@/lib/learning-load/load";
import type { FocusCheckRequest } from "@/lib/learning-load/use-focus-check";
import { unsubscribePathAction, updatePathAction } from "@/lib/paths/actions";
import { useI18n } from "@/lib/i18n/context";

const KIND_LABEL: Record<LoadItemKind, MessageKey> = { course: "Course", path: "Path" };
const PAUSE_LABEL = { archive: "Pause", untrack: "Stop tracking" } as const;

interface FocusCheckDialogProps {
  request: FocusCheckRequest | null;
  onSettle: (go: boolean) => void;
}

interface DialogState {
  paused: string[];
  pausing: string | null;
  dontShow: boolean;
}

const INITIAL: DialogState = { paused: [], pausing: null, dontShow: false };

export function FocusCheckDialog({ request, onSettle }: FocusCheckDialogProps) {
  const { t, text } = useI18n();
  const [state, setState] = useState<DialogState>(INITIAL);
  const primaryRef = useRef<HTMLButtonElement>(null);
  const items = request?.load.items.filter((i) => !state.paused.includes(i.id)) ?? [];
  const nearest = items[0];
  const stillOver = items.length >= FOCUS_IN_PROGRESS_LIMIT;
  const canPause = items.some((i) => i.pause);

  function close(go: boolean) {
    if (state.dontShow) {
      void setFocusRemindersAction(false).then((r) => {
        if (!r.ok) toast.error(text(r.error ?? "Couldn't save that preference."));
      });
    }
    setState(INITIAL);
    onSettle(go);
  }

  async function pause(item: LoadItem) {
    setState((s) => ({ ...s, pausing: item.id }));
    const result = item.pause === "archive" ? await updatePathAction(item.id, { status: "archived" }) : await unsubscribePathAction(item.id);
    if (!result.ok) {
      setState((s) => ({ ...s, pausing: null }));
      toast.error(result.error ? text(result.error) : t("Couldn't pause {title}.", { title: item.title }));
      return;
    }
    setState((s) => ({ ...s, pausing: null, paused: [...s.paused, item.id] }));
    toast.success(item.pause === "archive" ? t("{title} paused. Reactivate it any time.", { title: item.title }) : t("Stopped tracking {title}. Your progress is kept.", { title: item.title }));
  }

  if (!request) return null;

  return (
    <Dialog open onOpenChange={(open) => !open && close(false)}>
      <DialogContent
        className="modal-responsive"
        onOpenAutoFocus={(e) => {
          e.preventDefault();
          primaryRef.current?.focus();
        }}
      >
        <DialogHeader>
          <DialogTitle>{stillOver ? t("You have {count} in progress", { count: items.length }) : t("Room for one more")}</DialogTitle>
          <DialogDescription>
            {stillOver
              ? [
                  t("Learning sticks best with a few things at a time."),
                  nearest && t("{title} is {pct}% done.", { title: nearest.title, pct: nearest.pct }),
                  canPause ? t("You could pause one below, or add {title} now.", { title: request.title }) : t("You could finish one first, or add {title} now.", { title: request.title }),
                ].filter(Boolean).join(" ")
              : t("{title} has your attention now. Paused items keep their progress.", { title: request.title })}
          </DialogDescription>
        </DialogHeader>

        {items.length > 0 && (
          <ul className="flex max-h-72 flex-col divide-y divide-border overflow-y-auto overscroll-contain rounded-lg border border-border">
            {items.map((item) => (
              <li className="flex items-center gap-3 p-3" key={`${item.kind}-${item.id}`}>
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <p className="flex min-w-0 items-baseline gap-2 text-sm">
                    <span className="shrink-0 text-xs text-muted-foreground">{t(KIND_LABEL[item.kind])}</span>
                    <Link className="truncate font-medium text-foreground no-underline hover:underline" href={item.href} onClick={() => close(false)}>
                      {item.title}
                    </Link>
                  </p>
                  <span className="flex items-center gap-2">
                    <span className="progress-track block h-1.5 max-w-40 flex-1">
                      <span className="progress-fill block" style={{ "--progress": `${item.pct}%` } as CSSProperties} />
                    </span>
                    <span className="text-xs tabular-nums text-muted-foreground">{item.pct}%</span>
                  </span>
                </div>
                {item.pause && (
                  <Button disabled={state.pausing !== null} size="sm" variant="ghost" onClick={() => void pause(item)}>
                    {state.pausing === item.id ? t("Pausing…") : t(PAUSE_LABEL[item.pause])}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}

        <div className="flex items-center gap-2">
          <Checkbox
            checked={state.dontShow}
            id="focus-check-dont-show"
            onCheckedChange={(v) => setState((s) => ({ ...s, dontShow: v === true }))}
          />
          <Label className="cursor-pointer text-sm font-normal text-muted-foreground" htmlFor="focus-check-dont-show">
            {t("Don't show this again")}
          </Label>
        </div>

        <DialogFooter className="gap-2">
          <Button variant="outline" onClick={() => close(false)}>{t("Not now")}</Button>
          <Button ref={primaryRef} onClick={() => close(true)}>{stillOver ? t("{action} anyway", { action: text(request.verb) }) : text(request.verb)}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
