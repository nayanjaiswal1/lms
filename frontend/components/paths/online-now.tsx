"use client";

import { useState } from "react";
import { pingOnline } from "@/lib/paths/guest-progress";

const BEAT_MS = 60_000;

/** "N online" for a public path: a heartbeat every 60s while the tab is visible. Nothing until the first answer. */
export function OnlineNow({ slug }: { slug: string }) {
  const [online, setOnline] = useState<number | null>(null);

  // Started and stopped with the element (React 19 ref cleanup), like the other page-lifetime timers.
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
      {online !== null && (
        <>
          <span aria-hidden className="h-2 w-2 rounded-full bg-success" />
          {online} online
        </>
      )}
    </p>
  );
}
