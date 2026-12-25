"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { WEBHOOK_EVENT_LABEL, type WebhookDelivery } from "@/lib/orgs/webhooks";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadDeliveriesAction, replayDeliveryAction } from "@/app/(app)/org/settings/webhooks/actions";

const STATUS = {
  pending: { label: "Waiting", variant: "secondary" },
  succeeded: { label: "Delivered", variant: "default" },
  failed: { label: "Failed", variant: "destructive" },
} as const;

function DeliveryRow({ delivery: d }: { delivery: WebhookDelivery }) {
  const [pending, start] = useTransition();
  const replay = () =>
    start(async () => {
      const res = await replayDeliveryAction(d.id);
      if (res.ok) toast.success("Queued again. It is sent within a minute.");
      else toast.error(res.error ?? "Could not resend.");
    });

  return (
    <li className="card-base space-y-2 p-4">
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant={STATUS[d.status].variant}>{STATUS[d.status].label}</Badge>
        <span className="text-sm font-medium">{WEBHOOK_EVENT_LABEL[d.event_type] ?? d.event_type}</span>
        <span className="text-sm text-muted-foreground">{formatDateTime(d.created_at)}</span>
        {d.status !== "pending" && (
          <Button className="ms-auto" disabled={pending} size="sm" type="button" variant="outline" onClick={replay}>
            {pending ? "Queueing…" : "Send again"}
          </Button>
        )}
      </div>
      <p className="text-sm text-muted-foreground">
        {d.attempts} {d.attempts === 1 ? "attempt" : "attempts"}
        {d.last_error ? `. Last error: ${d.last_error}` : ""}
        {d.next_attempt_at ? `. Next try ${formatDateTime(d.next_attempt_at)}` : ""}
      </p>
      <details>
        <summary className="cursor-pointer text-sm">Payload</summary>
        <pre className="mt-2 overflow-x-auto rounded-md bg-muted p-3 text-xs">{JSON.stringify(d.payload, null, 2)}</pre>
      </details>
    </li>
  );
}

export function DeliveryLog({ endpointId, page }: { endpointId: string; page: Page<WebhookDelivery> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadDeliveriesAction.bind(null, endpointId));
  if (items.length === 0) return <p className="text-sm text-muted-foreground">Nothing has been sent yet.</p>;
  return (
    <>
      <ul className="space-y-3">
        {items.map((d) => (
          <DeliveryRow delivery={d} key={d.id} />
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
