"use client";

import { useSearchParams } from "next/navigation";
import { FilePlus, FolderPlus, ListTree, MessageSquarePlus, Tags } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { NotebookRowMenu, restructure } from "@/components/learning/notebook/notebook-row-menu";
import { ExplorerPanel, ExplorerTree, type ExplorerFolder } from "@/components/explorer/explorer";
import { NewPageDialog } from "@/components/learning/notebook/new-page-dialog";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { groupConcepts, type NotebookPrefs } from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";

interface NotebookSidebarProps {
  concepts: ConceptSummary[];
  saved: NotebookPrefs;
}

// Notebook adapter over the shared explorer: maps topics to folders and supplies the notebook actions.
export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {
  const { group, change } = useNotebookPrefs(saved);
  const search = useSearchParams();
  const timeline = search.get("view") === "timeline";
  const activeConcept = search.get(timeline ? "subcategory" : "topic") ?? "";
  const activeSubject = search.get(timeline ? "category" : "subject") ?? "";
  const groups = groupConcepts(concepts, group, "");
  const bySubject = group === "subject";
  const topics = concepts.map((c) => c.concept);
  // New pages go where you are: the open page's folder, else the open folder.
  const openFolder = concepts.find((c) => c.concept === activeConcept)?.subject || activeSubject || undefined;

  // Filter the current view in place: Timeline by category/subcategory, By day and questions by subject/topic.
  const link = (subject?: string, topic?: string) => {
    const next = new URLSearchParams();
    if (timeline) {
      next.set("view", "timeline");
      if (subject) next.set("category", subject);
      if (topic) next.set("subcategory", topic);
    } else {
      // By day filters in place too; the questions view is the default.
      if (search.get("view") === "days") next.set("view", "days");
      if (topic) next.set("topic", topic);
      else if (subject) next.set("subject", subject);
    }
    const s = next.toString();
    return s ? `${ROUTES.LEARNING_SUBJECTS}?${s}` : ROUTES.LEARNING_SUBJECTS;
  };
  const nextGroup = bySubject ? "status" : "subject";
  const subjectOf = (concept: string) => concepts.find((c) => c.concept === concept)?.subject;
  // Status groups are not folders: no link, no menu, no drop.
  const folders: ExplorerFolder[] = groups.map((g) => ({
    id: g.key,
    label: g.key,
    href: bySubject ? link(g.key) : undefined,
    active: bySubject && !activeConcept && g.key === activeSubject,
    open: g.items.some((c) => c.concept === activeConcept) || (bySubject && g.key === activeSubject),
    items: g.items.map((c) => ({
      id: c.concept,
      label: c.concept,
      href: link(c.subject, c.concept),
      active: c.concept === activeConcept,
      badge: c.due_count > 0 ? c.due_count : undefined,
      badgeTitle: `${c.due_count} due`,
    })),
  }));
  const icon = (label: string, glyph: React.ReactNode) => (
    <Button aria-label={label} className="size-11 lg:size-7" size="icon" title={label} variant="ghost">
      {glyph}
    </Button>
  );

  return (
    <ExplorerPanel
      title="Topics"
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
      <ExplorerTree
        empty="No topics yet."
        folderMenu={bySubject ? (f, row) => <NotebookRowMenu pages={concepts} subject={f.id}>{row}</NotebookRowMenu> : undefined}
        folders={folders}
        itemMenu={(item, f, row) => <NotebookRowMenu pages={concepts} subject={subjectOf(item.id) ?? f.id} topic={item.id}>{row}</NotebookRowMenu>}
        onMove={bySubject ? (item, _from, to) => void restructure({ op: "move_topic", topic: item.id, to_subject: to.id }) : undefined}
        root={{ label: "All topics", href: link(), active: !activeConcept && !activeSubject }}
      />
    </ExplorerPanel>
  );
}
