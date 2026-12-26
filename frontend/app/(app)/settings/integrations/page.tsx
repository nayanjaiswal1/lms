import { apiGet } from "@/lib/server/api";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { McpConnectionsManager, type McpConnection } from "@/components/settings/mcp-connections-manager";
import { GitlabConnectionManager, type GitlabConnectionStatus } from "@/components/settings/gitlab-connection-manager";
import type { GitlabInstallationStatus } from "@/components/settings/gitlab-installation-manager";
import { LeetcodeSyncCard } from "@/components/settings/leetcode-sync-card";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import type { LeetcodeAccount } from "@/lib/validation/leetcode";

interface GitlabStatusResponse {
  installations: GitlabInstallationStatus[];
  connection: GitlabConnectionStatus;
}

export const metadata = { title: "Integrations" };

export default async function SettingsIntegrationsPage() {
  const canTrackPaths = (await getMyPermissions()).includes(PERMISSIONS.CONTENT.PATHS);
  const [connections, gitlabStatus, leetcode] = await Promise.all([
    apiGet<McpConnection[] | null>("/api/mcp-connections").then((c) => c ?? []),
    apiGet<GitlabStatusResponse>("/api/gitlab/status"),
    canTrackPaths ? apiGet<{ account: LeetcodeAccount | null }>("/api/leetcode") : null,
  ]);
  return (
    <div className="space-y-6">
      <AccessGate feature={FEATURES.AI_CONNECTOR} mode="hide">
        <McpConnectionsManager
          connections={connections}
        />
      </AccessGate>
      {leetcode && (
        <AccessGate feature={FEATURES.PATH_TRACKER} mode="hide">
          <LeetcodeSyncCard account={leetcode.account} />
        </AccessGate>
      )}
      <GitlabConnectionManager
        connection={gitlabStatus.connection}
        installationConnected={gitlabStatus.installations.length > 0}
      />
    </div>
  );
}
