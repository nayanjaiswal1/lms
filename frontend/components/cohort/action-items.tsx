import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ActionButton } from "@/components/cohort/action-button";
import { setActionItemStatusAction } from "@/lib/cohort/actions";
import type { ActionItem } from "@/lib/cohort/types";
import ROUTES from "@/lib/routes";
import { formatDate } from "@/lib/tickets/format";
import { cn } from "@/lib/utils";

interface ActionItemsProps {
  items: ActionItem[];
  viewerId: string | undefined;
  viewerIsMentor: boolean;
  linkToSession?: boolean;
}

export function ActionItems({ items, viewerId, viewerIsMentor, linkToSession = false }: ActionItemsProps) {
  return (
    <ul className="divide-y divide-border rounded-lg border border-border">
      {items.map((i) => (
        <li className="flex flex-wrap items-center justify-between gap-3 p-3" key={i.id}>
          <div className="min-w-0">
            <p className={cn("break-words text-sm", i.status !== "open" && "text-muted-foreground line-through")}>{i.description}</p>
            <p className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              {linkToSession ? <Link className="underline" href={ROUTES.session(i.session_id)}>{i.session_title}</Link> : i.owner_name}
              {i.due_on && <span>due {formatDate(i.due_on)}</span>}
              {i.overdue && <Badge variant="destructive">Overdue</Badge>}
              {i.carried && <Badge variant="outline">From {i.session_title}</Badge>}
            </p>
          </div>
          {(viewerIsMentor || i.owner_id === viewerId) && (
            <div className="flex gap-2">
              <ActionButton run={setActionItemStatusAction.bind(null, i.id, i.status === "open" ? "done" : "open")} size="sm" variant="outline">
                {i.status === "open" ? "Done" : "Reopen"}
              </ActionButton>
              {i.status === "open" && <ActionButton run={setActionItemStatusAction.bind(null, i.id, "dropped")} size="sm" variant="ghost">Drop</ActionButton>}
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}
