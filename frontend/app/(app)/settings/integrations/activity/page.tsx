import type { Metadata } from "next";
import { apiGet } from "@/lib/server/api";
import { McpActionLog, type McpActionLogEntry } from "@/components/settings/mcp-action-log";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { entriesToPage } from "@nayanjaiswal1/kit/lib/pagination";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Activity Log · AI Connector",
};

export default async function IntegrationsActivityPage() {
  const page = entriesToPage(await apiGet<{ entries?: McpActionLogEntry[]; next_cursor?: string }>("/api/mcp-action-log"));

  return (
    <div className="space-y-6">
      <Breadcrumb items={[{ label: "Integrations", href: ROUTES.SETTINGS_INTEGRATIONS }, { label: "Activity" }]} />
      <McpActionLog page={page} />
    </div>
  );
}
