"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { RefreshCw, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { RegenerateRoadmapButton } from "@/components/paths/regenerate-roadmap-button";
import { IconMessage } from "@/components/shared/icon-message";
import { POLL_TOTAL_MS, pollDelay } from "@/lib/paths/generation-poll";

interface GeneratingNoticeProps {
  pathId: string;
  owner: boolean;
}

/** Shown while a roadmap generates: refreshes the page with backoff, and stops (with a manual way out) after POLL_TOTAL_MS. */
export function GeneratingNotice({ pathId, owner }: GeneratingNoticeProps) {
  const router = useRouter();
  const [timedOut, setTimedOut] = useState(false);

  // The timer is the only way to re-read server data on a schedule; it is cleared on unmount, which is
  // also what happens when the status leaves 'generating' and the page stops rendering this notice.
  useEffect(() => {
    const started = Date.now();
    let attempt = 0;
    let timer: ReturnType<typeof setTimeout>;
    const tick = () => {
      if (Date.now() - started >= POLL_TOTAL_MS) {
        setTimedOut(true);
        return;
      }
      router.refresh();
      timer = setTimeout(tick, pollDelay(attempt++));
    };
    timer = setTimeout(tick, pollDelay(attempt++));
    return () => clearTimeout(timer);
  }, [router]);

  if (timedOut) {
    return (
      <output className="block">
      <IconMessage className="ai-surface p-6" icon={Sparkles} size="md" tone="ai" variant="plain">
        <p>Taking longer than expected. Refresh to check again{owner ? ", or regenerate the roadmap" : ""}.</p>
        <div className="mt-3 flex flex-wrap gap-2">
          <Button size="sm" variant="outline" onClick={() => router.refresh()}>
            <RefreshCw aria-hidden className="mr-2 h-4 w-4" />
            Refresh
          </Button>
          {owner && <RegenerateRoadmapButton label="Regenerate" pathId={pathId} />}
        </div>
      </IconMessage>
      </output>
    );
  }

  return (
    <output className="block">
      <IconMessage className="ai-surface p-6" icon={Sparkles} size="md" tone="ai" variant="plain">
        AI is building your personalized roadmap: phases, milestones, and modules tailored to your goal. This page
        refreshes automatically.
      </IconMessage>
    </output>
  );
}
