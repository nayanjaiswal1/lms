"use client";

import { formatDateTime } from "@/lib/tickets/format";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { apiFetchLoader, useInfinitePage } from "@/lib/use-infinite-page";
import type { ItemEvent, Page } from "@/lib/workspace/types";

interface EventsTimelineProps {
  workspaceId: string;
  itemId: string;
  initialPage: Page<ItemEvent>;
}

const SOURCE_LABEL: Record<ItemEvent["source"], string> = { user: "", gitlab: "GitLab", system: "System" };

function describe(e: ItemEvent): string {
  if (e.kind === "create") return "created this item";
  if (e.kind === "field" && e.field) return `changed ${e.field} from "${e.from_value ?? "—"}" to "${e.to_value ?? "—"}"`;
  if (e.kind === "status") return `moved status from "${e.from_value ?? "—"}" to "${e.to_value ?? "—"}"`;
  if (e.kind === "assign") return `assigned ${e.to_value ?? ""}`;
  if (e.kind === "unassign") return `unassigned ${e.from_value ?? ""}`;
  if (e.kind === "link") return `linked ${e.to_value ?? ""}`;
  if (e.kind === "unlink") return `removed link ${e.from_value ?? ""}`;
  if (e.kind === "archive") return "archived this item";
  if (e.kind === "parent") return `moved under ${e.to_value ?? ""}`;
  if (e.kind === "severity") return `changed severity from "${e.from_value ?? "—"}" to "${e.to_value ?? "—"}"`;
  return e.kind.replace(/_/g, " ");
}

export function EventsTimeline({ workspaceId, itemId, initialPage }: EventsTimelineProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(initialPage, apiFetchLoader((cursor) =>
    `/workspaces/${workspaceId}/items/${itemId}/events?${new URLSearchParams({ cursor, limit: "20" }).toString()}`));

  if (items.length === 0) return <p className="text-sm text-muted-foreground">No activity yet.</p>;

  return (
    <div className="flex flex-col gap-4">
      <ul className="flex flex-col gap-3">
        {items.map((e) => (
          <li className="flex flex-col gap-0.5 border-b border-border pb-3 text-sm last:border-0" key={e.id}>
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="font-medium">{e.actor_name || "Someone"}</span>
              <span className="text-muted-foreground">{describe(e)}</span>
              {SOURCE_LABEL[e.source] && <Badge variant="outline">{SOURCE_LABEL[e.source]}</Badge>}
            </div>
            {e.reason && <p className="text-xs text-muted-foreground">Reason: {e.reason}</p>}
            <p className="text-xs text-muted-foreground">{formatDateTime(e.created_at)}</p>
          </li>
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </div>
  );
}
