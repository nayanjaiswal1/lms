"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ChevronRight, FileText, Folder, FolderOpen, Library } from "lucide-react";
import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { NotebookRowMenu } from "@/components/learning/notebook/notebook-row-menu";
import { TopicsEditNav } from "@/components/learning/notebook/topics-edit-nav";
import { groupConcepts } from "@/lib/learning/notebook";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";
import { cn } from "@/lib/utils";

interface NotebookSidebarProps {
  concepts: ConceptSummary[];
}

const ROW = "flex min-h-11 items-center gap-1.5 rounded-sm pr-2 text-sm transition-colors duration-fast ease-smooth lg:min-h-7";
const rowState = (current: boolean) =>
  current ? "bg-primary/10 font-medium text-primary" : "text-foreground hover:bg-muted/70";

export function NotebookSidebar({ concepts }: NotebookSidebarProps) {
  const [q, setQ] = useQueryState("q", parseAsString.withDefault(""));
  const search = useSearchParams();
  const timeline = search.get("view") === "timeline";
  const activeConcept = search.get(timeline ? "subcategory" : "topic") ?? "";
  const activeSubject = search.get(timeline ? "category" : "subject") ?? "";
  const groups = groupConcepts(concepts, q);
  const subjects = groups.map((g) => g.key);
  const topics = concepts.map((c) => c.concept);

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
  const allActive = !activeConcept && !activeSubject;

  return (
    <TopicsEditNav>
      <Input aria-label="Search topics" onChange={(e) => void setQ(e.target.value || null)} placeholder="Search topics…" type="search" value={q} />
      <div className="mt-1 flex flex-col">
        <Link aria-current={allActive ? "page" : undefined} className={cn(ROW, "pl-2", rowState(allActive))} href={link()}>
          <Library aria-hidden className="size-4 shrink-0 text-muted-foreground" />
          <span className="min-w-0 flex-1 truncate">All topics</span>
          <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{concepts.length}</span>
        </Link>
        {groups.length === 0 && <p className="px-2 py-3 text-sm text-muted-foreground">{q ? "No topic matches." : "No topics yet."}</p>}
        <ul aria-label="Subjects" className="flex flex-col">
          {groups.map((g) => {
            const subjectActive = !activeConcept && g.key === activeSubject;
            const open = Boolean(q) || g.key === activeSubject || g.items.some((c) => c.concept === activeConcept);
            return (
              <li key={g.key}>
                <details className="group/folder relative" open={open || undefined}>
                  <summary className={cn(ROW, "cursor-pointer list-none pl-1 [&::-webkit-details-marker]:hidden", rowState(subjectActive))}>
                    <ChevronRight aria-hidden className="size-4 shrink-0 text-muted-foreground transition-transform duration-fast group-open/folder:rotate-90" />
                    <Folder aria-hidden className="size-4 shrink-0 text-muted-foreground group-open/folder:hidden" />
                    <FolderOpen aria-hidden className="hidden size-4 shrink-0 text-muted-foreground group-open/folder:block" />
                    <Link aria-current={subjectActive ? "page" : undefined} className="min-w-0 flex-1 truncate hover:underline" href={link(g.key)}>
                      {g.key}
                    </Link>
                    <span className="shrink-0 text-xs tabular-nums text-muted-foreground group-data-[editing=true]/nav:pr-8">{g.items.length}</span>
                  </summary>
                  <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
                    <NotebookRowMenu subject={g.key} subjects={subjects} topics={topics} />
                  </div>
                  <ul className="ml-3 flex flex-col border-l border-border/60">
                    {g.items.map((c) => {
                      const current = c.concept === activeConcept;
                      return (
                        <li className="relative" key={`${c.subject}/${c.concept}`}>
                          <Link aria-current={current ? "page" : undefined} className={cn(ROW, "pl-3", rowState(current))} href={link(c.subject, c.concept)}>
                            <FileText aria-hidden className="size-4 shrink-0 text-muted-foreground" />
                            <span className="min-w-0 flex-1 truncate">{c.concept}</span>
                            {c.due_count > 0 && (
                              <span className="shrink-0 rounded-sm bg-warning/15 px-1.5 text-xs tabular-nums text-warning group-data-[editing=true]/nav:mr-7">{c.due_count}</span>
                            )}
                          </Link>
                          <div className="absolute right-0 top-0.5 hidden group-data-[editing=true]/nav:block">
                            <NotebookRowMenu subject={c.subject} subjects={subjects} topic={c.concept} topics={topics} />
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                </details>
              </li>
            );
          })}
        </ul>
      </div>
    </TopicsEditNav>
  );
}
