import { expect, type APIRequestContext } from '@playwright/test';

const PROTOCOL_VERSION = '2025-06-18';

export interface ToolResult {
  content: Array<{ type: string; text?: string }>;
  isError?: boolean;
}

interface JsonRpcResponse {
  id?: number;
  result?: unknown;
  error?: { code: number; message: string };
}

export class McpClient {
  private sessionId: string | undefined;
  private nextId = 1;

  constructor(
    private readonly request: APIRequestContext,
    private readonly url: string,
    private readonly token: string,
  ) {}

  async connect(): Promise<void> {
    await this.call('initialize', {
      protocolVersion: PROTOCOL_VERSION,
      capabilities: {},
      clientInfo: { name: 'sadhaklab-e2e', version: '1.0.0' },
    });
    await this.send({ jsonrpc: '2.0', method: 'notifications/initialized' });
  }

  async callTool(name: string, args: Record<string, unknown> = {}): Promise<ToolResult> {
    return (await this.call('tools/call', { name, arguments: args })) as ToolResult;
  }

  async callToolJson<T>(name: string, args: Record<string, unknown> = {}): Promise<T> {
    const result = await this.callTool(name, args);
    expect(result.isError, McpClient.text(result)).toBeFalsy();
    return JSON.parse(McpClient.text(result)) as T;
  }

  static text(result: ToolResult): string {
    return result.content.map((part) => part.text ?? '').join('\n');
  }

  private async call(method: string, params: unknown): Promise<unknown> {
    const id = this.nextId++;
    const message = await this.send({ jsonrpc: '2.0', id, method, params });
    expect(message?.error, `${method} failed`).toBeUndefined();
    return message?.result;
  }

  private async send(body: object): Promise<JsonRpcResponse | undefined> {
    const response = await this.request.post(this.url, {
      headers: {
        Authorization: `Bearer ${this.token}`,
        Accept: 'application/json, text/event-stream',
        'MCP-Protocol-Version': PROTOCOL_VERSION,
        ...(this.sessionId ? { 'Mcp-Session-Id': this.sessionId } : {}),
      },
      data: body,
    });
    expect(response.status(), await response.text()).toBeLessThan(300);
    this.sessionId ??= response.headers()['mcp-session-id'];
    if (!('id' in body)) return undefined;

    const raw = await response.text();
    if (!response.headers()['content-type']?.includes('text/event-stream')) return JSON.parse(raw) as JsonRpcResponse;
    const messages = raw
      .split('\n')
      .filter((line) => line.startsWith('data:'))
      .map((line) => JSON.parse(line.slice(5)) as JsonRpcResponse);
    return messages.find((m) => m.id === (body as { id: number }).id);
  }
}
