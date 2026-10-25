"use client";

import { groupAnchorId } from "@/components/paths/group-accordion";
import type { ItemGroup } from "@/lib/paths/group-items";
import { GroupIcon } from "@/lib/paths/icons";

interface PathSidebarProps {
  /** The groups on screen, for the Categories list. */
  groups: ItemGroup[];
}

/** The left box of a path page (lg+): a jump list of the groups with their counts. */
export function PathSidebar({ groups }: PathSidebarProps) {
  return (
    <aside aria-label="Categories" className="card-base sticky top-20 hidden p-4 lg:block">
      {groups.length > 0 && (
        <nav aria-label="Categories">
          <h2 className="section-title mb-2 text-base">Categories</h2>
          <ul className="flex flex-col gap-0.5">
            {groups.map((group, i) => (
              <li key={group.label}>
                <a
                  className="flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-sm text-foreground hover:bg-muted"
                  href={`#${groupAnchorId(i)}`}
                >
                  <span className="flex min-w-0 items-center gap-2">
                    <GroupIcon className="h-4 w-4 shrink-0 text-muted-foreground" name={group.icon} />
                    <span className="truncate">{group.label}</span>
                  </span>
                  <span className="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums text-muted-foreground">
                    {group.items.length}
                  </span>
                </a>
              </li>
            ))}
          </ul>
        </nav>
      )}
    </aside>
  );
}
