"use client";

import { ModuleToc } from "@/components/courses/module-toc";
import { groupAnchorId } from "@/components/paths/group-accordion";
import { GroupCount } from "@/components/paths/group-count";
import type { ItemGroup } from "@/lib/paths/group-items";

interface PathSidebarProps {
  /** The groups on screen, for the contents list. */
  groups: ItemGroup[];
  /** What the groups are called ("Phase", "Day", ...). */
  title: string;
}

/** The left box of a path page (lg+): the lesson table of contents, one entry per group with its count. */
export function PathSidebar({ groups, title }: PathSidebarProps) {
  const entries = groups.map((group, i) => ({ id: groupAnchorId(i), text: group.label, level: 2 as const }));
  return (
    <aside className="card-base sticky top-20 hidden max-h-[calc(100dvh-6rem)] flex-col overflow-hidden p-4 lg:flex">
      <ModuleToc
        className="min-h-0"
        entries={entries}
        renderTrailing={(id) => <GroupCount className="shrink-0 bg-muted" items={groups[entries.findIndex((e) => e.id === id)].items} />}
        title={title}
      />
    </aside>
  );
}
