"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";
import { apiFetch } from "@/lib/client/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { ActionResult } from "@/lib/server/api";

export type LoadMorePage<T> = (cursor: string) => Promise<ActionResult<Page<T>>>;

interface Loaded<T> {
  base: Page<T>;
  items: T[];
  cursor?: string;
}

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

  function setItems(update: (items: T[]) => T[]) {
    setState((prev) => ({ ...prev, items: update(prev.items) }));
  }

  return { items: current.items, hasMore: Boolean(current.cursor), loading, fetchNext, setItems };
}

export function apiFetchLoader<T>(pathFor: (cursor: string) => string): LoadMorePage<T> {
  return async (cursor) => {
    const page = await apiFetch<Page<T>>(pathFor(cursor));
    return page ? { ok: true, data: page } : { error: "Couldn't load more." };
  };
}
