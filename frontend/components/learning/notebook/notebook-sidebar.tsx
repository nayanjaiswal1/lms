"use client";

import { useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ChevronRight, FilePlus, FileText, Folder, FolderOpen, FolderPlus, Layers, ListTree, MessageSquarePlus, Tags } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { NotebookRowMenu, restructure } from "@/components/learning/notebook/notebook-row-menu";
import { TopicsEditNav } from "@/components/learning/notebook/topics-edit-nav";
import { NewPageDialog } from "@/components/learning/notebook/new-page-dialog";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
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
  const { group, change } = useNotebookPrefs(saved);
  const search = useSearchParams();
  const timeline = search.get("view") === "timeline";
  const activeConcept = search.get(timeline ? "subcategory" : "topic") ?? "";
  const activeSubject = search.get(timeline ? "category" : "subject") ?? "";
  const groups = groupConcepts(concepts, group, "");
  const bySubject = group === "subject";
  const subjects = [...new Set(concepts.map((c) => c.subject))].sort();
  const topics = concepts.map((c) => c.concept);
  // New pages go where you are: the open page's folder, else the open folder.
  const openFolder = concepts.find((c) => c.concept === activeConcept)?.subject || activeSubject || undefined;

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
  // Drag a page onto a folder to move it there (desktop; touch uses the menu's Move to).
  const DRAG = "application/x-notebook-page";
  const [dropOn, setDropOn] = useState<string | null>(null);
  const dropProps = (folder: string) => ({
    onDragOver: (e: React.DragEvent) => {
      if (!e.dataTransfer.types.includes(DRAG)) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = "move";
      setDropOn(folder);
    },
    onDragLeave: (e: React.DragEvent) => {
      if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDropOn((f) => (f === folder ? null : f));
    },
    onDrop: (e: React.DragEvent) => {
      setDropOn(null);
      const page = e.dataTransfer.getData(DRAG);
      const from = concepts.find((c) => c.concept === page)?.subject;
      if (!page || !from) return;
      e.preventDefault();
      if (from !== folder) void restructure({ op: "move_topic", topic: page, to_subject: folder });
    },
  });
  const icon = (label: string, glyph: React.ReactNode) => (
    <Button aria-label={label} className="size-11 lg:size-7" size="icon" title={label} variant="ghost">
      {glyph}
    </Button>
  );

  return (
    <TopicsEditNav
      actions={
        <>
          <NewPageDialog pages={concepts} subject={openFolder} trigger={icon(openFolder ? `New page in ${openFolder}` : "New page", <FilePlus aria-hidden className="size-3.5" />)} />
          <NewPageDialog folder pages={concepts} trigger={icon("New folder", <FolderPlus aria-hidden className="size-3.5" />)} />
          <AddQuestionDialog topic={activeConcept || undefined} topics={topics} trigger={icon(activeConcept ? `Add question to ${activeConcept}` : "Add question", <MessageSquarePlus aria-hidden className="size-3.5" />)} />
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
        </>
      }
    >
      <Link aria-current={!activeConcept && !activeSubject ? "page" : undefined} className={cn(row(!activeConcept && !activeSubject), "pl-2")} href={link()}>
        <Layers aria-hidden className="size-4 shrink-0" />
        All topics
      </Link>
      {groups.length === 0 && <p className="px-3 py-2 text-[13px] text-muted-foreground">No topics yet.</p>}
      {groups.map((g) => {
        const folderActive = bySubject && !activeConcept && g.key === activeSubject;
        const summary = (
            <summary {...(bySubject ? dropProps(g.key) : {})} className={cn(row(folderActive), dropOn === g.key && "bg-primary/20 ring-1 ring-inset ring-primary", "cursor-pointer list-none pl-1.5 font-medium capitalize text-foreground [&::-webkit-details-marker]:hidden")}>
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
              <span className="shrink-0 text-[11px] font-normal tabular-nums text-muted-foreground">{g.items.length}</span>
            </summary>
        );
        return (
          <details
            className="group relative"
            key={g.key}
            open={g.items.some((c) => c.concept === activeConcept) || (bySubject && g.key === activeSubject) || undefined}
          >
            {/* Status groups are not folders: only subject folders get a right-click menu. */}
            {bySubject ? <NotebookRowMenu pages={concepts} subject={g.key}>{summary}</NotebookRowMenu> : summary}
            {/* Indent guide sits under the folder chevron, like VS Code's tree. */}
            <ul className="relative before:absolute before:inset-y-0 before:left-[13px] before:w-px before:bg-border">
              {g.items.map((c) => (
                <li className="relative" key={`${c.subject}/${c.concept}`}>
                  <NotebookRowMenu pages={concepts} subject={c.subject} topic={c.concept}>
                  <Link
                    aria-current={c.concept === activeConcept ? "page" : undefined}
                    className={cn(row(c.concept === activeConcept), "pl-7")}
                    draggable={bySubject}
                    href={link(c.subject, c.concept)}
                    onDragEnd={() => setDropOn(null)}
                    onDragStart={(e) => {
                      e.dataTransfer.setData(DRAG, c.concept);
                      e.dataTransfer.effectAllowed = "move";
                    }}
                  >
                    <FileText aria-hidden className="size-3.5 shrink-0 opacity-70" />
                    <span className="min-w-0 truncate">{c.concept}</span>
                    {c.due_count > 0 && (
                      <span className={badge} title={`${c.due_count} due`}>
                        {c.due_count}
                      </span>
                    )}
                  </Link>
                  </NotebookRowMenu>
                </li>
              ))}
            </ul>
          </details>
        );
      })}
    </TopicsEditNav>
  );
}
