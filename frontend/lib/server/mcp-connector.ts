export function getConnectorUrl(): string {
  return `${process.env.MCP_PUBLIC_URL ?? process.env.BACKEND_URL}/mcp`;
}

export function isLocalConnectorUrl(url: string): boolean {
  return /^https?:\/\/(localhost|127\.0\.0\.1)(:|\/|$)/.test(url);
}
