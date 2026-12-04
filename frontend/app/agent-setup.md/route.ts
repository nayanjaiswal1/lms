import { buildAgentSetupDoc, sanitizeBrandName } from "@/lib/settings/mcp-setup-prompt";
import { getConnectorUrl, isLocalConnectorUrl } from "@/lib/server/mcp-connector";

export function GET(request: Request) {
  const connectorUrl = getConnectorUrl();
  const brandName = sanitizeBrandName(new URL(request.url).searchParams.get("name"));
  return new Response(buildAgentSetupDoc(connectorUrl, isLocalConnectorUrl(connectorUrl), brandName), {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
