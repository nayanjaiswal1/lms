import { randomUUID } from 'node:crypto';
import { TEST_MARK } from '../../src/data';
import { McpClient } from '../../src/mcp-client';
import { test, expect } from '../../src/mcp-fixtures';

test('C5. bm_project_list lists the main project', { tag: '@smoke' }, async ({ basicMemory }) => {
  const result = await basicMemory.callTool('bm_project_list');
  expect(result.isError).toBeFalsy();
  expect(McpClient.text(result)).toMatch(/\bmain\b/);
});

test('C6. A note can be written, read back and deleted', { tag: '@writes' }, async ({ basicMemory }) => {
  const identifier = `qa-test/e2e-${randomUUID()}.md`;
  const body = `${TEST_MARK} note written by the end-to-end suite. Safe to delete.`;

  const written = await basicMemory.callTool('bm_write', { project: 'main', identifier, content: body });
  expect(written.isError, McpClient.text(written)).toBeFalsy();
  try {
    const read = await basicMemory.callTool('bm_read', { project: 'main', identifier });
    expect(McpClient.text(read)).toContain(body);
  } finally {
    const deleted = await basicMemory.callTool('bm_delete', { project: 'main', identifier });
    expect(deleted.isError, McpClient.text(deleted)).toBeFalsy();
  }
});
