"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { apiFetch } from "@/lib/client/api";
import type { Page } from "@/lib/pagination";
import type { ActionResult } from "@/lib/server/api";

/** Fetches the page after `cursor` — a server action wrapping apiActionPage(). */
export type LoadMorePage<T> = (cursor: string) => Promise<ActionResult<Page<T>>>;

interface Loaded<T> {
  base: Page<T>;
  items: T[];
  cursor?: string;
}

/** Infinite scroll for a cursor-paginated list (lib/pagination.ts): `initial` is
 *  the server-rendered first page, `loadMore` fetches the rest as the sentinel
 *  (<InfiniteSentinel>) scrolls into view. A fresh `initial` (filter change,
 *  router.refresh() after a mutation) restarts the list from its first page. */
export function useInfinitePage<T>(initial: Page<T>, loadMore: LoadMorePage<T>) {
  const [state, setState] = useState<Loaded<T>>({ base: initial, items: initial.items, cursor: initial.next_cursor });
  const [loading, startTransition] = useTransition();

  let current = state;
  if (state.base !== initial) {
    current = { base: initial, items: initial.items, cursor: initial.next_cursor };
    setState(current);
  }

  function fetchNext() {
    const { cursor } = current;
    if (!cursor || loading) return;
    startTransition(async () => {
      const res = await loadMore(cursor);
      if (!res.ok || !res.data) {
        toast.error(res.error ?? "Couldn't load more.");
        return;
      }
      const next = res.data;
      setState((prev) => ({ ...prev, items: [...prev.items, ...next.items], cursor: next.next_cursor }));
    });
  }

  /** Local edits (a new comment, a removed row) on top of the loaded pages. */
  function setItems(update: (items: T[]) => T[]) {
    setState((prev) => ({ ...prev, items: update(prev.items) }));
  }

  return { items: current.items, hasMore: Boolean(current.cursor), loading, fetchNext, setItems };
}

/** LoadMorePage for lists served by a client-readable GET (`apiFetch`) instead of a server action. */
export function apiFetchLoader<T>(pathFor: (cursor: string) => string): LoadMorePage<T> {
  return async (cursor) => {
    const page = await apiFetch<Page<T>>(pathFor(cursor));
    return page ? { ok: true, data: page } : { error: "Couldn't load more." };
  };
}
