import { useMemo, useSyncExternalStore } from "react";

// Headings count as "reached" once they cross the band between the sticky header and 40% down the viewport.
const READING_BAND = "-96px 0px -60% 0px";

function createStore(ids: string[]) {
  let active: string | null = ids[0] ?? null;
  const inBand = new Set<string>();
  const listeners = new Set<() => void>();
  let observer: IntersectionObserver | null = null;

  function start() {
    observer = new IntersectionObserver(
      (entries) => {
        for (const e of entries) {
          if (e.isIntersecting) inBand.add(e.target.id);
          else inBand.delete(e.target.id);
        }
        // the last id in page order inside the band (the furthest one the reader has reached); none inside keeps the previous one
        const next = ids.findLast((id) => inBand.has(id)) ?? active;
        if (next === active) return;
        active = next;
        listeners.forEach((l) => l());
      },
      { rootMargin: READING_BAND },
    );
    for (const id of ids) {
      const el = document.getElementById(id);
      if (el) observer.observe(el);
    }
  }

  return {
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      if (listeners.size === 1) start();
      return () => {
        listeners.delete(listener);
        if (listeners.size === 0) observer?.disconnect();
      };
    },
    get: () => active,
  };
}

/** The id (of `ids`) of the element the reader is currently at, for highlighting a table of contents. */
export function useActiveAnchor(ids: string[]): string | null {
  const key = ids.join("|");
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `key` is the content of `ids`; a new array with the same ids keeps the store
  const store = useMemo(() => createStore(ids), [key]);
  return useSyncExternalStore(store.subscribe, store.get, () => null);
}
