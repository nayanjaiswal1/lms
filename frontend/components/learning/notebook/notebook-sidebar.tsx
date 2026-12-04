"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Segmented } from "@/components/shared/segmented";
import { groupConcepts, NOTEBOOK_GROUPS, type NotebookPrefs } from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";
import { cn } from "@/lib/utils";

const GROUP_OPTIONS = NOTEBOOK_GROUPS.map((value) => ({ value, label: value === "subject" ? "By subject" : "By status" }));

const decode = (v: string | string[] | undefined) => {
  try {
    return decodeURIComponent(Array.isArray(v) ? v[0] : (v ?? ""));
  } catch {
    return "";
  }
};

interface NotebookSidebarProps {
  concepts: ConceptSummary[];
  saved: NotebookPrefs;
}

/** Every concept, grouped by subject or status, with a search box; the open concept is marked. */
export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {
  const [q, setQ] = useQueryState("q", parseAsString.withDefault(""));
  const { group, change } = useNotebookPrefs(saved);
  const params = useParams<{ subject?: string; concept?: string }>();
  const active = decode(params.concept);
  const groups = groupConcepts(concepts, group, q);
  return (
    <nav aria-label="Notebook" className="flex min-w-0 flex-col gap-3">
      <Input aria-label="Search concepts" onChange={(e) => void setQ(e.target.value || null)} placeholder="Search concepts…" type="search" value={q} />
      <Segmented ariaLabel="Group concepts" className="self-start" onChange={(g) => change({ group: g })} options={GROUP_OPTIONS} showLabels value={group} />
      {groups.length === 0 && <p className="text-sm text-muted-foreground">{q ? "No concept matches." : "No concepts yet."}</p>}
      {groups.map((g) => (
        <details key={g.key} open={Boolean(q) || g.items.some((c) => c.concept === active)}>
          <summary className="cursor-pointer select-none truncate py-1 text-sm font-medium capitalize">
            {g.key} <span className="text-muted-foreground">({g.items.length})</span>
          </summary>
          <ul className="flex flex-col">
            {g.items.map((c) => (
              <li key={`${c.subject}/${c.concept}`}>
                <Link
                  aria-current={c.concept === active ? "page" : undefined}
                  className={cn(
                    "touch-target flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-muted",
                    c.concept === active && "bg-muted font-medium",
                  )}
                  href={ROUTES.learningConcept(c.subject, c.concept)}
                >
                  <span className="min-w-0 truncate">{c.concept}</span>
                  {c.due_count > 0 && <span className="text-xs text-muted-foreground">{c.due_count} due</span>}
                </Link>
              </li>
            ))}
          </ul>
        </details>
      ))}
    </nav>
  );
}
