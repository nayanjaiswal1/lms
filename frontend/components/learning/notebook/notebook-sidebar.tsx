"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ChevronRight } from "lucide-react";
import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { NotebookRowMenu } from "@/components/learning/notebook/notebook-row-menu";
import { TopicsEditNav } from "@/components/learning/notebook/topics-edit-nav";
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

// The one notebook sidebar: every topic (questions and notes), search, grouping and edit.
export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {
  const [q, setQ] = useQueryState("q", parseAsString.withDefault(""));
  const { group, change } = useNotebookPrefs(saved);
  const search = useSearchParams();
  const timeline = search.get("view") === "timeline";
  const activeConcept = search.get(timeline ? "subcategory" : "topic") ?? "";
  const activeSubject = search.get(timeline ? "category" : "subject") ?? "";
  const groups = groupConcepts(concepts, group, q);
  const bySubject = group === "subject";
  const subjects = [...new Set(concepts.map((c) => c.subject))].sort();
  const topics = concepts.map((c) => c.concept);

  // Filter the Timeline in place (it filters by category/subcategory); other views open the question list.
  const link = (subject?: string, topic?: string) => {
    const next = new URLSearchParams();
    if (timeline) {
      next.set("view", "timeline");
      if (subject) next.set("category", subject);
      if (topic) next.set("subcategory", topic);
    } else if (topic) next.set("topic", topic);
    else if (subject) next.set("subject", subject);
    const s = next.toString();
    return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
  };
  const row = (current: boolean) =>
    cn("touch-target flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm", current ? "bg-muted font-medium" : "text-muted-foreground hover:bg-muted/50 hover:text-foreground");

  return (
    <TopicsEditNav>
      <Input aria-label="Search topics" onChange={(e) => void setQ(e.target.value || null)} placeholder="Search topics…" type="search" value={q} />
      <Segmented ariaLabel="Group topics" className="my-1 self-start" onChange={(g) => change({ group: g })} options={GROUP_OPTIONS} showLabels value={group} />
      <Link aria-current={!activeConcept && !activeSubject ? "page" : undefined} className={row(!activeConcept && !activeSubject)} href={link()}>
        All topics
      </Link>
      {groups.length === 0 && <p className="px-2 text-sm text-muted-foreground">{q ? "No topic matches." : "No topics yet."}</p>}
      {groups.map((g) => (
        <details
          className="group relative"
          key={g.key}
          open={Boolean(q) || g.items.some((c) => c.concept === activeConcept) || (bySubject && g.key === activeSubject) || undefined}
        >
          <summary className="flex cursor-pointer list-none items-center gap-1.5 rounded-md px-2 py-1.5 text-sm font-medium capitalize hover:bg-muted/50 [&::-webkit-details-marker]:hidden">
            <ChevronRight aria-hidden className="size-3.5 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-90" />
            {bySubject ? (
              <Link
                aria-current={!activeConcept && g.key === activeSubject ? "page" : undefined}
                className={cn("min-w-0 flex-1 truncate hover:underline", !activeConcept && g.key === activeSubject && "text-primary")}
                href={link(g.key)}
              >
                {g.key}
              </Link>
            ) : (
              <span className="min-w-0 flex-1 truncate">{g.key}</span>
            )}
            <span className="shrink-0 text-xs font-normal tabular-nums text-muted-foreground group-data-[editing=true]/nav:pr-8">{g.items.length}</span>
          </summary>
          {bySubject && (
            <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
              <NotebookRowMenu subject={g.key} subjects={subjects} topics={topics} />
            </div>
          )}
          <ul className="ml-4 mt-0.5 flex flex-col gap-0.5 border-l pl-2">
            {g.items.map((c) => (
              <li className="relative" key={`${c.subject}/${c.concept}`}>
                <Link aria-current={c.concept === activeConcept ? "page" : undefined} className={row(c.concept === activeConcept)} href={link(c.subject, c.concept)}>
                  <span className="min-w-0 truncate">{c.concept}</span>
                  {c.due_count > 0 && <span className="shrink-0 text-xs tabular-nums text-muted-foreground group-data-[editing=true]/nav:pr-7">{c.due_count} due</span>}
                </Link>
                {bySubject && (
                  <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
                    <NotebookRowMenu subject={c.subject} subjects={subjects} topic={c.concept} topics={topics} />
                  </div>
                )}
              </li>
            ))}
          </ul>
        </details>
      ))}
    </TopicsEditNav>
  );
}
