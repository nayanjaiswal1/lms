import { env } from './env';
import { test as base } from './expected-failures';
import { McpClient } from './mcp-client';
import { need } from './need';

export const test = base.extend<{ mindforge: McpClient; basicMemory: McpClient }>({
  mindforge: async ({ request }, use) => {
    const { url } = env.mcp.mindforge;
    const token = need(env.mcp.mindforge.token, 'Set MCP_TOKEN to test the MindForge MCP server');
    const client = new McpClient(request, url, token);
    await client.connect();
    await use(client);
  },

  basicMemory: async ({ request }, use) => {
    const reason = 'Set BM_MCP_URL and BM_MCP_TOKEN to test the Basic Memory MCP server';
    const url = need(env.mcp.basicMemory.url, reason);
    const token = need(env.mcp.basicMemory.token, reason);
    const client = new McpClient(request, url, token);
    await client.connect();
    await use(client);
  },
});

export { expect } from '@playwright/test';
