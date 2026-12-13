import type { Metadata } from "next";
import { redirect, notFound } from "next/navigation";
import { Shield, ShieldCheck, Users } from "lucide-react";
import { getOrgAuthConfig, getOrgSecurityPolicy, getScimConfig } from "@/lib/orgs/server";
import { SecurityPolicyForm } from "@/app/(app)/org/settings/authentication/security-policy-form";
import { OrgChangeRequests } from "@/components/change-requests/org-change-requests";
import { ScimCard } from "@/app/(app)/org/settings/authentication/scim-card";
import { AuthConfigForm } from "@/app/(app)/org/settings/authentication/auth-config-form";
import { SectionHeader } from "@nayanjaiswal1/kit/ui/section-header";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { getCurrentOrgId } from "@/lib/server/claims";

export const metadata: Metadata = {
  title: "Authentication · Organisation Settings",
};


export default async function AuthenticationPage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) {
    notFound();
  }

  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const [config, policy, scim] = await Promise.all([
    getOrgAuthConfig(orgId),
    getOrgSecurityPolicy(orgId),
    getScimConfig(),
  ]);

  return (
    <div className="space-y-6">
      <OrgChangeRequests kinds={["auth_config"]} orgId={orgId} />
      <div className="card-base p-6">
        <SectionHeader
          description="Configure how your organisation members sign in."
          icon={Shield}
          title="Authentication"
        />

        <AuthConfigForm config={config} orgId={orgId} />
      </div>

      <div className="card-base p-6">
        <SectionHeader
          description="Require MFA, limit how long sessions last and restrict sign-in to your networks. Changes apply immediately and are recorded in the audit log."
          icon={ShieldCheck}
          title="Security policies"
        />
        <SecurityPolicyForm orgId={orgId} policy={policy} />
      </div>

      <div className="card-base p-6">
        <SectionHeader
          description="Let your identity provider (Okta, Microsoft Entra ID) create, update and suspend members and groups automatically. Deprovisioned members are suspended, never deleted."
          icon={Users}
          title="SCIM provisioning"
        />
        <ScimCard config={scim} />
      </div>

      <div className="rounded-lg border border-border bg-muted p-4">
        <p className="text-sm font-medium text-foreground mb-1">About SSO setup</p>
        <p className="text-sm text-muted-foreground">
          After enabling SSO, contact support to complete the identity provider configuration.
          Members will be prompted to sign in through your chosen provider on their next login.
        </p>
      </div>
    </div>
  );
}
