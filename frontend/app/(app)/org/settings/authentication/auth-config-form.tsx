"use client";

import { useState } from "react";
import Link from "next/link";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import type { OrgAuthConfig } from "@/lib/orgs/types";
import { saveAuthConfigAction } from "@/app/(app)/org/settings/authentication/actions";
import { useGatedForm } from "@/hooks/use-gated-form";
import { SSO_PROVIDERS } from "@/lib/orgs/sso-providers";

interface AuthConfigFormProps {
  orgId: string;
  config: OrgAuthConfig;
}

export function AuthConfigForm({ orgId, config }: AuthConfigFormProps) {
  const [ssoEnabled, setSsoEnabled] = useState(config.sso_enabled);
  const [ssoProvider, setSsoProvider] = useState(config.sso_provider ?? "");

  const [state, action, isPending] = useGatedForm(saveAuthConfigAction);

  return (
    <form action={action} className="space-y-6">
      <input name="org_id" type="hidden" value={orgId} />
      <input name="sso_enabled" type="hidden" value={ssoEnabled ? "true" : "false"} />
      {ssoEnabled && ssoProvider && (
        <input name="sso_provider" type="hidden" value={ssoProvider} />
      )}

      <div className="flex items-start gap-4">
        <div className="flex-1">
          <Label className="text-sm font-medium text-foreground" htmlFor="sso-toggle">
            Single Sign-On (SSO)
          </Label>
          <p className="text-xs text-muted-foreground mt-0.5">
            Allow members to sign in using your identity provider.
          </p>
        </div>
        <Button aria-checked={ssoEnabled}
          aria-label="Toggle Single Sign-On"
          className={[
            "relative inline-flex h-5 w-9 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-[--duration-normal] flex-shrink-0 mt-0.5",
            ssoEnabled ? "bg-primary" : "bg-muted",
          ].join(" ")}
          id="sso-toggle"
          role="switch"
          type="button"
          variant="unstyled"
          onClick={() => setSsoEnabled((v) => !v)}
        >
          <span
            className={[
              "pointer-events-none inline-block h-4 w-4 rounded-full bg-background shadow-card transition-transform duration-[--duration-normal]",
              ssoEnabled ? "translate-x-4" : "translate-x-0",
            ].join(" ")}
          />
        </Button>
      </div>

      {ssoEnabled && (
        <div className="space-y-1.5 pl-0">
          <Label htmlFor="sso-provider">SSO Provider</Label>
          <Select
            required
            defaultValue={ssoProvider || undefined}
            onValueChange={setSsoProvider}
          >
            <SelectTrigger aria-label="Select SSO provider" className="w-full sm:w-64" id="sso-provider">
              <SelectValue placeholder="Select provider" />
            </SelectTrigger>
            <SelectContent>
              {SSO_PROVIDERS.map((p) => (
                <SelectItem disabled={p.available === false} key={p.value} value={p.value}>
                  {p.label}
                  {p.available === false && " — not available yet"}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {ssoProvider === "saml" && (
            <p className="text-xs text-destructive" role="alert">
              SAML 2.0 sign-in is not available yet. Choose another provider to save.
            </p>
          )}
        </div>
      )}

      {config.allowed_domains.length > 0 && (
        <div className="space-y-1.5">
          <Label>Allowed Domains</Label>
          <p className="text-xs text-muted-foreground">
            Managed from the{" "}
            <Link
              className="text-primary underline-offset-2 hover:underline"
              href="/org/settings/domains"
            >
              Domains
            </Link>{" "}
            settings page.
          </p>
          <div className="flex flex-wrap gap-1.5 mt-1">
            {config.allowed_domains.map((d) => (
              <span
                className="inline-flex items-center rounded-md bg-muted px-2 py-0.5 text-xs font-mono text-foreground border border-border"
                key={d}
              >
                {d}
              </span>
            ))}
          </div>
        </div>
      )}

      {state.outcome === "error" && (
        <p className="text-sm text-destructive" role="alert">{state.error}</p>
      )}

      <Button disabled={isPending || (ssoEnabled && ssoProvider === "saml")} type="submit">
        {isPending ? "Saving…" : "Save Changes"}
      </Button>
    </form>
  );
}
