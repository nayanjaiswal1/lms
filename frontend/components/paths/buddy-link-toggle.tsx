"use client";

import { useMemo, useState } from "react";
import { Info } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Switch } from "@/components/ui/switch";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { BUDDY_COPY } from "@/lib/constants";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { setBuddyLinkAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import type { BuddyLink } from "@/lib/server/paths";

/** The on/off switch for the reusable join link; while on, the link can be copied and shared. */
export function BuddyLinkToggle({ pathId, link }: { pathId: string; link: BuddyLink }) {
  const [enabled, setEnabled] = useState(link.enabled);
  const [token, setToken] = useState(link.token ?? "");
  const saver = useMemo(
    () =>
      new DebouncedSaver<{ enabled: boolean }>(
        async (change) => {
          const result = await setBuddyLinkAction(pathId, Boolean(change.enabled));
          if (result.ok) setToken(result.data?.token ?? "");
          return { ok: Boolean(result.ok), error: result.error };
        },
        {
          onError: (message) => {
            setEnabled(link.enabled);
            toast.error(message || BUDDY_COPY.failed);
          },
        },
      ),
    [pathId, link.enabled],
  );

  function toggle(next: boolean) {
    setEnabled(next);
    saver.queue({ enabled: next }, { enabled: link.enabled });
  }

  async function copy() {
    const url = `${window.location.origin}${ROUTES.PATHS}?buddyToken=${encodeURIComponent(token)}`;
    try {
      await navigator.clipboard.writeText(url);
      toast.success(BUDDY_COPY.linkCopied);
    } catch {
      toast.message(url);
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-1.5">
          <Label htmlFor={`buddy-link-${pathId}`}>{BUDDY_COPY.linkSwitch}</Label>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button aria-label={BUDDY_COPY.linkHint} className="h-6 w-6 text-muted-foreground" size="icon" type="button" variant="ghost">
                <Info aria-hidden className="h-4 w-4" />
              </Button>
            </TooltipTrigger>
            <TooltipContent className="max-w-60">{BUDDY_COPY.linkHint}</TooltipContent>
          </Tooltip>
        </div>
        <Switch checked={enabled} id={`buddy-link-${pathId}`} onCheckedChange={toggle} />
      </div>
      {enabled && token && (
        <Button type="button" variant="outline" onClick={() => void copy()}>
          {BUDDY_COPY.copyLink}
        </Button>
      )}
    </div>
  );
}
