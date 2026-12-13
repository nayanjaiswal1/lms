"use client";

import { useState } from "react";
import { pingOnline } from "@/lib/paths/guest-progress";

const BEAT_MS = 60_000;

export function OnlineNow({ slug }: { slug: string }) {
  const [online, setOnline] = useState<number | null>(null);

  const watch = (node: HTMLElement | null) => {
    if (!node) return;
    const beat = () => {
      if (document.visibilityState === "visible") void pingOnline("path", slug).then(setOnline);
    };
    beat();
    const timer = setInterval(beat, BEAT_MS);
    document.addEventListener("visibilitychange", beat);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", beat);
    };
  };

  return (
    <p aria-live="polite" className="flex items-center gap-2 text-xs text-muted-foreground" ref={watch}>
      {online !== null && online > 1 && (
        <>
          <span aria-hidden className="h-2 w-2 rounded-full bg-success" />
          {online - 1} other {online === 2 ? "learner" : "learners"} here now
        </>
      )}
    </p>
  );
}
