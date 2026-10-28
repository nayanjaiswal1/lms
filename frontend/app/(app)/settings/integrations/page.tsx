import { apiGet } from "@/lib/server/api";
import { getConnectorUrl } from "@/lib/server/mcp-connector";
import { AccessGate } from "@/components/shared/access-gate";
import { FEATURES } from "@/lib/features";
import { McpConnectionsManager, type McpConnection } from "@/components/settings/mcp-connections-manager";
import { GitlabConnectionManager, type GitlabConnectionStatus } from "@/components/settings/gitlab-connection-manager";
import type { GitlabInstallationStatus } from "@/components/settings/gitlab-installation-manager";
import { LeetcodeSyncCard } from "@/components/settings/leetcode-sync-card";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getMyPermissions } from "@/lib/server/permissions";
import type { LeetcodeAccount } from "@/lib/validation/leetcode";

// GET /api/gitlab/status's real response shape (backend gitlab.StatusView) —
// always 200, an empty installations array and Connected:false on connection
// when nothing is set up yet.
interface GitlabStatusResponse {
  installations: GitlabInstallationStatus[];
  connection: GitlabConnectionStatus;
}

export default async function SettingsIntegrationsPage() {
  // The LeetCode card writes path progress, so it needs content.paths like the backend route.
  const canTrackPaths = (await getMyPermissions()).includes(PERMISSIONS.CONTENT.PATHS);
  const [connections, gitlabStatus, leetcode] = await Promise.all([
    apiGet<McpConnection[] | null>("/api/mcp-connections").then((c) => c ?? []),
    apiGet<GitlabStatusResponse>("/api/gitlab/status"),
    canTrackPaths ? apiGet<{ account: LeetcodeAccount | null }>("/api/leetcode") : null,
  ]);
  const connectorUrl = getConnectorUrl();

  return (
    <div className="space-y-6">
      <AccessGate feature={FEATURES.AI_CONNECTOR} mode="hide">
        <McpConnectionsManager
          connections={connections}
          connectorUrl={connectorUrl}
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
