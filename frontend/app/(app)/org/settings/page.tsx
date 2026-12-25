import type { Metadata } from "next";
import { redirect, notFound } from "next/navigation";
import Link from "next/link";
import { Building2, Users, Globe, Shield } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { Org } from "@/lib/orgs/types";
import { OrgTypeCard } from "@/app/(app)/org/settings/org-type-card";
import { getPlacementSettings } from "@/lib/adaptive/server";
import { PlacementSettingsForm } from "@/app/(app)/org/settings/placement-settings-form";
import { OrgBrandingCard } from "@/app/(app)/org/settings/org-branding-card";
import { apiGet } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { OrgChangeRequests } from "@/components/change-requests/org-change-requests";

export const metadata: Metadata = {
  title: "Overview · Organization Settings",
};



async function fetchOrg(orgId: string): Promise<Org | null> {
  try {
    return await apiGet<Org>(`/api/orgs/${orgId}`);
  } catch {
    return null;
  }
}

function statusVariant(status: string): "default" | "secondary" | "destructive" | "outline" {
  switch (status) {
    case "active": return "default";
    case "onboarding": return "secondary";
    case "suspended": return "destructive";
    default: return "outline";
  }
}

function statusLabel(status: string): string {
  switch (status) {
    case "pending_verification": return "Pending Verification";
    case "onboarding": return "Setting Up";
    case "active": return "Active";
    case "suspended": return "Suspended";
    case "archived": return "Archived";
    default: return status;
  }
}

export default async function OrgSettingsPage() {
  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) {
    notFound();
  }

  const [org, placement] = await Promise.all([fetchOrg(orgId), getPlacementSettings().catch(() => null)]);
  if (!org) notFound();
  const canManageSecurity = myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY);

  const seatPct =
    org.seat_limit !== null && org.seat_limit > 0
      ? Math.min(100, Math.round((org.active_member_count / org.seat_limit) * 100))
      : null;

  return (
    <div className="space-y-6">
      {canManageSecurity && <OrgChangeRequests kinds={["org_activate"]} orgId={orgId} />}
      <div className="card-base p-6">
        <div className="flex items-start gap-4">
          <div className="h-14 w-14 rounded-lg bg-muted flex items-center justify-center flex-shrink-0">
            {org.logo_url ? (
              /* eslint-disable-next-line @next/next/no-img-element */
              <img
                alt={`${org.name} logo`}
                className="h-14 w-14 rounded-lg object-cover"
                src={org.logo_url}
              />
            ) : (
              <Building2 aria-hidden className="h-7 w-7 text-muted-foreground" />
            )}
          </div>
          <div className="flex-1 min-w-0">
            <div className="flex flex-wrap items-center gap-2 mb-1">
              <h2 className="text-xl font-semibold text-foreground truncate">
                {org.name}
              </h2>
              <Badge variant={statusVariant(org.status)}>
                {statusLabel(org.status)}
              </Badge>
            </div>
            <p className="text-sm text-muted-foreground mb-1">
              Slug: <span className="font-mono text-foreground">{org.slug}</span>
            </p>
            {org.description && (
              <p className="text-sm text-muted-foreground mt-2">{org.description}</p>
            )}
          </div>
        </div>

        <div className="mt-6 border-t border-border pt-5">
          <div className="flex-between mb-2">
            <span className="text-sm font-medium text-foreground">Members</span>
            <span className="text-sm text-muted-foreground">
              {org.active_member_count}
              {org.seat_limit !== null ? ` / ${org.seat_limit} seats` : " active"}
            </span>
          </div>
          {seatPct !== null && (
            /* eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- styled track+fill (.progress-track) driven by a CSS var; a native <progress> can't express that fill */
            <div aria-valuemax={100} aria-valuemin={0} aria-valuenow={seatPct} className="progress-track" role="progressbar">
              { }
              <div className="progress-fill" style={{ "--progress": `${seatPct}%` } as React.CSSProperties} />
            </div>
          )}
        </div>

        {org.status === "onboarding" && canManageSecurity && (
          <div className="mt-5 p-4 rounded-lg bg-muted border border-border">
            <p className="text-sm text-muted-foreground mb-3">
              Your organization setup is almost complete. Activate to make it live for your members.
            </p>
            <Button asChild size="sm">
              <Link href={ROUTES.orgSetup(org.id)}>Complete Setup</Link>
            </Button>
          </div>
        )}
      </div>

      <OrgBrandingCard logoUrl={org.logo_url} orgId={org.id} orgName={org.name} />
      <OrgTypeCard orgId={org.id} orgType={org.org_type} />
      {placement && (
        <div className="card-base flex flex-col gap-4 p-6">
          <div>
            <h2 className="font-medium">Placement tests</h2>
            <p className="text-sm text-muted-foreground">Scores that decide a learner&apos;s level on a path, and how long they wait before a retake.</p>
          </div>
          <PlacementSettingsForm initial={placement} />
        </div>
      )}

      <div className="grid-responsive-2 gap-4">
        <Link
          className="card-interactive p-5 flex items-center gap-4"
          href={ROUTES.USERS}
        >
          <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center flex-shrink-0">
            <Users aria-hidden className="h-5 w-5 text-primary" />
          </div>
          <div>
            <p className="font-medium text-foreground">Users</p>
            <p className="text-sm text-muted-foreground">Manage team access and roles</p>
          </div>
        </Link>

        {canManageSecurity && (
          <>
            <Link
              className="card-interactive p-5 flex items-center gap-4"
              href={ROUTES.ORG_SETTINGS_DOMAINS}
            >
              <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center flex-shrink-0">
                <Globe aria-hidden className="h-5 w-5 text-primary" />
              </div>
              <div>
                <p className="font-medium text-foreground">Domains</p>
                <p className="text-sm text-muted-foreground">Configure verified domains</p>
              </div>
            </Link>

            <Link
              className="card-interactive p-5 flex items-center gap-4"
              href={ROUTES.ORG_SETTINGS_AUTH}
            >
              <div className="h-10 w-10 rounded-lg bg-primary/10 flex items-center justify-center flex-shrink-0">
                <Shield aria-hidden className="h-5 w-5 text-primary" />
              </div>
              <div>
                <p className="font-medium text-foreground">Authentication</p>
                <p className="text-sm text-muted-foreground">SSO and login policies</p>
              </div>
            </Link>
          </>
        )}
      </div>
    </div>
  );
}
