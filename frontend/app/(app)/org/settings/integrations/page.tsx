import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { apiGet } from "@/lib/server/api";
import { OrgChangeRequests } from "@/components/change-requests/org-change-requests";
import { GitlabInstallationManager, type GitlabInstallationStatus, type GitlabOrgConfig } from "@/components/settings/gitlab-installation-manager";
import { MeetingProvidersCard } from "@/components/settings/meeting-providers-card";
import type { MeetingProvider } from "@/lib/meetings";
import { getOrgAIConnectorConfig } from "@/lib/orgs/server";
import { AIConnectorToggleForm } from "@/app/(app)/org/settings/integrations/ai-connector-toggle-form";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { getCurrentOrgId } from "@/lib/server/claims";

export const metadata: Metadata = {
  title: "Integrations · Organization settings",
};

async function fetchGitlabOrgConfig(): Promise<GitlabOrgConfig> {
  try {
    return await apiGet<GitlabOrgConfig>("/api/gitlab/org-config");
  } catch {
    return { allow_project_override: true };
  }
}

async function fetchMeetingProviders(): Promise<MeetingProvider[] | null> {
  try {
    return (await apiGet<{ providers: MeetingProvider[] }>("/api/org/meeting-providers")).providers;
  } catch {
    return null;
  }
}

interface Props {
  searchParams: Promise<{ meetings?: string | string[] }>;
}

export default async function OrgIntegrationsPage({ searchParams }: Props) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_SECURITY)) {
    permissionDenied();
  }

  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const [{ meetings }, meetingProviders, installations, orgConfig, aiConnectorConfig] = await Promise.all([
    searchParams,
    fetchMeetingProviders(),
    apiGet<GitlabInstallationStatus[]>("/api/gitlab/installations"),
    fetchGitlabOrgConfig(),
    getOrgAIConnectorConfig(orgId),
  ]);

  return (
    <div className="space-y-6">
      <OrgChangeRequests kinds={["ai_connector_config"]} orgId={orgId} />
      <div className="card-base">
        <h2 className="subsection-title text-foreground mb-4">AI Connector</h2>
        <AIConnectorToggleForm config={aiConnectorConfig} orgId={orgId} />
      </div>
      <MeetingProvidersCard providers={meetingProviders} result={typeof meetings === "string" ? meetings : undefined} />
      <GitlabInstallationManager installations={installations} orgConfig={orgConfig} />
    </div>
  );
}
