"use client";

import { Fragment, useState, type ReactNode } from "react";
import { useRevealRow } from "@/hooks/use-reveal-row";
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from "@/components/ui/accordion";
import { useGroupExpandSignal } from "@/components/paths/group-expand-context";
import { GroupCount } from "@/components/paths/group-count";
import type { PathItem } from "@/lib/server/paths";
import type { ItemGroup } from "@/lib/paths/group-items";
import { GroupIcon } from "@/lib/paths/icons";
import { cn } from "@/lib/utils";

interface GroupAccordionProps {
  groups: ItemGroup[];
  /** Renders one group's items (list rows in the list view, a grid in the table view). */
  children: (items: PathItem[], group: ItemGroup) => ReactNode;
  /** Labels of the groups that start open; every group when omitted. */
  defaultOpen?: string[];
  /** Put the done / total count at the right end of the header, before the chevron, instead of beside the title. */
  countAtEnd?: boolean;
}

/** The id of a group's card, so a sidebar can scroll to it. */
export const groupAnchorId = (index: number) => `group-${index}`;

export function GroupAccordion({ groups, children, defaultOpen, countAtEnd = false }: GroupAccordionProps) {
  const allLabels = groups.map((g) => g.label);
  const [openGroups, setOpenGroups] = useState<string[]>(defaultOpen ?? allLabels);

  // Expand all / Collapse all live in the path toolbar now, not here.
  // Reacting to the shared signal by comparing against the last-handled id
  // during render (rather than in a useEffect) is React's documented
  // effect-free pattern for "adjusting state when an external value changes".
  const { signal } = useGroupExpandSignal();
  const [handledSignalId, setHandledSignalId] = useState(0);
  if (signal && signal.id !== handledSignalId) {
    setHandledSignalId(signal.id);
    setOpenGroups(signal.type === "expand" ? allLabels : []);
  }

  useRevealRow(groups, (label) => setOpenGroups((open) => (open.includes(label) ? open : [...open, label])));

  return (
    <Accordion className="flex flex-col gap-4" type="multiple" value={openGroups} onValueChange={setOpenGroups}>
      {groups.map((group, i) => (
        <Fragment key={group.label}>
          {group.eyebrow && (
            <p className="divider-label -mb-1 mt-2 text-sm font-semibold text-muted-foreground">{group.eyebrow}</p>
          )}
          <AccordionItem
            className="card-base scroll-mt-24 overflow-hidden rounded-lg border-b-0 p-0"
            id={groupAnchorId(i)}
            value={group.label}
          >
            <AccordionTrigger headingLevel={2} className="bg-muted px-4 py-3 text-sm normal-case tracking-normal text-foreground">
              <span className="flex min-w-0 flex-1 items-center gap-2">
                <GroupIcon className="h-4 w-4 shrink-0 text-primary" name={group.icon} />
                <span className="font-semibold">{group.label}</span>
                <GroupCount className={cn("bg-background", countAtEnd && "ml-auto")} items={group.items} />
              </span>
            </AccordionTrigger>
            <AccordionContent className="p-0">{children(group.items, group)}</AccordionContent>
          </AccordionItem>
        </Fragment>
      ))}
    </Accordion>
  );
}
