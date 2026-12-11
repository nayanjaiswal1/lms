"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { groupConcepts, NOTEBOOK_GROUPS, type NotebookPrefs } from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";
import { cn } from "@/lib/utils";

const GROUP_OPTIONS = NOTEBOOK_GROUPS.map((value) => ({ value, label: value === "subject" ? "By subject" : "By status" }));

interface NotebookSidebarProps {
  concepts: ConceptSummary[];
  saved: NotebookPrefs;
}

export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {
  const [q, setQ] = useQueryState("q", parseAsString.withDefault(""));
  const { group, change } = useNotebookPrefs(saved);
  const search = useSearchParams();
  const activeConcept = search.get("topic") ?? "";
  const activeSubject = search.get("subject") ?? "";
  const groups = groupConcepts(concepts, group, q);
  return (
    <nav aria-label="Notebook" className="flex min-w-0 flex-col gap-3">
      <Input aria-label="Search concepts" onChange={(e) => void setQ(e.target.value || null)} placeholder="Search concepts…" type="search" value={q} />
      <Segmented ariaLabel="Group concepts" className="self-start" onChange={(g) => change({ group: g })} options={GROUP_OPTIONS} showLabels value={group} />
      {groups.length === 0 && <p className="text-sm text-muted-foreground">{q ? "No concept matches." : "No concepts yet."}</p>}
      {groups.map((g) => (
        <details key={g.key} open={Boolean(q) || g.items.some((c) => c.concept === activeConcept) || (group === "subject" && g.key === activeSubject)}>
          <summary className="cursor-pointer select-none truncate py-1 text-sm font-medium capitalize">
            {g.key} <span className="text-muted-foreground">({g.items.length})</span>
          </summary>
          <ul className="flex flex-col">
            {group === "subject" && (
              <li>
                <Link
                  aria-current={!activeConcept && g.key === activeSubject ? "page" : undefined}
                  className={cn("touch-target flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-muted", !activeConcept && g.key === activeSubject && "bg-muted font-medium")}
                  href={`${ROUTES.LEARNING_SUBJECTS}?subject=${encodeURIComponent(g.key)}`}
                >
                  <span className="min-w-0 truncate">All {g.key}</span>
                </Link>
              </li>
            )}
            {g.items.map((c) => (
              <li key={`${c.subject}/${c.concept}`}>
                <Link
                  aria-current={c.concept === activeConcept ? "page" : undefined}
                  className={cn(
                    "touch-target flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm hover:bg-muted",
                    c.concept === activeConcept && "bg-muted font-medium",
                  )}
                  href={`${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(c.concept)}`}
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
