"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useQueryState } from "nuqs";
import { toast } from "sonner";
import { apiFetch } from "@/lib/client/api";
import type { WikiPageDetail, WikiSearchResult } from "@/lib/server/wiki";
import ROUTES from "@/lib/routes";

import { Button } from "@nayanjaiswal1/kit/ui/button";
const DEBOUNCE_MS = 300;

interface WikiSearchProps {
  spaceSlug?: string;
}

export function WikiSearch({ spaceSlug }: WikiSearchProps) {
  const router = useRouter();
  const [query] = useQueryState("q", { defaultValue: "" });
  const [results, setResults] = useState<WikiSearchResult[] | null>(null);

  useEffect(() => {
    if (query.trim().length < 2) return;
    let stale = false;
    const t = setTimeout(async () => {
      const params = new URLSearchParams({ q: query });
      if (spaceSlug) params.set("space", spaceSlug);
      const data = await apiFetch<WikiSearchResult[]>(`/wiki/search?${params.toString()}`);
      if (!stale) setResults(data ?? []);
    }, DEBOUNCE_MS);
    return () => {
      stale = true;
      clearTimeout(t);
    };
  }, [query, spaceSlug]);
  // A short query hides the list without clearing state inside the effect.
  const shown = query.trim().length < 2 ? null : results;

  async function openResult(result: WikiSearchResult) {
    const detail = await apiFetch<WikiPageDetail>(`/wiki/pages/${result.page_id}`);
    if (!detail) {
      toast.error("Couldn't open that page.");
      return;
    }
    router.push(ROUTES.wikiPage(detail.space_slug, ...detail.breadcrumb.map((b) => b.slug)));
  }

  return (
    <div className="flex flex-col gap-3">
      {shown !== null && (
        <ul className="flex flex-col gap-2">
          {shown.length === 0 && <p className="text-sm text-muted-foreground">No pages found.</p>}
          {shown.map((r) => (
            <li key={r.page_id}>
              <Button className="card-base card-interactive block w-full p-4 text-start" type="button" variant="unstyled" onClick={() => void openResult(r)}>
                <p className="font-medium text-foreground">{r.title}</p>
                <p className="text-xs text-muted-foreground">{r.space_name}</p>
                {r.excerpt && <p className="mt-1 line-clamp-2 text-sm text-muted-foreground">{r.excerpt}</p>}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
