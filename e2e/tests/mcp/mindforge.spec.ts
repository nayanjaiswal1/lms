import { issue } from '../../src/issues';
import { firstList, objectsWith, timeOf, type Json } from '../../src/json';
import { McpClient } from '../../src/mcp-client';
import { test, expect } from '../../src/mcp-fixtures';


test.describe('C1. Start a session with get_learning_context', () => {
  test('returns a plan', { tag: '@smoke' }, async ({ mindforge }) => {
    const context = await mindforge.callToolJson<Json>('get_learning_context');
    expect(context).toBeTruthy();
  });

  test('a paused path is not counted as behind', issue(659), async ({ mindforge }) => {
    const context = await mindforge.callToolJson<Json>('get_learning_context');
    const paused = objectsWith(context, 'paused').filter((path) => path.paused === true);
    test.skip(paused.length === 0, 'No paused path to check');
    for (const path of paused) expect.soft(path.days_behind ?? 0, JSON.stringify(path)).toBe(0);
  });
});

test.describe('C2. Read actions with get', () => {
  test('an unknown question id gives a plain error', issue(657), async ({ mindforge }) => {
    const result = await mindforge.callTool('get', { action: 'question', question_id: '00000000-0000-0000-0000-000000000000' });
    expect(result.isError).toBe(true);
    expect(McpClient.text(result)).not.toMatch(/mcpconnect\.|\w+\.\w+:\s*\w+:/);
  });

  test('bare help lists the actions', issue(657), async ({ mindforge }) => {
    const result = await mindforge.callTool('get', { action: 'help' });
    expect(result.isError).toBeFalsy();
    expect(McpClient.text(result)).toContain('questions_overview');
  });

  test('questions_overview never has a question seen before it was created', issue(660), async ({ mindforge }) => {
    const overview = await mindforge.callToolJson<Json>('get', { action: 'questions_overview' });
    const dated = objectsWith(overview, 'created_at', 'last_seen_at').map((item) => ({
      item,
      created: timeOf(item.created_at),
      lastSeen: timeOf(item.last_seen_at),
    }));
    for (const { item, created, lastSeen } of dated.filter((d) => !Number.isNaN(d.created + d.lastSeen))) {
      expect.soft(lastSeen, JSON.stringify(item)).toBeGreaterThanOrEqual(created);
    }
  });

  test('an enrolled course counts at least one enrolment', issue(663), async ({ mindforge }) => {
    const courses = await mindforge.callToolJson<Json>('get', { action: 'courses' });
    const counted = objectsWith(courses, 'enrollment_count');
    test.skip(counted.length === 0, 'The caller is not enrolled in any course');
    for (const course of counted) expect.soft(course.enrollment_count, JSON.stringify(course)).toBeGreaterThanOrEqual(1);
  });

  test('mistakes honours limit', issue(664), async ({ mindforge }) => {
    const mistakes = await mindforge.callToolJson<Json>('get', { action: 'mistakes', limit: 3 });
    expect(firstList(mistakes).length).toBeLessThanOrEqual(3);
  });
});

test('C3. The notebook has no numbered duplicate points', issue(661), async ({ mindforge }) => {
  const notebook = McpClient.text(await mindforge.callTool('get', { action: 'notebook' }));
  expect(notebook).not.toMatch(/ \(\d+\)"/);
});

test('C4. apply knowledge accepts level 5, as its description says', issue(658), async ({ mindforge }) => {
  const help = McpClient.text(await mindforge.callTool('get', { action: 'help', tool: 'apply', op: 'knowledge' }));
  expect(help).toMatch(/level[^.\n]*0\s*(-|to|–)\s*5/i);
  expect(help).not.toMatch(/"level"\s*:\s*\{[^}]*"maximum"\s*:\s*4/);
});
