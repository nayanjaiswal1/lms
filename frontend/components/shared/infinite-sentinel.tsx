"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";

interface InfiniteSentinelProps {
  hasMore: boolean;
  loading: boolean;
  onVisible: () => void;
  /** Button text; defaults to "Load more". */
  label?: string;
}

/** Placed under a list fed by useInfinitePage(): loads the next page when it
 *  scrolls into view, and doubles as a "Load more" button (keyboard, no
 *  IntersectionObserver). Renders nothing once the last page is in. */
export function InfiniteSentinel({ hasMore, loading, onVisible, label = "Load more" }: InfiniteSentinelProps) {
  if (!hasMore) return null;
  return (
    <div
      className="flex justify-center pt-4"
      ref={(el) => {
        if (!el || typeof IntersectionObserver === "undefined") return;
        const observer = new IntersectionObserver((entries) => entries[0]?.isIntersecting && onVisible(), {
          rootMargin: "400px",
        });
        observer.observe(el);
        return () => observer.disconnect();
      }}
    >
      <Button disabled={loading} variant="outline" onClick={onVisible}>
        {loading ? "Loading…" : label}
      </Button>
    </div>
  );
}
