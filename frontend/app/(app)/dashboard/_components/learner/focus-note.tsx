"use client";

import { useTransition } from "react";
import Link from "next/link";
import { Layers } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { setFocusRemindersAction } from "@/lib/learning-load/actions";
import type { LoadItem } from "@/lib/learning-load/load";
import { useI18n } from "@/lib/i18n/context";

const QUICK_WIN_PCT = 70;

interface FocusNoteProps {
  count: number;
  nearest: LoadItem;
}

export function FocusNote({ count, nearest }: FocusNoteProps) {
  const { t, text } = useI18n();
  const [pending, startTransition] = useTransition();

  function mute() {
    startTransition(async () => {
      const result = await setFocusRemindersAction(false);
      if (!result.ok) toast.error(text(result.error ?? "Couldn't save that preference."));
    });
  }

  return (
    <div aria-live="polite" className="mb-3 flex flex-col gap-3 rounded-lg border border-border bg-muted p-4 sm:flex-row sm:items-center">
      <Layers aria-hidden className="hidden h-5 w-5 shrink-0 text-primary sm:block" />
      <p className="min-w-0 flex-1 text-sm">
        {nearest.pct >= QUICK_WIN_PCT
          ? t("You have {count} things in progress. {title} is {pct}% done, so finishing it is a quick win.", { count, title: nearest.title, pct: nearest.pct })
          : t("You have {count} things in progress. Pick one to focus on: {title} is the furthest along, at {pct}%.", { count, title: nearest.title, pct: nearest.pct })}
      </p>
      <div className="flex shrink-0 flex-wrap gap-2">
        <Button asChild size="sm">
          <Link href={nearest.href}>{nearest.kind === "course" ? t("Continue course") : t("Continue path")}</Link>
        </Button>
        <Button disabled={pending} size="sm" variant="ghost" onClick={mute}>
          {pending ? t("Saving…") : t("Don't remind me")}
        </Button>
      </div>
    </div>
  );
}
