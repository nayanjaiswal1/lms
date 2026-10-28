import { buildAgentSetupDoc } from "@/lib/settings/mcp-setup-prompt";
import { getConnectorUrl, isLocalConnectorUrl } from "@/lib/server/mcp-connector";

// Public, cookie-less (listed in proxy.ts PUBLIC_EXACT_PATHS): the instructions an
// AI coding tool fetches when the user pastes the one-line prompt from
// Settings -> Integrations. Holds only the public connector URL, no user data.
export function GET() {
  return new Response(buildAgentSetupDoc(getConnectorUrl(), isLocalConnectorUrl(getConnectorUrl())), {
    headers: { "Content-Type": "text/markdown; charset=utf-8" },
  });
}
