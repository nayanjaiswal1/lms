import { buildAgentSetupDoc, sanitizeBrandName } from "@/lib/settings/mcp-setup-prompt";
import { getConnectorUrl, isLocalConnectorUrl } from "@/lib/server/mcp-connector";

// Public, cookie-less (listed in proxy.ts PUBLIC_EXACT_PATHS): the instructions an
// AI coding tool fetches when the user pastes the one-line prompt from
// Settings -> Integrations. Holds only the public connector URL, no user data.
export function GET(request: Request) {
  const connectorUrl = getConnectorUrl();
  const brandName = sanitizeBrandName(new URL(request.url).searchParams.get("name"));
  return new Response(buildAgentSetupDoc(connectorUrl, isLocalConnectorUrl(connectorUrl), brandName), {
    // text/plain, not text/markdown: ChatGPT's page reader rejects text/markdown.
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
}
