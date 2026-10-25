"use client";

import { toast } from "sonner";
import { Copy, Link2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { useGuest } from "@/components/paths/guest-context";
import { describeProgress, positionsOf } from "@/lib/paths/progress-link";

interface GuestNoticesProps {
  name: string;
  slug: string;
  refs: string[];
}

/** What only browser-kept progress needs: copy it for an AI assistant, today's plan, storage and shared-link prompts. */
export function GuestNotices({ name, slug, refs }: GuestNoticesProps) {
  const { store, state } = useGuest();
  const today = state.today;

  async function copyProgress() {
    await navigator.clipboard.writeText(describeProgress(name, slug, positionsOf(state.done, refs), refs.length));
    toast.success("Progress copied. Paste it to your AI assistant.");
  }

  return (
    <section aria-label="Your progress" className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        {today ? (
          <p className="text-sm">
            <span className="font-medium">Today:</span> items {today.from}
            {today.to > today.from ? `–${today.to}` : ""}
          </p>
        ) : (
          <span />
        )}
        <Button size="sm" type="button" variant="outline" onClick={copyProgress}>
          <Copy aria-hidden className="h-4 w-4" />
          Copy my progress
        </Button>
      </div>
      {!state.persisted && (
        <output className="text-sm text-muted-foreground">
          Your browser is blocking storage, so this progress won&apos;t be remembered after you leave.
        </output>
      )}
      {state.linkError && (
        <div className="flex items-center justify-between gap-3 rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm" role="alert">
          <span>{state.linkError}</span>
          <Button size="sm" type="button" variant="ghost" onClick={() => store.dismissLink()}>
            Dismiss
          </Button>
        </div>
      )}
      {state.pendingLink && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-border bg-muted/40 p-3 text-sm" role="alert">
          <span className="flex items-center gap-2">
            <Link2 aria-hidden className="h-4 w-4" />
            {state.pendingLink.refs.length > 0
              ? `Apply ${state.pendingLink.refs.length} items from this link?`
              : "Apply the study plan from this link?"}
          </span>
          <span className="flex gap-2">
            <Button size="sm" type="button" onClick={() => store.applyLink()}>
              Apply
            </Button>
            <Button size="sm" type="button" variant="ghost" onClick={() => store.dismissLink()}>
              Dismiss
            </Button>
          </span>
        </div>
      )}
    </section>
  );
}
