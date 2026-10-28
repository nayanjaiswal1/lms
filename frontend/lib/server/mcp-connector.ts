// MCP_PUBLIC_URL overrides BACKEND_URL for the connector URL: useful when the
// backend itself is on localhost but reachable externally (e.g. by Claude or
// ChatGPT's cloud infra) only via a tunnel.
export function getConnectorUrl(): string {
  return `${process.env.MCP_PUBLIC_URL ?? process.env.BACKEND_URL}/mcp`;
}

// Only a loopback connector URL needs the "cloud clients can't reach this"
// caveat; a real deploy's URL is already publicly reachable.
export function isLocalConnectorUrl(url: string): boolean {
  return /^https?:\/\/(localhost|127\.0\.0\.1)(:|\/|$)/.test(url);
}
