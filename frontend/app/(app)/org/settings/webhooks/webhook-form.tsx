"use client";

import { formString } from "@nayanjaiswal1/kit/lib/form-data";
import { useActionState } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Checkbox } from "@nayanjaiswal1/kit/ui/checkbox";
import { CopyButton } from "@nayanjaiswal1/kit/ui/copy-button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import type { ActionResult } from "@/lib/server/api";
import { WEBHOOK_EVENT_LABEL, type WebhookEndpoint } from "@/lib/orgs/webhooks";
import { saveWebhookAction } from "@/app/(app)/org/settings/webhooks/actions";

interface WebhookFormProps {
  endpoint: WebhookEndpoint | null;
  events: string[];
}

export function SigningSecret({ secret }: { secret: string }) {
  return (
    <div className="space-y-2 rounded-md border border-border bg-muted p-3">
      <p className="text-sm font-medium">Signing secret</p>
      <div className="flex flex-wrap items-center gap-2">
        <code className="min-w-0 flex-1 break-all text-sm">{secret}</code>
        <CopyButton value={secret} />
      </div>
      <p className="text-sm text-muted-foreground">Save it now. It is not shown again.</p>
    </div>
  );
}

export function WebhookForm({ endpoint, events }: WebhookFormProps) {
  const id = endpoint?.id ?? "new";
  const [state, save, pending] = useActionState(
    async (_: ActionResult<WebhookEndpoint> | null, form: FormData) => {
      const res = await saveWebhookAction(endpoint?.id ?? null, {
        url: formString(form, "url"),
        description: formString(form, "description"),
        events: form.getAll("events").map(String),
        active: endpoint ? form.get("active") === "on" : true,
      });
      if (res.ok) toast.success(endpoint ? "Webhook saved." : "Webhook added.");
      return res;
    },
    null,
  );

  return (
    <form action={save} className="form-stack" onReset={(e) => state?.error && e.preventDefault()}>
      <div className="space-y-1.5">
        <Label htmlFor={`url-${id}`}>Endpoint address</Label>
        <Input required defaultValue={endpoint?.url} id={`url-${id}`} maxLength={500} name="url" pattern="https://.+" placeholder="https://" type="url" />
      </div>
      <div className="space-y-1.5">
        <Label htmlFor={`description-${id}`}>Description (optional)</Label>
        <Input defaultValue={endpoint?.description} id={`description-${id}`} maxLength={200} name="description" />
      </div>
      <fieldset className="space-y-2">
        <legend className="text-sm font-medium">Events</legend>
        {events.map((e) => (
          <div className="flex items-center gap-2" key={e}>
            <Checkbox defaultChecked={endpoint ? endpoint.events.includes(e) : true} id={`${id}-${e}`} name="events" value={e} />
            <Label className="font-normal" htmlFor={`${id}-${e}`}>{WEBHOOK_EVENT_LABEL[e] ?? e}</Label>
          </div>
        ))}
      </fieldset>
      {endpoint && (
        <div className="flex items-center gap-2">
          <Checkbox defaultChecked={endpoint.active} id={`active-${id}`} name="active" />
          <Label className="font-normal" htmlFor={`active-${id}`}>Send events to this address</Label>
        </div>
      )}
      {state?.error && <p className="text-sm text-destructive" role="alert">{state.error}</p>}
      {state?.data?.secret && <SigningSecret secret={state.data.secret} />}
      <Button className="self-start" disabled={pending} type="submit">
        {pending ? "Saving…" : endpoint ? "Save webhook" : "Add webhook"}
      </Button>
    </form>
  );
}
