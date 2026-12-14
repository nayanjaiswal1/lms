import { env } from './env';
import { test as base } from './expected-failures';
import { McpClient } from './mcp-client';

export const test = base.extend<{ mindforge: McpClient; basicMemory: McpClient }>({
  mindforge: async ({ request }, use) => {
    const { url, token } = env.mcp.mindforge;
    test.skip(!token, 'Set MCP_TOKEN to test the MindForge MCP server');
    const client = new McpClient(request, url, token!);
    await client.connect();
    await use(client);
  },

  basicMemory: async ({ request }, use) => {
    const { url, token } = env.mcp.basicMemory;
    test.skip(!url || !token, 'Set BM_MCP_URL and BM_MCP_TOKEN to test the Basic Memory MCP server');
    const client = new McpClient(request, url!, token!);
    await client.connect();
    await use(client);
  },
});

export { expect } from '@playwright/test';
