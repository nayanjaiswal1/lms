"use client";

import { useState, useTransition } from "react";
import { Copy } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import type { ScimConfig } from "@/lib/orgs/types";
import {
  issueScimTokenAction,
  revokeScimTokenAction,
} from "@/app/(app)/org/settings/authentication/scim-actions";

interface ScimCardProps {
  config: ScimConfig;
}

type Confirm = "rotate" | "revoke" | null;

async function copy(text: string, what: string) {
  try {
    await navigator.clipboard.writeText(text);
    toast.success(`${what} copied.`);
  } catch {
    toast.error("Couldn't copy. Select the text and copy it manually.");
  }
}

function CopyRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="space-y-1">
      <p className="text-sm font-medium">{label}</p>
      <div className="flex items-center gap-2">
        <code className="min-w-0 flex-1 break-all rounded-md border bg-muted px-3 py-2 text-sm">{value}</code>
        <Button aria-label={`Copy ${label}`} className="touch-target" size="icon" type="button" variant="outline" onClick={() => copy(value, label)}>
          <Copy aria-hidden className="h-4 w-4" />
        </Button>
      </div>
    </div>
  );
}

export function ScimCard({ config }: ScimCardProps) {
  // The secret exists only in the response that created it, so it lives in state, never in props.
  const [secret, setSecret] = useState<string | null>(null);
  const [confirm, setConfirm] = useState<Confirm>(null);
  const [pending, start] = useTransition();
  const token = config.token;

  const issue = () =>
    start(async () => {
      const res = await issueScimTokenAction();
      setConfirm(null);
      if (!res.ok || !res.data?.secret) {
        toast.error(res.error ?? "Failed to create the SCIM token.");
        return;
      }
      setSecret(res.data.secret);
    });

  const revoke = () =>
    start(async () => {
      const res = await revokeScimTokenAction();
      setConfirm(null);
      if (!res.ok) {
        toast.error(res.error ?? "Failed to revoke the SCIM token.");
        return;
      }
      setSecret(null);
      toast.success("SCIM token revoked. Your identity provider can no longer sync.");
    });

  return (
    <div className="form-stack">
      <CopyRow label="SCIM base URL" value={config.base_url} />
      {secret && (
        <div className="space-y-2">
          <CopyRow label="Bearer token" value={secret} />
          <p className="text-sm text-muted-foreground">
            Paste this into your identity provider now. It is stored hashed and won&apos;t be shown again.
          </p>
        </div>
      )}
      {token && !secret && (
        <p className="text-sm text-muted-foreground">
          Active token <code>{token.prefix}…</code> created {new Date(token.created_at).toLocaleDateString()}
          {token.last_used_at ? `, last used ${new Date(token.last_used_at).toLocaleString()}` : ", not used yet"}.
        </p>
      )}
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-end">
        {token ? (
          <>
            <Button className="touch-target" disabled={pending} type="button" variant="outline" onClick={() => setConfirm("revoke")}>
              Revoke token
            </Button>
            <Button className="touch-target" disabled={pending} type="button" onClick={() => setConfirm("rotate")}>
              Rotate token
            </Button>
          </>
        ) : (
          <Button className="touch-target" disabled={pending} type="button" onClick={issue}>
            {pending ? "Creating…" : "Create SCIM token"}
          </Button>
        )}
      </div>
      <ConfirmDialog
        confirmLabel="Rotate token"
        description="The current token stops working immediately. Update your identity provider with the new one or provisioning will fail."
        destructive
        open={confirm === "rotate"}
        pending={pending}
        title="Rotate the SCIM token?"
        onConfirm={issue}
        onOpenChange={(open) => !open && setConfirm(null)}
      />
      <ConfirmDialog
        confirmLabel="Revoke token"
        description="Your identity provider will no longer be able to provision members or groups. Existing members are not affected."
        destructive
        open={confirm === "revoke"}
        pending={pending}
        title="Revoke the SCIM token?"
        onConfirm={revoke}
        onOpenChange={(open) => !open && setConfirm(null)}
      />
    </div>
  );
}
