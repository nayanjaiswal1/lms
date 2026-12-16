"use client";

import { ExplorerPanel, ExplorerTree, type ExplorerFolder } from "@/components/explorer/explorer";
import { NotebookRowMenu, restructure } from "@/components/learning/notebook/notebook-row-menu";
import ROUTES from "@/lib/routes";

interface Topic {
  concept: string;
  subject: string;
  total: number;
  due: number;
}

function topicHref(topic?: string) {
  return topic ? `${ROUTES.LEARNING_SUBJECTS}?topic=${encodeURIComponent(topic)}` : ROUTES.LEARNING_SUBJECTS;
}

// Question-topics adapter over the shared explorer, for accounts without notes (no notes links, no new pages).
export function TopicsSidebar({ topics, active }: { topics: Topic[]; active?: string }) {
  const pages = topics.map((t) => ({ subject: t.subject, concept: t.concept }));
  const bySubject = new Map<string, Topic[]>();
  for (const t of topics) bySubject.set(t.subject, [...(bySubject.get(t.subject) ?? []), t]);
  const folders: ExplorerFolder[] = [...bySubject].map(([subject, list]) => ({
    id: subject,
    label: subject,
    // Questions filter by topic only, so a folder is not a link.
    open: list.some((t) => t.concept === active),
    items: list.map((t) => ({
      id: t.concept,
      label: t.concept,
      href: topicHref(t.concept),
      active: t.concept === active,
      badge: t.due > 0 ? `${t.due} due` : t.total,
    })),
  }));
  return (
    <ExplorerPanel title="Topics">
      <ExplorerTree
        empty="No topics yet."
        folderMenu={(f, row) => <NotebookRowMenu notes={false} pages={pages} subject={f.id}>{row}</NotebookRowMenu>}
        folders={folders}
        itemMenu={(item, f, row) => <NotebookRowMenu notes={false} pages={pages} subject={f.id} topic={item.id}>{row}</NotebookRowMenu>}
        onMove={(item, _from, to) => void restructure({ op: "move_topic", topic: item.id, to_subject: to.id })}
        root={{ label: "All topics", href: topicHref(), active: !active }}
      />
    </ExplorerPanel>
  );
}
