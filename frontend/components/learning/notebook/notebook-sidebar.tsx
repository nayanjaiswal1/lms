"use client";

import { useState } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { FilePlus, FolderPlus, ListTree, MessageSquarePlus, Route, Tags } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { NotebookRowMenu, restructure } from "@/components/learning/notebook/notebook-row-menu";
import { ExplorerPanel, ExplorerTree, Tip, type ExplorerFolder } from "@/components/explorer/explorer";
import { NewPageDialog } from "@/components/learning/notebook/new-page-dialog";
import { AddQuestionDialog } from "@/components/questions/add-question-dialog";
import { groupConcepts, NOTEBOOK_GROUP_NEXT, type NotebookPrefs } from "@/lib/learning/notebook";
import { useNotebookPrefs } from "@/lib/learning/use-notebook-prefs";
import ROUTES from "@/lib/routes";
import type { ConceptSummary } from "@/lib/server/concepts";

interface NotebookSidebarProps {
  concepts: ConceptSummary[];
  saved: NotebookPrefs;
}

// Notebook adapter over the shared explorer: maps topics to folders and supplies the notebook actions.
export function NotebookSidebar({ concepts, saved }: NotebookSidebarProps) {
  const router = useRouter();
  const [dialog, setDialog] = useState<"page" | "folder" | "question" | null>(null);
  const { group, change } = useNotebookPrefs(saved);
  const search = useSearchParams();
  const pathname = usePathname();
  const openPage = pathname.startsWith(`${ROUTES.LEARNING_SUBJECTS}/`) ? decodeURIComponent(pathname.split("/").pop() ?? "") : "";
  const timeline = search.get("view") === "timeline";
  const activeConcept = openPage || (search.get(timeline ? "subcategory" : "topic") ?? "");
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
  const nextGroup = NOTEBOOK_GROUP_NEXT[group];
  const subjectOf = (concept: string) => concepts.find((c) => c.concept === concept)?.subject;
  // Status and path groups are not folders: no link, no menu, no drop.
  const folders: ExplorerFolder[] = groups.map((g) => ({
    id: g.key,
    label: g.key,
    href: bySubject ? link(g.key) : undefined,
    active: bySubject && !activeConcept && g.key === activeSubject,
    open: g.items.some((c) => c.concept === activeConcept) || (bySubject && g.key === activeSubject),
    items: g.items.map((c) => ({
      id: c.concept,
      label: c.label || c.concept,
      href: ROUTES.learningConcept(c.subject, c.concept),
      active: c.concept === activeConcept,
      badge: c.due_count > 0 ? c.due_count : undefined,
      badgeTitle: `${c.due_count} due`,
    })),
  }));
  // Icon buttons open their dialogs by state, so each can carry a real tooltip.
  const icon = (label: string, glyph: React.ReactNode, onClick: () => void) => (
    <Tip label={label}>
      <Button aria-label={label} className="size-11 lg:size-8" onClick={onClick} size="icon" variant="ghost">
        {glyph}
      </Button>
    </Tip>
  );
  const groupLabel = `Group by ${nextGroup}`;
  const groupIcon = { subject: <Tags aria-hidden className="size-4" />, status: <ListTree aria-hidden className="size-4" />, path: <Route aria-hidden className="size-4" /> }[nextGroup];

  const dialogs = (
    <>
      <NewPageDialog onOpenChange={(o) => !o && setDialog(null)} open={dialog === "page"} pages={concepts} subject={openFolder} />
      <NewPageDialog folder onOpenChange={(o) => !o && setDialog(null)} open={dialog === "folder"} pages={concepts} />
      <AddQuestionDialog onOpenChange={(o) => !o && setDialog(null)} open={dialog === "question"} topic={activeConcept || undefined} topics={topics} />
    </>
  );
  // Phones: a select instead of the tree (one row, native picker), same links and actions.
  const current = activeConcept ? link(subjectOf(activeConcept) ?? activeSubject, activeConcept) : activeSubject ? link(activeSubject) : link();

  return (
    <>
    <div className="flex items-center gap-1 lg:hidden">
      <select
        aria-label="Topic"
        className="h-11 min-w-0 flex-1 rounded-md border border-input bg-background px-3 text-sm text-foreground"
        onChange={(e) => router.push(e.target.value)}
        value={current}
      >
        <option value={link()}>All topics</option>
        {folders.map((f) => (
          <optgroup key={f.id} label={f.label}>
            {f.href && <option value={f.href}>All in {f.label}</option>}
            {f.items.map((i) => (
              <option key={i.id} value={i.href}>
                {i.label}
                {typeof i.badge === "number" ? ` (${i.badge} due)` : ""}
              </option>
            ))}
          </optgroup>
        ))}
      </select>
      {icon(openFolder ? `New page in ${openFolder}` : "New page", <FilePlus aria-hidden className="size-4" />, () => setDialog("page"))}
      {icon(activeConcept ? `Add question to ${activeConcept}` : "Add question", <MessageSquarePlus aria-hidden className="size-4" />, () => setDialog("question"))}
      {icon("New folder", <FolderPlus aria-hidden className="size-4" />, () => setDialog("folder"))}
    </div>
    {dialogs}
    <ExplorerPanel
      className="hidden lg:flex"
      title="Topics"
      actions={
        <>
          {icon(openFolder ? `New page in ${openFolder}` : "New page", <FilePlus aria-hidden className="size-4" />, () => setDialog("page"))}
          {icon("New folder", <FolderPlus aria-hidden className="size-4" />, () => setDialog("folder"))}
          {icon(activeConcept ? `Add question to ${activeConcept}` : "Add question", <MessageSquarePlus aria-hidden className="size-4" />, () => setDialog("question"))}
          {icon(groupLabel, groupIcon, () => change({ group: nextGroup }))}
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
    </>
  );
}
