"use client";

import { useState, useTransition } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { WebhookEndpoint } from "@/lib/orgs/webhooks";
import {
  deleteWebhookAction,
  rotateWebhookSecretAction,
  testWebhookAction,
} from "@/app/(app)/org/settings/webhooks/actions";
import { SigningSecret, WebhookForm } from "@/app/(app)/org/settings/webhooks/webhook-form";

interface WebhookCardProps {
  endpoint: WebhookEndpoint;
  events: string[];
}

interface CardState {
  confirm: "rotate" | "delete" | null;
  secret: string | null;
}

export function WebhookCard({ endpoint, events }: WebhookCardProps) {
  const [{ confirm, secret }, setState] = useState<CardState>({ confirm: null, secret: null });
  const [pending, start] = useTransition();
  const setConfirm = (next: CardState["confirm"]) => setState((s) => ({ ...s, confirm: next }));

  const run = (action: (id: string) => Promise<ActionResult<WebhookEndpoint> | ActionResult>, done: string) =>
    start(async () => {
      const res = await action(endpoint.id);
      setState((s) => ({ confirm: null, secret: res.data?.secret ?? s.secret }));
      if (res.ok) toast.success(done);
      else toast.error(res.error ?? "Something went wrong.");
    });

  return (
    <section aria-label={endpoint.url} className="card-base space-y-4 p-6">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="min-w-0 flex-1 break-all font-mono text-sm font-medium">{endpoint.url}</h2>
        <Badge variant={endpoint.active ? "default" : "outline"}>{endpoint.active ? "On" : "Off"}</Badge>
      </div>
      {endpoint.description && <p className="text-sm text-muted-foreground">{endpoint.description}</p>}
      {secret && <SigningSecret secret={secret} />}
      <div className="flex flex-wrap gap-2">
        <Button asChild size="sm" variant="outline">
          <Link href={ROUTES.orgSettingsWebhook(endpoint.id)}>Delivery log</Link>
        </Button>
        <Button disabled={pending || !endpoint.active} size="sm" type="button" variant="outline" onClick={() => run(testWebhookAction, "Test event queued. It is sent within a minute.")}>
          Send test event
        </Button>
        <Button disabled={pending} size="sm" type="button" variant="outline" onClick={() => setConfirm("rotate")}>
          Replace secret
        </Button>
        <Button disabled={pending} size="sm" type="button" variant="outline" onClick={() => setConfirm("delete")}>
          Delete
        </Button>
      </div>
      <details>
        <summary className="cursor-pointer text-sm font-medium">Edit</summary>
        <div className="mt-4">
          <WebhookForm endpoint={endpoint} events={events} />
        </div>
      </details>
      <ConfirmDialog
        destructive
        confirmLabel={confirm === "delete" ? "Delete webhook" : "Replace secret"}
        description={
          confirm === "delete"
            ? "Events stop being sent and the delivery log is removed."
            : "The current secret stops working at once. Update your receiver with the new one."
        }
        open={confirm !== null}
        pending={pending}
        title={confirm === "delete" ? "Delete this webhook?" : "Replace the signing secret?"}
        onConfirm={() =>
          confirm === "delete" ? run(deleteWebhookAction, "Webhook deleted.") : run(rotateWebhookSecretAction, "Secret replaced.")
        }
        onOpenChange={(open) => !open && setConfirm(null)}
      />
    </section>
  );
}
