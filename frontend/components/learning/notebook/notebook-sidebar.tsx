"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ChevronRight, FileText, Folder, FolderOpen, Layers, ListTree, Tags } from "lucide-react";
import { parseAsString, useQueryState } from "nuqs";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { NotebookRowMenu } from "@/components/learning/notebook/notebook-row-menu";
import { TopicsEditNav } from "@/components/learning/notebook/topics-edit-nav";
import { groupConcepts, type NotebookPrefs } from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";
import { cn } from "@/lib/utils";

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
  // VS Code explorer rows: dense on desktop, 44px touch targets below lg.
  const row = (current: boolean) =>
    cn(
      "relative flex min-h-11 items-center gap-1.5 pr-2 text-[13px] lg:min-h-0 lg:h-[26px]",
      "before:absolute before:inset-y-0 before:left-0 before:w-0.5",
      current ? "bg-primary/15 text-foreground before:bg-primary" : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
    );
  const badge = "ml-auto shrink-0 rounded-full bg-primary/15 px-1.5 text-[10px] font-medium leading-4 tabular-nums text-primary";
  const nextGroup = bySubject ? "status" : "subject";

  return (
    <TopicsEditNav
      actions={
        <Button
          aria-label={bySubject ? "Group by status" : "Group by subject"}
          className="size-11 lg:size-7"
          onClick={() => change({ group: nextGroup })}
          size="icon"
          title={bySubject ? "Grouped by subject: switch to status" : "Grouped by status: switch to subject"}
          variant="ghost"
        >
          {bySubject ? <ListTree aria-hidden className="size-3.5" /> : <Tags aria-hidden className="size-3.5" />}
        </Button>
      }
    >
      <div className="px-2 pb-1.5 pt-1">
        <Input aria-label="Search topics" className="h-8 text-[13px]" onChange={(e) => void setQ(e.target.value || null)} placeholder="Search topics…" type="search" value={q} />
      </div>
      <Link aria-current={!activeConcept && !activeSubject ? "page" : undefined} className={cn(row(!activeConcept && !activeSubject), "pl-2")} href={link()}>
        <Layers aria-hidden className="size-4 shrink-0" />
        All topics
      </Link>
      {groups.length === 0 && <p className="px-3 py-2 text-[13px] text-muted-foreground">{q ? "No topic matches." : "No topics yet."}</p>}
      {groups.map((g) => {
        const folderActive = bySubject && !activeConcept && g.key === activeSubject;
        return (
          <details
            className="group relative"
            key={g.key}
            open={Boolean(q) || g.items.some((c) => c.concept === activeConcept) || (bySubject && g.key === activeSubject) || undefined}
          >
            <summary className={cn(row(folderActive), "cursor-pointer list-none pl-1.5 font-medium capitalize text-foreground [&::-webkit-details-marker]:hidden")}>
              <ChevronRight aria-hidden className="size-3.5 shrink-0 text-muted-foreground transition-transform duration-fast group-open:rotate-90 motion-reduce:transition-none" />
              <Folder aria-hidden className="size-4 shrink-0 text-primary/80 group-open:hidden" />
              <FolderOpen aria-hidden className="hidden size-4 shrink-0 text-primary/80 group-open:block" />
              {bySubject ? (
                <Link aria-current={folderActive ? "page" : undefined} className="min-w-0 flex-1 truncate" href={link(g.key)}>
                  {g.key}
                </Link>
              ) : (
                <span className="min-w-0 flex-1 truncate">{g.key}</span>
              )}
              <span className="shrink-0 text-[11px] font-normal tabular-nums text-muted-foreground group-data-[editing=true]/nav:pr-8">{g.items.length}</span>
            </summary>
            {bySubject && (
              <div className="absolute right-1 top-0 hidden group-data-[editing=true]/nav:block">
                <NotebookRowMenu subject={g.key} subjects={subjects} topics={topics} />
              </div>
            )}
            {/* Indent guide sits under the folder chevron, like VS Code's tree. */}
            <ul className="relative before:absolute before:inset-y-0 before:left-[13px] before:w-px before:bg-border">
              {g.items.map((c) => (
                <li className="relative" key={`${c.subject}/${c.concept}`}>
                  <Link aria-current={c.concept === activeConcept ? "page" : undefined} className={cn(row(c.concept === activeConcept), "pl-7")} href={link(c.subject, c.concept)}>
                    <FileText aria-hidden className="size-3.5 shrink-0 opacity-70" />
                    <span className="min-w-0 truncate">{c.concept}</span>
                    {c.due_count > 0 && (
                      <span className={cn(badge, "group-data-[editing=true]/nav:mr-7")} title={`${c.due_count} due`}>
                        {c.due_count}
                      </span>
                    )}
                  </Link>
                  {bySubject && (
                    <div className="absolute right-1 top-0 hidden group-data-[editing=true]/nav:block">
                      <NotebookRowMenu subject={c.subject} subjects={subjects} topic={c.concept} topics={topics} />
                    </div>
                  )}
                </li>
              ))}
            </ul>
          </details>
        );
      })}
    </TopicsEditNav>
  );
}
